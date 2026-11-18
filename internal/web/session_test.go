package web

import (
	"testing"
	"time"
)

func TestSessionManagerAcceptsSignedUnexpiredToken(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.November, 18, 12, 0, 0, 0, time.UTC)
	manager := newSessionManager("session-secret-long-enough")
	manager.now = func() time.Time { return now }
	token := manager.create("admin")

	if !manager.isValid(token, "admin") {
		t.Fatal("expected signed session token to be valid")
	}
}

func TestSessionManagerRejectsTamperedToken(t *testing.T) {
	t.Parallel()

	manager := newSessionManager("session-secret-long-enough")
	token := manager.create("admin")
	replacement := "0"
	if token[len(token)-1:] == replacement {
		replacement = "1"
	}
	tampered := token[:len(token)-1] + replacement

	if manager.isValid(tampered, "admin") {
		t.Fatal("expected tampered session token to be rejected")
	}
}

func TestSessionManagerRejectsExpiredToken(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.November, 18, 12, 0, 0, 0, time.UTC)
	manager := newSessionManager("session-secret-long-enough")
	manager.now = func() time.Time { return now }
	token := manager.create("admin")
	manager.now = func() time.Time { return now.Add(sessionDuration + time.Second) }

	if manager.isValid(token, "admin") {
		t.Fatal("expected expired session token to be rejected")
	}
}
