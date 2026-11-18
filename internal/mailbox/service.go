package mailbox

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"regexp"
	"strings"
	"time"
)

const (
	defaultAliasLabel = "alias"
	aliasTokenBytes   = 8
	maxBatchSize      = 500
	maxMessagePage    = 100
)

var aliasLabelPattern = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9-]{0,30}[a-z0-9])?$`)

type AliasStore interface {
	CreateAlias(ctx context.Context, alias Alias, ttl time.Duration) error
	ListAliases(ctx context.Context) ([]Alias, error)
	DeleteAlias(ctx context.Context, address string) error
	LatestMessage(ctx context.Context, address string) (Message, bool, error)
	ListMessages(ctx context.Context, address string, limit int) ([]Message, error)
	ListMessagePage(ctx context.Context, query MessageQuery) (MessagePage, error)
	GetMessage(ctx context.Context, address string, messageID string) (Message, bool, error)
}

type Service struct {
	domain        string
	aliasTTL      time.Duration
	store         AliasStore
	now           func() time.Time
	generateToken func() (string, error)
}

type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("invalid %s: %s", e.Field, e.Message)
}

func NewService(domain string, aliasTTL time.Duration, store AliasStore) *Service {
	return &Service{
		domain:        strings.ToLower(domain),
		aliasTTL:      aliasTTL,
		store:         store,
		now:           time.Now,
		generateToken: randomToken,
	}
}

func (s *Service) CreateAlias(ctx context.Context, label string) (Alias, error) {
	normalizedLabel := strings.ToLower(strings.TrimSpace(label))
	if normalizedLabel == "" {
		normalizedLabel = defaultAliasLabel
	}
	if !aliasLabelPattern.MatchString(normalizedLabel) {
		return Alias{}, &ValidationError{Field: "label", Message: "use 1-32 lowercase letters, numbers, or hyphens"}
	}

	token, err := s.generateToken()
	if err != nil {
		return Alias{}, fmt.Errorf("generate alias token: %w", err)
	}

	createdAt := s.now().UTC()
	alias := Alias{
		Address:   normalizedLabel + "-" + token + "@" + s.domain,
		Label:     normalizedLabel,
		CreatedAt: createdAt,
		ExpiresAt: createdAt.Add(s.aliasTTL),
	}
	if err := s.store.CreateAlias(ctx, alias, s.aliasTTL); err != nil {
		return Alias{}, fmt.Errorf("create alias %q: %w", alias.Address, err)
	}

	return alias, nil
}

func (s *Service) CreateNumberedAliases(ctx context.Context, prefix string, start int, count int) ([]Alias, error) {
	normalizedPrefix := strings.ToLower(strings.TrimSpace(prefix))
	if !aliasLabelPattern.MatchString(normalizedPrefix) {
		return nil, &ValidationError{Field: "prefix", Message: "use 1-32 lowercase letters, numbers, or hyphens"}
	}
	if start < 0 {
		return nil, &ValidationError{Field: "start", Message: "must be zero or greater"}
	}
	if count < 1 || count > maxBatchSize {
		return nil, &ValidationError{Field: "count", Message: "must be between 1 and 500"}
	}

	createdAt := s.now().UTC()
	aliases := make([]Alias, 0, count)
	for offset := 0; offset < count; offset++ {
		localPart := fmt.Sprintf("%s%d", normalizedPrefix, start+offset)
		alias := Alias{
			Address:   localPart + "@" + s.domain,
			Label:     localPart,
			CreatedAt: createdAt,
			ExpiresAt: createdAt.Add(s.aliasTTL),
		}
		if err := s.store.CreateAlias(ctx, alias, s.aliasTTL); err != nil {
			return nil, fmt.Errorf("create alias %q: %w", alias.Address, err)
		}
		aliases = append(aliases, alias)
	}

	return aliases, nil
}

func (s *Service) ListAliases(ctx context.Context) ([]Alias, error) {
	return s.store.ListAliases(ctx)
}

func (s *Service) DeleteAlias(ctx context.Context, address string) error {
	if err := s.validateAddress(address); err != nil {
		return err
	}

	return s.store.DeleteAlias(ctx, strings.ToLower(address))
}

func (s *Service) LatestMessage(ctx context.Context, address string) (Message, bool, error) {
	if err := s.validateAddress(address); err != nil {
		return Message{}, false, err
	}

	return s.store.LatestMessage(ctx, strings.ToLower(address))
}

func (s *Service) ListMessages(ctx context.Context, address string, limit int) ([]Message, error) {
	if err := s.validateAddress(address); err != nil {
		return nil, err
	}

	return s.store.ListMessages(ctx, strings.ToLower(address), limit)
}

func (s *Service) ListMessagePage(ctx context.Context, query MessageQuery) (MessagePage, error) {
	if query.AliasAddress != "" {
		if err := s.validateAddress(query.AliasAddress); err != nil {
			return MessagePage{}, err
		}
		query.AliasAddress = normalizeAddress(query.AliasAddress)
	}
	if query.Offset < 0 {
		return MessagePage{}, &ValidationError{Field: "offset", Message: "must be zero or greater"}
	}
	if query.Limit < 1 || query.Limit > maxMessagePage {
		return MessagePage{}, &ValidationError{Field: "limit", Message: "must be between 1 and 100"}
	}
	query.Search = strings.TrimSpace(query.Search)

	return s.store.ListMessagePage(ctx, query)
}

func (s *Service) GetMessage(ctx context.Context, address string, messageID string) (Message, bool, error) {
	if err := s.validateAddress(address); err != nil {
		return Message{}, false, err
	}
	trimmedID := strings.TrimSpace(messageID)
	if trimmedID == "" {
		return Message{}, false, &ValidationError{Field: "message ID", Message: "must not be empty"}
	}

	return s.store.GetMessage(ctx, normalizeAddress(address), trimmedID)
}

func (s *Service) Domain() string {
	return s.domain
}

func (s *Service) validateAddress(address string) error {
	parts := strings.Split(normalizeAddress(address), "@")
	if len(parts) != 2 || parts[0] == "" || parts[1] != s.domain {
		return &ValidationError{Field: "address", Message: "must belong to the configured domain"}
	}

	return nil
}

func normalizeAddress(address string) string {
	return strings.ToLower(strings.TrimSpace(address))
}

func randomToken() (string, error) {
	buffer := make([]byte, aliasTokenBytes)
	if _, err := rand.Read(buffer); err != nil {
		return "", fmt.Errorf("read secure random bytes: %w", err)
	}

	return hex.EncodeToString(buffer), nil
}
