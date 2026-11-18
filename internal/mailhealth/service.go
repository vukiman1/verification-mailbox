package mailhealth

import (
	"context"
	"crypto/rand"
	"fmt"
	"math/big"
	"net/mail"
	"strings"
	"time"
)

const verificationCodeLimit = 1_000_000

type Store interface {
	AliasExists(ctx context.Context, address string) (bool, error)
	AcquireTestEmailLock(ctx context.Context, address string, ttl time.Duration) (bool, error)
}

type Sender interface {
	SendTest(ctx context.Context, recipient string, code string) error
}

type Service struct {
	domain       string
	cooldown     time.Duration
	store        Store
	sender       Sender
	generateCode func() (string, error)
}

type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string {
	return "invalid test email address: " + e.Message
}

type AliasNotFoundError struct {
	Address string
}

func (e *AliasNotFoundError) Error() string {
	return fmt.Sprintf("alias %q was not found", e.Address)
}

type RateLimitError struct {
	Address string
}

func (e *RateLimitError) Error() string {
	return fmt.Sprintf("test email for %q is limited to once per minute", e.Address)
}

func NewService(domain string, cooldown time.Duration, store Store, sender Sender) *Service {
	return &Service{
		domain:       strings.ToLower(domain),
		cooldown:     cooldown,
		store:        store,
		sender:       sender,
		generateCode: randomVerificationCode,
	}
}

func (s *Service) Check(ctx context.Context, rawAddress string) (string, error) {
	address, err := s.normalizeAddress(rawAddress)
	if err != nil {
		return "", err
	}
	exists, err := s.store.AliasExists(ctx, address)
	if err != nil {
		return "", fmt.Errorf("check alias %q: %w", address, err)
	}
	if !exists {
		return "", &AliasNotFoundError{Address: address}
	}
	acquired, err := s.store.AcquireTestEmailLock(ctx, address, s.cooldown)
	if err != nil {
		return "", fmt.Errorf("limit test email for %q: %w", address, err)
	}
	if !acquired {
		return "", &RateLimitError{Address: address}
	}
	code, err := s.generateCode()
	if err != nil {
		return "", fmt.Errorf("generate test code: %w", err)
	}
	if err := s.sender.SendTest(ctx, address, code); err != nil {
		return "", fmt.Errorf("send test email to %q: %w", address, err)
	}

	return code, nil
}

func (s *Service) normalizeAddress(rawAddress string) (string, error) {
	parsed, err := mail.ParseAddress(strings.TrimSpace(rawAddress))
	if err != nil {
		return "", &ValidationError{Message: "must be a valid address"}
	}
	address := strings.ToLower(parsed.Address)
	parts := strings.Split(address, "@")
	if len(parts) != 2 || parts[0] == "" || parts[1] != s.domain {
		return "", &ValidationError{Message: "must belong to the configured domain"}
	}

	return address, nil
}

func randomVerificationCode() (string, error) {
	value, err := rand.Int(rand.Reader, big.NewInt(verificationCodeLimit))
	if err != nil {
		return "", fmt.Errorf("read secure random value: %w", err)
	}

	return fmt.Sprintf("%06d", value.Int64()), nil
}
