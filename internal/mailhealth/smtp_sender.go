package mailhealth

import (
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/hex"
	"fmt"
	"net"
	"net/smtp"
	"strings"
	"time"
)

const (
	smtpDeliveryTimeout = 10 * time.Second
	messageIDBytes      = 12
)

type SMTPRelay struct {
	Address  string
	Username string
	Password string
}

type SMTPSender struct {
	domain    string
	relay     SMTPRelay
	timeout   time.Duration
	tlsConfig *tls.Config
}

func NewSMTPSender(domain string, relay SMTPRelay) *SMTPSender {
	return &SMTPSender{
		domain:    strings.ToLower(domain),
		relay:     relay,
		timeout:   smtpDeliveryTimeout,
		tlsConfig: &tls.Config{MinVersion: tls.VersionTLS12},
	}
}

func (s *SMTPSender) SendTest(ctx context.Context, recipient string, code string) error {
	messageID, err := randomMessageID()
	if err != nil {
		return err
	}
	message := buildTestMessage(s.domain, s.relay.Username, recipient, code, messageID)
	if err := s.deliver(ctx, recipient, message); err != nil {
		return fmt.Errorf("deliver through SMTP relay %q: %w", s.relay.Address, err)
	}

	return nil
}

func (s *SMTPSender) deliver(ctx context.Context, recipient string, message []byte) error {
	host, _, err := net.SplitHostPort(s.relay.Address)
	if err != nil {
		return fmt.Errorf("parse address: %w", err)
	}
	deadline := time.Now().Add(s.timeout)
	dialer := net.Dialer{Deadline: deadline}
	connection, err := dialer.DialContext(ctx, "tcp", s.relay.Address)
	if err != nil {
		return fmt.Errorf("connect: %w", err)
	}
	defer connection.Close()
	if err := connection.SetDeadline(deadline); err != nil {
		return fmt.Errorf("set deadline: %w", err)
	}
	client, err := smtp.NewClient(connection, host)
	if err != nil {
		return fmt.Errorf("open session: %w", err)
	}
	defer client.Close()
	tlsConfig := s.tlsConfig.Clone()
	tlsConfig.ServerName = host
	if err := client.StartTLS(tlsConfig); err != nil {
		return fmt.Errorf("start TLS: %w", err)
	}
	if err := client.Auth(smtp.PlainAuth("", s.relay.Username, s.relay.Password, host)); err != nil {
		return fmt.Errorf("sign in: %w", err)
	}

	return submitMessage(client, s.relay.Username, recipient, message)
}

func submitMessage(client *smtp.Client, from string, recipient string, message []byte) error {
	if err := client.Mail(from); err != nil {
		return fmt.Errorf("set sender: %w", err)
	}
	if err := client.Rcpt(recipient); err != nil {
		return fmt.Errorf("set recipient: %w", err)
	}
	writer, err := client.Data()
	if err != nil {
		return fmt.Errorf("open message: %w", err)
	}
	if _, err := writer.Write(message); err != nil {
		_ = writer.Close()
		return fmt.Errorf("write message: %w", err)
	}
	if err := writer.Close(); err != nil {
		return fmt.Errorf("finish message: %w", err)
	}
	if err := client.Quit(); err != nil {
		return fmt.Errorf("close session: %w", err)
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
