package mailbox

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestCreateAliasBuildsAddressAndPersistsTTL(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.November, 17, 17, 45, 0, 0, time.UTC)
	store := &recordingStore{}
	service := Service{
		domain:        "verify.example.com",
		aliasTTL:      15 * time.Minute,
		store:         store,
		now:           func() time.Time { return now },
		generateToken: func() (string, error) { return "a8f3c2", nil },
	}

	alias, err := service.CreateAlias(context.Background(), " GitHub ")
	if err != nil {
		t.Fatalf("create alias: %v", err)
	}

	want := Alias{
		Address:   "github-a8f3c2@verify.example.com",
		Label:     "github",
		CreatedAt: now,
		ExpiresAt: now.Add(15 * time.Minute),
	}
	if alias != want {
		t.Fatalf("expected alias %#v, got %#v", want, alias)
	}
	if store.createdAlias != want || store.createdTTL != 15*time.Minute {
		t.Fatalf("expected persisted alias %#v with 15m TTL, got %#v with %s", want, store.createdAlias, store.createdTTL)
	}
}

func TestCreateAliasRejectsInvalidLabel(t *testing.T) {
	t.Parallel()

	service := Service{
		domain:        "verify.example.com",
		aliasTTL:      15 * time.Minute,
		store:         &recordingStore{},
		now:           time.Now,
		generateToken: func() (string, error) { return "a8f3c2", nil },
	}

	_, err := service.CreateAlias(context.Background(), "github/admin")

	var validationError *ValidationError
	if !errors.As(err, &validationError) {
		t.Fatalf("expected ValidationError, got %v", err)
	}
}

func TestCreateNumberedAliasesBuildsSequentialAddresses(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.November, 18, 12, 0, 0, 0, time.UTC)
	store := &recordingStore{}
	service := Service{
		domain:   "kimandev.site",
		aliasTTL: 24 * time.Hour,
		store:    store,
		now:      func() time.Time { return now },
	}

	aliases, err := service.CreateNumberedAliases(context.Background(), "test", 1, 3)
	if err != nil {
		t.Fatalf("create numbered aliases: %v", err)
	}

	wantAddresses := []string{"test1@kimandev.site", "test2@kimandev.site", "test3@kimandev.site"}
	if len(aliases) != len(wantAddresses) {
		t.Fatalf("expected %d aliases, got %d", len(wantAddresses), len(aliases))
	}
	for index, wantAddress := range wantAddresses {
		if aliases[index].Address != wantAddress {
			t.Fatalf("expected address %q, got %q", wantAddress, aliases[index].Address)
		}
	}
}

func TestCreateNumberedAliasesRejectsInvalidCount(t *testing.T) {
	t.Parallel()

	service := NewService("kimandev.site", time.Hour, &recordingStore{})
	_, err := service.CreateNumberedAliases(context.Background(), "test", 1, 0)

	var validationError *ValidationError
	if !errors.As(err, &validationError) {
		t.Fatalf("expected ValidationError, got %v", err)
	}
}

type recordingStore struct {
	createdAlias Alias
	createdTTL   time.Duration
	created      []Alias
}

func (s *recordingStore) CreateAlias(_ context.Context, alias Alias, ttl time.Duration) error {
	s.createdAlias = alias
	s.createdTTL = ttl
	s.created = append(s.created, alias)
	return nil
}

func (s *recordingStore) ListAliases(context.Context) ([]Alias, error) {
	return nil, nil
}

func (s *recordingStore) DeleteAlias(context.Context, string) error {
	return nil
}

func (s *recordingStore) LatestMessage(context.Context, string) (Message, bool, error) {
	return Message{}, false, nil
}

func (s *recordingStore) ListMessages(context.Context, string, int) ([]Message, error) {
	return []Message{}, nil
}

func (s *recordingStore) ListMessagePage(context.Context, MessageQuery) (MessagePage, error) {
	return MessagePage{}, nil
}

func (s *recordingStore) GetMessage(context.Context, string, string) (Message, bool, error) {
	return Message{}, false, nil
}
