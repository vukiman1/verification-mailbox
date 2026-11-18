package mailhealth

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestCheckSendsTestEmailToExistingAlias(t *testing.T) {
	t.Parallel()

	store := &healthStore{aliasExists: true, lockAcquired: true}
	sender := &recordingSender{}
	service := NewService("kimandev.site", time.Minute, store, sender)
	service.generateCode = func() (string, error) { return "593184", nil }

	code, err := service.Check(context.Background(), "Test1@kimandev.site")

	if err != nil {
		t.Fatalf("check alias: %v", err)
	}
	if code != "593184" || sender.recipient != "test1@kimandev.site" || sender.code != "593184" {
		t.Fatalf("unexpected test email recipient %q and code %q", sender.recipient, sender.code)
	}
}

func TestCheckRejectsUnknownAlias(t *testing.T) {
	t.Parallel()

	service := NewService("kimandev.site", time.Minute, &healthStore{}, &recordingSender{})
	_, err := service.Check(context.Background(), "missing@kimandev.site")

	var notFoundError *AliasNotFoundError
	if !errors.As(err, &notFoundError) {
		t.Fatalf("expected AliasNotFoundError, got %v", err)
	}
}

func TestCheckRejectsRepeatedRequestDuringCooldown(t *testing.T) {
	t.Parallel()

	store := &healthStore{aliasExists: true}
	service := NewService("kimandev.site", time.Minute, store, &recordingSender{})
	_, err := service.Check(context.Background(), "test1@kimandev.site")

	var rateLimitError *RateLimitError
	if !errors.As(err, &rateLimitError) {
		t.Fatalf("expected RateLimitError, got %v", err)
	}
}

type healthStore struct {
	aliasExists  bool
	lockAcquired bool
}

func (s *healthStore) AliasExists(context.Context, string) (bool, error) {
	return s.aliasExists, nil
}

func (s *healthStore) AcquireTestEmailLock(context.Context, string, time.Duration) (bool, error) {
	return s.lockAcquired, nil
}

type recordingSender struct {
	recipient string
	code      string
}

func (s *recordingSender) SendTest(_ context.Context, recipient string, code string) error {
	s.recipient = recipient
	s.code = code
	return nil
}
