package inbound

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"

	"verification-mailbox/internal/mailbox"
	"verification-mailbox/internal/redisstore"
)

const testCloudflareWebhookSecret = "cloudflare-webhook-secret"

func TestCloudflareHandlerStoresVerifiedMessage(t *testing.T) {
	t.Parallel()

	handler, store, address, now := newCloudflareHandlerTest(t)
	payload := CloudflarePayload{
		MessageID: "message-1",
		Recipient: address,
		Sender:    "noreply@example.com",
		Subject:   "Verify your account",
		PlainBody: "Your verification code is 847291.",
	}
	request := signedCloudflareRequest(t, now, payload)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", response.Code, response.Body.String())
	}
	stored, found, err := store.LatestMessage(context.Background(), address)
	if err != nil {
		t.Fatalf("load stored message: %v", err)
	}
	if !found || stored.VerificationCode != "847291" {
		t.Fatalf("expected stored code 847291, got %#v", stored)
	}
}

func TestCloudflareHandlerRejectsInvalidSignature(t *testing.T) {
	t.Parallel()

	handler, store, address, now := newCloudflareHandlerTest(t)
	request := signedCloudflareRequest(t, now, CloudflarePayload{MessageID: "message-1", Recipient: address})
	request.Header.Set("X-Verification-Signature", "invalid")
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d", response.Code)
	}
	_, found, err := store.LatestMessage(context.Background(), address)
	if err != nil {
		t.Fatalf("load stored message: %v", err)
	}
	if found {
		t.Fatal("expected invalid webhook not to store a message")
	}
}

func TestCloudflareHandlerIgnoresReplayedSignature(t *testing.T) {
	t.Parallel()

	handler, store, address, now := newCloudflareHandlerTest(t)
	payload := CloudflarePayload{MessageID: "message-1", Recipient: address, Subject: "First"}

	for range 2 {
		request := signedCloudflareRequest(t, now, payload)
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		if response.Code != http.StatusOK {
			t.Fatalf("expected status 200, got %d", response.Code)
		}
	}

	stored, found, err := store.LatestMessage(context.Background(), address)
	if err != nil {
		t.Fatalf("load stored message: %v", err)
	}
	if !found || stored.Subject != "First" {
		t.Fatalf("expected first delivery to remain, got %#v", stored)
	}
}

func TestCloudflareHandlerLogsMailWithoutAlias(t *testing.T) {
	t.Parallel()

	logs := deliver(t, CloudflarePayload{
		MessageID: "message-1",
		Recipient: "expired@kimandev.site",
		Sender:    "Private.Person@Example.com",
		Subject:   "Secret subject",
		PlainBody: "Your verification code is 847291.",
	})

	if !strings.Contains(logs, "recipient=expired@kimandev.site") || !strings.Contains(logs, "sender_domain=example.com") {
		t.Fatalf("expected the dropped mail in the logs, got %q", logs)
	}
	for _, private := range []string{"Private.Person", "private.person", "Secret subject", "847291"} {
		if strings.Contains(logs, private) {
			t.Fatalf("expected logs without %q, got %q", private, logs)
		}
	}
}

func TestCloudflareHandlerDoesNotLogStoredOrDuplicateMail(t *testing.T) {
	t.Parallel()

	first := CloudflarePayload{MessageID: "message-1", Recipient: "test1@kimandev.site", Subject: "First"}
	duplicate := CloudflarePayload{MessageID: "message-1", Recipient: "test1@kimandev.site", Subject: "Resent"}

	if logs := deliver(t, first, duplicate); logs != "" {
		t.Fatalf("expected no logs, got %q", logs)
	}
}

func deliver(t *testing.T, payloads ...CloudflarePayload) string {
	t.Helper()

	handler, _, _, now := newCloudflareHandlerTest(t)
	var logs bytes.Buffer
	handler.logger = slog.New(slog.NewTextHandler(&logs, nil))
	for _, payload := range payloads {
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, signedCloudflareRequest(t, now, payload))
		if response.Code != http.StatusOK {
			t.Fatalf("expected status 200, got %d", response.Code)
		}
	}

	return logs.String()
}

func newCloudflareHandlerTest(t *testing.T) (*CloudflareHandler, *redisstore.Store, string, time.Time) {
	t.Helper()

	redisServer := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: redisServer.Addr()})
	store := redisstore.New(client)
	address := "test1@kimandev.site"
	if err := store.CreateAlias(context.Background(), mailbox.Alias{Address: address}, 15*time.Minute); err != nil {
		t.Fatalf("create alias: %v", err)
	}
	now := time.Date(2026, time.November, 18, 12, 0, 0, 0, time.UTC)
	handler := NewCloudflareHandler(
		"kimandev.site",
		testCloudflareWebhookSecret,
		5*time.Minute,
		15*time.Minute,
		store,
	)
	handler.now = func() time.Time { return now }

	return handler, store, address, now
}

func signedCloudflareRequest(t *testing.T, now time.Time, payload CloudflarePayload) *http.Request {
	t.Helper()

	body, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}
	timestamp := strconv.FormatInt(now.Unix(), 10)
	mac := hmac.New(sha256.New, []byte(testCloudflareWebhookSecret))
	_, _ = mac.Write([]byte(timestamp + "."))
	_, _ = mac.Write(body)
	signature := hex.EncodeToString(mac.Sum(nil))
	request := httptest.NewRequest(http.MethodPost, "/webhooks/cloudflare/inbound", bytes.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-Verification-Timestamp", timestamp)
	request.Header.Set("X-Verification-Signature", signature)

	return request
}
