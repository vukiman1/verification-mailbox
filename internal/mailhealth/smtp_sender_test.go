package mailhealth

import (
	"bufio"
	"context"
	"crypto/tls"
	"crypto/x509"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestBuildTestMessageContainsRecipientAndVerificationCode(t *testing.T) {
	t.Parallel()

	message := string(buildTestMessage("kimandev.site", "healthcheck@kimandev.site", "test1@kimandev.site", "593184", "message-id"))

	for _, expected := range []string{
		"From: Mailbox Health Check <healthcheck@kimandev.site>",
		"To: test1@kimandev.site",
		"Subject: Verification Mailbox health check 593184",
		"Message-ID: <message-id@kimandev.site>",
		"Your verification code is 593184.",
	} {
		if !strings.Contains(message, expected) {
			t.Fatalf("expected message to contain %q, got %q", expected, message)
		}
	}
}

func TestSendTestDeliversThroughAuthenticatedRelay(t *testing.T) {
	t.Parallel()

	address, tlsConfig, received := newRelay(t, true)
	sender := newTestSender(address)
	sender.tlsConfig = tlsConfig

	if err := sender.SendTest(context.Background(), "test1@kimandev.site", "593184"); err != nil {
		t.Fatalf("send test: %v", err)
	}
	transcript := <-received
	for _, expected := range []string{"AUTH PLAIN", "MAIL FROM:<server@example.com>", "RCPT TO:<test1@kimandev.site>", "Your verification code is 593184."} {
		if !strings.Contains(transcript, expected) {
			t.Fatalf("expected relay to receive %q, got %q", expected, transcript)
		}
	}
}

func TestSendTestNeverSignsInWithoutTLS(t *testing.T) {
	t.Parallel()

	address, _, received := newRelay(t, false)

	if err := newTestSender(address).SendTest(context.Background(), "test1@kimandev.site", "593184"); err == nil {
		t.Fatal("expected a relay without TLS to be refused")
	}
	if transcript := <-received; strings.Contains(transcript, "AUTH") {
		t.Fatalf("expected no sign-in without TLS, got %q", transcript)
	}
}

func TestSendTestGivesUpOnSilentRelay(t *testing.T) {
	t.Parallel()

	listener := listen(t)
	sender := newTestSender(listener.Addr().String())
	sender.timeout = 100 * time.Millisecond
	startedAt := time.Now()

	if err := sender.SendTest(context.Background(), "test1@kimandev.site", "593184"); err == nil {
		t.Fatal("expected a silent relay to fail")
	}
	if elapsed := time.Since(startedAt); elapsed > 2*time.Second {
		t.Fatalf("expected the timeout to stop delivery, took %s", elapsed)
	}
}

func newTestSender(address string) *SMTPSender {
	return NewSMTPSender("kimandev.site", SMTPRelay{Address: address, Username: "server@example.com", Password: "app-password"})
}

func listen(t *testing.T) net.Listener {
	t.Helper()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	t.Cleanup(func() { _ = listener.Close() })

	return listener
}

func newRelay(t *testing.T, offersTLS bool) (string, *tls.Config, <-chan string) {
	t.Helper()

	certificateSource := httptest.NewTLSServer(http.NotFoundHandler())
	t.Cleanup(certificateSource.Close)
	trusted := x509.NewCertPool()
	trusted.AddCert(certificateSource.Certificate())
	listener := listen(t)
	received := make(chan string, 1)
	go func() {
		connection, err := listener.Accept()
		if err != nil {
			received <- ""
			return
		}
		received <- serveRelay(connection, &tls.Config{Certificates: certificateSource.TLS.Certificates}, offersTLS)
	}()

	return listener.Addr().String(), &tls.Config{RootCAs: trusted}, received
}

func serveRelay(connection net.Conn, tlsConfig *tls.Config, offersTLS bool) string {
	defer func() { _ = connection.Close() }()

	var transcript strings.Builder
	reader := bufio.NewReader(connection)
	reply := func(line string) { _, _ = connection.Write([]byte(line + "\r\n")) }
	reply("220 relay")
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			return transcript.String()
		}
		transcript.WriteString(line)
		switch command := strings.TrimSpace(line); {
		case strings.HasPrefix(command, "EHLO") && offersTLS:
			reply("250-relay\r\n250-STARTTLS\r\n250 AUTH PLAIN")
		case command == "STARTTLS" && !offersTLS:
			reply("502 not supported")
		case command == "STARTTLS":
			reply("220 ready")
			connection = tls.Server(connection, tlsConfig)
			reader = bufio.NewReader(connection)
		case strings.HasPrefix(command, "AUTH"):
			reply("235 accepted")
		case command == "DATA":
			reply("354 send")
		case command == "QUIT":
			reply("221 bye")
			return transcript.String()
		case command == ".", strings.HasPrefix(command, "EHLO"), strings.HasPrefix(command, "MAIL"), strings.HasPrefix(command, "RCPT"):
			reply("250 ok")
		}
	}
}
