package redisstore

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"

	"verification-mailbox/internal/mailbox"
)

const (
	aliasKeyPrefix        = "alias:"
	messageKeyPrefix      = "message:"
	messageIDKeyPrefix    = "message-id:"
	webhookTokenKeyPrefix = "webhook-token:"
	testEmailKeyPrefix    = "test-email:"
	messageListPrefix     = "messages:"
	recentMessagesKey     = "message-index:recent"
)

const (
	maxMessagesPerAlias = 50
	maxRecentMessages   = 1000
)

var saveMessageScript = redis.NewScript(`
if redis.call("EXISTS", KEYS[1]) == 0 then
  return 0
end
if redis.call("EXISTS", KEYS[2]) == 1 then
  return 2
end
local ttl = math.min(redis.call("PTTL", KEYS[1]), tonumber(ARGV[1]))
redis.call("SET", KEYS[2], "1", "PX", ttl)
redis.call("SET", KEYS[3], ARGV[2], "PX", ttl)
redis.call("SET", ARGV[4], ARGV[2], "PX", ttl)
redis.call("ZADD", KEYS[4], ARGV[3], ARGV[4])
redis.call("PEXPIRE", KEYS[4], ttl)
redis.call("ZADD", KEYS[5], ARGV[3], ARGV[4])
local overflow = redis.call("ZCARD", KEYS[4]) - tonumber(ARGV[5])
if overflow > 0 then
  local oldest = redis.call("ZRANGE", KEYS[4], 0, overflow - 1)
  for _, message_key in ipairs(oldest) do
    redis.call("DEL", message_key)
    redis.call("ZREM", KEYS[5], message_key)
  end
  redis.call("ZREMRANGEBYRANK", KEYS[4], 0, overflow - 1)
end
redis.call("ZREMRANGEBYSCORE", KEYS[5], "-inf", tonumber(ARGV[3]) - tonumber(ARGV[1]))
local recent_overflow = redis.call("ZCARD", KEYS[5]) - tonumber(ARGV[6])
if recent_overflow > 0 then
  redis.call("ZREMRANGEBYRANK", KEYS[5], 0, recent_overflow - 1)
end
return 1
`)

var deleteAliasScript = redis.NewScript(`
local message_keys = redis.call("ZRANGE", KEYS[3], 0, -1)
for _, message_key in ipairs(message_keys) do
  redis.call("DEL", message_key)
  redis.call("ZREM", KEYS[4], message_key)
end
redis.call("DEL", KEYS[1], KEYS[2], KEYS[3])
return 1
`)

type Store struct {
	client *redis.Client
}

func New(client *redis.Client) *Store {
	return &Store{client: client}
}

func (s *Store) CreateAlias(ctx context.Context, alias mailbox.Alias, ttl time.Duration) error {
	payload, err := json.Marshal(alias)
	if err != nil {
		return fmt.Errorf("marshal alias %q: %w", alias.Address, err)
	}

	if err := s.client.Set(ctx, aliasKey(alias.Address), payload, ttl).Err(); err != nil {
		return fmt.Errorf("store alias %q: %w", alias.Address, err)
	}

	return nil
}

func (s *Store) AliasExists(ctx context.Context, address string) (bool, error) {
	exists, err := s.client.Exists(ctx, aliasKey(address)).Result()
	if err != nil {
		return false, fmt.Errorf("check alias %q: %w", address, err)
	}

	return exists == 1, nil
}

func (s *Store) AcquireTestEmailLock(ctx context.Context, address string, ttl time.Duration) (bool, error) {
	acquired, err := s.client.SetNX(ctx, testEmailKey(address), "1", ttl).Result()
	if err != nil {
		return false, fmt.Errorf("limit test email for %q: %w", address, err)
	}

	return acquired, nil
}

func (s *Store) ListAliases(ctx context.Context) ([]mailbox.Alias, error) {
	keys := make([]string, 0)
	iterator := s.client.Scan(ctx, 0, aliasKeyPrefix+"*", 0).Iterator()
	for iterator.Next(ctx) {
		keys = append(keys, iterator.Val())
	}
	if err := iterator.Err(); err != nil {
		return nil, fmt.Errorf("scan alias keys: %w", err)
	}
	if len(keys) == 0 {
		return []mailbox.Alias{}, nil
	}

	values, err := s.client.MGet(ctx, keys...).Result()
	if err != nil {
		return nil, fmt.Errorf("load aliases: %w", err)
	}

	aliases := make([]mailbox.Alias, 0, len(values))
	for _, value := range values {
		text, isString := value.(string)
		if !isString {
			continue
		}

		var alias mailbox.Alias
		if err := json.Unmarshal([]byte(text), &alias); err != nil {
			return nil, fmt.Errorf("decode alias: %w", err)
		}
		aliases = append(aliases, alias)
	}

	sort.Slice(aliases, func(left int, right int) bool {
		return aliases[left].CreatedAt.After(aliases[right].CreatedAt)
	})

	return aliases, nil
}

func (s *Store) SaveMessageIfNew(ctx context.Context, message mailbox.Message, ttl time.Duration) (mailbox.SaveOutcome, error) {
	payload, err := json.Marshal(message)
	if err != nil {
		return mailbox.SaveOutcomeAliasMissing, fmt.Errorf("marshal message %q: %w", message.ID, err)
	}

	result, err := saveMessageScript.Run(
		ctx,
		s.client,
		[]string{
			aliasKey(message.AliasAddress),
			messageIDKey(message.ID),
			messageKey(message.AliasAddress),
			messageListKey(message.AliasAddress),
			recentMessagesKey,
		},
		strconv.FormatInt(ttl.Milliseconds(), 10),
		payload,
		strconv.FormatInt(message.ReceivedAt.UnixMilli(), 10),
		messageArchiveKey(message.AliasAddress, message.ID),
		strconv.Itoa(maxMessagesPerAlias),
		strconv.Itoa(maxRecentMessages),
	).Int()
	if err != nil {
		return mailbox.SaveOutcomeAliasMissing, fmt.Errorf("store message %q: %w", message.ID, err)
	}

	return mailbox.SaveOutcome(result), nil
}

func (s *Store) ListMessages(ctx context.Context, address string, limit int) ([]mailbox.Message, error) {
	if limit < 1 || limit > maxMessagesPerAlias {
		limit = maxMessagesPerAlias
	}
	keys, err := s.client.ZRevRange(ctx, messageListKey(address), 0, int64(limit-1)).Result()
	if err != nil {
		return nil, fmt.Errorf("list messages for %q: %w", address, err)
	}
	if len(keys) == 0 {
		return []mailbox.Message{}, nil
	}
	payloads, err := s.client.MGet(ctx, keys...).Result()
	if err != nil {
		return nil, fmt.Errorf("load messages for %q: %w", address, err)
	}
	messages := make([]mailbox.Message, 0, len(payloads))
	for _, payload := range payloads {
		encoded, ok := payload.(string)
		if !ok {
			continue
		}
		var message mailbox.Message
		if err := json.Unmarshal([]byte(encoded), &message); err != nil {
			return nil, fmt.Errorf("decode message for %q: %w", address, err)
		}
		messages = append(messages, message)
	}

	return messages, nil
}

func (s *Store) LatestMessage(ctx context.Context, address string) (mailbox.Message, bool, error) {
	payload, err := s.client.Get(ctx, messageKey(address)).Bytes()
	if err == redis.Nil {
		return mailbox.Message{}, false, nil
	}
	if err != nil {
		return mailbox.Message{}, false, fmt.Errorf("load latest message for %q: %w", address, err)
	}

	var message mailbox.Message
	if err := json.Unmarshal(payload, &message); err != nil {
		return mailbox.Message{}, false, fmt.Errorf("decode latest message for %q: %w", address, err)
	}

	return message, true, nil
}

func (s *Store) ConsumeWebhookToken(ctx context.Context, token string, ttl time.Duration) (bool, error) {
	accepted, err := s.client.SetNX(ctx, webhookTokenKey(token), "1", ttl).Result()
	if err != nil {
		return false, fmt.Errorf("store webhook token: %w", err)
	}

	return accepted, nil
}

func (s *Store) DeleteAlias(ctx context.Context, address string) error {
	keys := []string{aliasKey(address), messageKey(address), messageListKey(address), recentMessagesKey}
	if err := deleteAliasScript.Run(ctx, s.client, keys).Err(); err != nil {
		return fmt.Errorf("delete alias %q: %w", address, err)
	}

	return nil
}

func aliasKey(address string) string {
	return aliasKeyPrefix + address
}

func messageKey(address string) string {
	return messageKeyPrefix + hashKeyPart(address)
}

func messageListKey(address string) string {
	return messageListPrefix + hashKeyPart(address)
}

func messageArchiveKey(address string, messageID string) string {
	return messageKeyPrefix + hashKeyPart(address) + ":" + hashKeyPart(strings.TrimSpace(messageID))
}

func messageIDKey(messageID string) string {
	return messageIDKeyPrefix + hashKeyPart(messageID)
}

func webhookTokenKey(token string) string {
	return webhookTokenKeyPrefix + hashKeyPart(token)
}

func testEmailKey(address string) string {
	return testEmailKeyPrefix + hashKeyPart(address)
}

func hashKeyPart(value string) string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(value)))
}
