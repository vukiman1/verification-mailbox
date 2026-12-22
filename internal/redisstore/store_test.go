package redisstore

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"

	"verification-mailbox/internal/mailbox"
)

func TestCreateAliasMakesAliasAvailableUntilExpiry(t *testing.T) {
	t.Parallel()

	redisServer := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: redisServer.Addr()})
	store := New(client)
	expiresAt := time.Date(2026, time.November, 17, 18, 0, 0, 0, time.UTC)
	alias := mailbox.Alias{
		Address:   "github-a8f3c2@verify.example.com",
		Label:     "github",
		CreatedAt: expiresAt.Add(-15 * time.Minute),
		ExpiresAt: expiresAt,
	}

	if err := store.CreateAlias(context.Background(), alias, 15*time.Minute); err != nil {
		t.Fatalf("create alias: %v", err)
	}

	aliases, err := store.ListAliases(context.Background())
	if err != nil {
		t.Fatalf("list aliases: %v", err)
	}
	if len(aliases) != 1 {
		t.Fatalf("expected one alias, got %d", len(aliases))
	}
	if aliases[0] != alias {
		t.Fatalf("expected alias %#v, got %#v", alias, aliases[0])
	}

	redisServer.FastForward(16 * time.Minute)

	aliases, err = store.ListAliases(context.Background())
	if err != nil {
		t.Fatalf("list expired aliases: %v", err)
	}
	if len(aliases) != 0 {
		t.Fatalf("expected expired alias to disappear, got %d aliases", len(aliases))
	}
}

func TestSaveMessageRejectsUnknownAlias(t *testing.T) {
	t.Parallel()

	redisServer := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: redisServer.Addr()})
	store := New(client)

	outcome, err := store.SaveMessageIfNew(context.Background(), mailbox.Message{
		ID:           "message-1",
		AliasAddress: "missing@verify.example.com",
	}, 15*time.Minute)

	if err != nil {
		t.Fatalf("save message: %v", err)
	}
	if outcome != mailbox.SaveOutcomeAliasMissing {
		t.Fatalf("expected message for unknown alias to be rejected, got outcome %d", outcome)
	}
}

func TestSaveMessageStoresOnlyFirstDelivery(t *testing.T) {
	t.Parallel()

	redisServer := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: redisServer.Addr()})
	store := New(client)
	ctx := context.Background()
	address := "github-a8f3c2@verify.example.com"
	alias := mailbox.Alias{Address: address, ExpiresAt: time.Now().Add(15 * time.Minute)}
	if err := store.CreateAlias(ctx, alias, 15*time.Minute); err != nil {
		t.Fatalf("create alias: %v", err)
	}
	message := mailbox.Message{
		ID:               "message-1",
		AliasAddress:     address,
		Sender:           "noreply@example.com",
		Subject:          "Verify your account",
		PlainBody:        "Your verification code is 847291.",
		VerificationCode: "847291",
		ReceivedAt:       time.Date(2026, time.November, 17, 17, 45, 0, 0, time.UTC),
	}

	firstOutcome, err := store.SaveMessageIfNew(ctx, message, 15*time.Minute)
	if err != nil {
		t.Fatalf("save first message: %v", err)
	}
	secondOutcome, err := store.SaveMessageIfNew(ctx, message, 15*time.Minute)
	if err != nil {
		t.Fatalf("save duplicate message: %v", err)
	}
	if firstOutcome != mailbox.SaveOutcomeSaved || secondOutcome != mailbox.SaveOutcomeDuplicate {
		t.Fatalf("expected first save then duplicate, got outcomes %d and %d", firstOutcome, secondOutcome)
	}

	latest, found, err := store.LatestMessage(ctx, address)
	if err != nil {
		t.Fatalf("load latest message: %v", err)
	}
	if !found {
		t.Fatal("expected latest message to exist")
	}
	if latest != message {
		t.Fatalf("expected message %#v, got %#v", message, latest)
	}
}

func TestConsumeWebhookTokenRejectsReplay(t *testing.T) {
	t.Parallel()

	redisServer := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: redisServer.Addr()})
	store := New(client)
	ctx := context.Background()

	firstAccepted, err := store.ConsumeWebhookToken(ctx, "mailgun-token", 10*time.Minute)
	if err != nil {
		t.Fatalf("consume first webhook token: %v", err)
	}
	secondAccepted, err := store.ConsumeWebhookToken(ctx, "mailgun-token", 10*time.Minute)
	if err != nil {
		t.Fatalf("consume replayed webhook token: %v", err)
	}
	if !firstAccepted || secondAccepted {
		t.Fatalf("expected first token true and replay false, got %t and %t", firstAccepted, secondAccepted)
	}
}

func TestDeleteAliasRemovesAliasAndLatestMessage(t *testing.T) {
	t.Parallel()

	redisServer := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: redisServer.Addr()})
	store := New(client)
	ctx := context.Background()
	address := "github-a8f3c2@verify.example.com"
	if err := store.CreateAlias(ctx, mailbox.Alias{Address: address}, 15*time.Minute); err != nil {
		t.Fatalf("create alias: %v", err)
	}
	if _, err := store.SaveMessageIfNew(ctx, mailbox.Message{ID: "message-1", AliasAddress: address}, 15*time.Minute); err != nil {
		t.Fatalf("save message: %v", err)
	}

	if err := store.DeleteAlias(ctx, address); err != nil {
		t.Fatalf("delete alias: %v", err)
	}

	aliases, err := store.ListAliases(ctx)
	if err != nil {
		t.Fatalf("list aliases: %v", err)
	}
	if len(aliases) != 0 {
		t.Fatalf("expected no aliases, got %d", len(aliases))
	}
	_, found, err := store.LatestMessage(ctx, address)
	if err != nil {
		t.Fatalf("load latest message: %v", err)
	}
	if found {
		t.Fatal("expected latest message to be removed")
	}
}

func TestMessageDoesNotOutliveAlias(t *testing.T) {
	t.Parallel()

	redisServer := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: redisServer.Addr()})
	store := New(client)
	ctx := context.Background()
	address := "github-a8f3c2@verify.example.com"
	if err := store.CreateAlias(ctx, mailbox.Alias{Address: address}, 2*time.Minute); err != nil {
		t.Fatalf("create alias: %v", err)
	}
	if _, err := store.SaveMessageIfNew(ctx, mailbox.Message{ID: "message-1", AliasAddress: address}, 15*time.Minute); err != nil {
		t.Fatalf("save message: %v", err)
	}

	redisServer.FastForward(3 * time.Minute)

	_, found, err := store.LatestMessage(ctx, address)
	if err != nil {
		t.Fatalf("load latest message: %v", err)
	}
	if found {
		t.Fatal("expected message to expire with its alias")
	}
}

func TestAliasExistsReportsStoredAlias(t *testing.T) {
	t.Parallel()

	redisServer := miniredis.RunT(t)
	store := New(redis.NewClient(&redis.Options{Addr: redisServer.Addr()}))
	address := "test1@kimandev.site"
	if err := store.CreateAlias(context.Background(), mailbox.Alias{Address: address}, time.Minute); err != nil {
		t.Fatalf("create alias: %v", err)
	}

	exists, err := store.AliasExists(context.Background(), address)

	if err != nil || !exists {
		t.Fatalf("expected alias to exist, got %t and error %v", exists, err)
	}
}

func TestAcquireTestEmailLockLimitsRepeatedRequests(t *testing.T) {
	t.Parallel()

	redisServer := miniredis.RunT(t)
	store := New(redis.NewClient(&redis.Options{Addr: redisServer.Addr()}))
	ctx := context.Background()

	first, err := store.AcquireTestEmailLock(ctx, "test1@kimandev.site", time.Minute)
	if err != nil {
		t.Fatalf("acquire first lock: %v", err)
	}
	second, err := store.AcquireTestEmailLock(ctx, "test1@kimandev.site", time.Minute)
	if err != nil {
		t.Fatalf("acquire second lock: %v", err)
	}
	if !first || second {
		t.Fatalf("expected first lock true and second false, got %t and %t", first, second)
	}
}
