package mailhealth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net"
	"net/smtp"
	"sort"
	"strings"
	"time"
)

const (
	smtpPort           = "25"
	smtpConnectTimeout = 10 * time.Second
	smtpRequestTimeout = 20 * time.Second
	messageIDBytes     = 12
)

type SMTPSender struct {
	domain string
	from   string
}

func NewSMTPSender(domain string) *SMTPSender {
	normalizedDomain := strings.ToLower(domain)
	return &SMTPSender{
		domain: normalizedDomain,
		from:   "healthcheck@" + normalizedDomain,
	}
}

func (s *SMTPSender) SendTest(ctx context.Context, recipient string, code string) error {
	mxRecords, err := net.DefaultResolver.LookupMX(ctx, s.domain)
	if err != nil {
		return fmt.Errorf("resolve MX for %q: %w", s.domain, err)
	}
	if len(mxRecords) == 0 {
		return fmt.Errorf("resolve MX for %q: no records found", s.domain)
	}
	sort.Slice(mxRecords, func(left int, right int) bool {
		return mxRecords[left].Pref < mxRecords[right].Pref
	})
	messageID, err := randomMessageID()
	if err != nil {
		return err
	}
	message := buildTestMessage(s.domain, s.from, recipient, code, messageID)

	var lastError error
	for _, mxRecord := range mxRecords {
		host := strings.TrimSuffix(mxRecord.Host, ".")
		if err := sendSMTPMessage(ctx, host, s.from, recipient, message); err == nil {
			return nil
		} else {
			lastError = err
		}
	}

	return fmt.Errorf("deliver through MX for %q: %w", s.domain, lastError)
}

func sendSMTPMessage(ctx context.Context, host string, from string, recipient string, message []byte) error {
	dialer := net.Dialer{Timeout: smtpConnectTimeout}
	connection, err := dialer.DialContext(ctx, "tcp", net.JoinHostPort(host, smtpPort))
	if err != nil {
		return fmt.Errorf("connect to SMTP host %q: %w", host, err)
	}
	defer connection.Close()
	if err := connection.SetDeadline(time.Now().Add(smtpRequestTimeout)); err != nil {
		return fmt.Errorf("set SMTP deadline for %q: %w", host, err)
	}
	client, err := smtp.NewClient(connection, host)
	if err != nil {
		return fmt.Errorf("open SMTP session with %q: %w", host, err)
	}
	defer client.Close()
	if err := client.Mail(from); err != nil {
		return fmt.Errorf("set SMTP sender for %q: %w", host, err)
	}
	if err := client.Rcpt(recipient); err != nil {
		return fmt.Errorf("set SMTP recipient for %q: %w", host, err)
	}
	writer, err := client.Data()
	if err != nil {
		return fmt.Errorf("open SMTP message for %q: %w", host, err)
	}
	if _, err := writer.Write(message); err != nil {
		_ = writer.Close()
		return fmt.Errorf("write SMTP message for %q: %w", host, err)
	}
	if err := writer.Close(); err != nil {
		return fmt.Errorf("finish SMTP message for %q: %w", host, err)
	}
	if err := client.Quit(); err != nil {
		return fmt.Errorf("close SMTP session with %q: %w", host, err)
	}

	return nil
}

func buildTestMessage(domain string, from string, recipient string, code string, messageID string) []byte {
	return []byte(fmt.Sprintf(
		"From: Mailbox Health Check <%s>\r\nTo: %s\r\nSubject: Verification Mailbox health check %s\r\nMessage-ID: <%s@%s>\r\nDate: %s\r\nContent-Type: text/plain; charset=utf-8\r\n\r\nYour verification code is %s.\r\n",
		from,
		recipient,
		code,
		messageID,
		domain,
		time.Now().UTC().Format(time.RFC1123Z),
		code,
	))
}

func randomMessageID() (string, error) {
	buffer := make([]byte, messageIDBytes)
	if _, err := rand.Read(buffer); err != nil {
		return "", fmt.Errorf("generate message ID: %w", err)
	}

	return hex.EncodeToString(buffer), nil
}
