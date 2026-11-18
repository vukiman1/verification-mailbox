package redisstore

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"

	"verification-mailbox/internal/mailbox"
)

const (
	searchBatchSize       = 100
	maxStaleCleanupPasses = 3
	unboundedScoreMinimum = "-inf"
	unboundedScoreMaximum = "+inf"
)

func (s *Store) ListMessagePage(ctx context.Context, query mailbox.MessageQuery) (mailbox.MessagePage, error) {
	indexKey := recentMessagesKey
	if query.AliasAddress != "" {
		indexKey = messageListKey(query.AliasAddress)
	}
	if query.Search != "" {
		return s.searchMessagePage(ctx, indexKey, query)
	}

	return s.readMessagePage(ctx, indexKey, query)
}

func (s *Store) GetMessage(ctx context.Context, address string, messageID string) (mailbox.Message, bool, error) {
	payload, err := s.client.Get(ctx, messageArchiveKey(address, messageID)).Bytes()
	if err == redis.Nil {
		return mailbox.Message{}, false, nil
	}
	if err != nil {
		return mailbox.Message{}, false, fmt.Errorf("load message %q for %q: %w", messageID, address, err)
	}

	var message mailbox.Message
	if err := json.Unmarshal(payload, &message); err != nil {
		return mailbox.Message{}, false, fmt.Errorf("decode message %q for %q: %w", messageID, address, err)
	}

	return message, true, nil
}

func (s *Store) readMessagePage(ctx context.Context, indexKey string, query mailbox.MessageQuery) (mailbox.MessagePage, error) {
	scoreRange := receivedScoreRange(query.ReceivedAfter)
	pageRange := *scoreRange
	pageRange.Offset = int64(query.Offset)
	pageRange.Count = int64(query.Limit)

	for pass := 1; ; pass++ {
		total, err := s.client.ZCount(ctx, indexKey, scoreRange.Min, scoreRange.Max).Result()
		if err != nil {
			return mailbox.MessagePage{}, fmt.Errorf("count messages in %q: %w", indexKey, err)
		}
		keys, err := s.client.ZRevRangeByScore(ctx, indexKey, &pageRange).Result()
		if err != nil {
			return mailbox.MessagePage{}, fmt.Errorf("list messages in %q: %w", indexKey, err)
		}
		messages, staleKeys, err := s.loadIndexedMessages(ctx, keys)
		if err != nil {
			return mailbox.MessagePage{}, err
		}
		if len(staleKeys) > 0 {
			if err := s.forgetMessages(ctx, indexKey, staleKeys); err != nil {
				return mailbox.MessagePage{}, err
			}
		}
		if len(staleKeys) == 0 || pass == maxStaleCleanupPasses {
			return mailbox.MessagePage{Messages: messages, Total: int(total) - len(staleKeys)}, nil
		}
	}
}

func (s *Store) searchMessagePage(ctx context.Context, indexKey string, query mailbox.MessageQuery) (mailbox.MessagePage, error) {
	keys, err := s.client.ZRevRangeByScore(ctx, indexKey, receivedScoreRange(query.ReceivedAfter)).Result()
	if err != nil {
		return mailbox.MessagePage{}, fmt.Errorf("list messages in %q: %w", indexKey, err)
	}

	page := mailbox.MessagePage{Messages: []mailbox.Message{}}
	pageEnd := query.Offset + query.Limit
	staleKeys := make([]string, 0)
	for batchStart := 0; batchStart < len(keys); batchStart += searchBatchSize {
		batch := keys[batchStart:min(batchStart+searchBatchSize, len(keys))]
		messages, batchStaleKeys, err := s.loadIndexedMessages(ctx, batch)
		if err != nil {
			return mailbox.MessagePage{}, err
		}
		staleKeys = append(staleKeys, batchStaleKeys...)
		for _, message := range messages {
			if !mailbox.MatchesSearch(message, query.Search) {
				continue
			}
			if page.Total >= query.Offset && page.Total < pageEnd {
				page.Messages = append(page.Messages, message)
			}
			page.Total++
		}
	}
	if len(staleKeys) > 0 {
		if err := s.forgetMessages(ctx, indexKey, staleKeys); err != nil {
			return mailbox.MessagePage{}, err
		}
	}

	return page, nil
}

func (s *Store) loadIndexedMessages(ctx context.Context, keys []string) ([]mailbox.Message, []string, error) {
	messages := make([]mailbox.Message, 0, len(keys))
	staleKeys := make([]string, 0)
	if len(keys) == 0 {
		return messages, staleKeys, nil
	}

	payloads, err := s.client.MGet(ctx, keys...).Result()
	if err != nil {
		return nil, nil, fmt.Errorf("load %d indexed messages: %w", len(keys), err)
	}
	for index, payload := range payloads {
		encoded, isString := payload.(string)
		if !isString {
			staleKeys = append(staleKeys, keys[index])
			continue
		}
		var message mailbox.Message
		if err := json.Unmarshal([]byte(encoded), &message); err != nil {
			return nil, nil, fmt.Errorf("decode indexed message %q: %w", keys[index], err)
		}
		messages = append(messages, message)
	}

	return messages, staleKeys, nil
}

func (s *Store) forgetMessages(ctx context.Context, indexKey string, messageKeys []string) error {
	members := make([]interface{}, len(messageKeys))
	for index, key := range messageKeys {
		members[index] = key
	}

	_, err := s.client.TxPipelined(ctx, func(pipe redis.Pipeliner) error {
		pipe.ZRem(ctx, indexKey, members...)
		pipe.ZRem(ctx, recentMessagesKey, members...)
		return nil
	})
	if err != nil {
		return fmt.Errorf("remove %d stale messages from %q: %w", len(messageKeys), indexKey, err)
	}

	return nil
}

func receivedScoreRange(receivedAfter time.Time) *redis.ZRangeBy {
	scoreRange := &redis.ZRangeBy{Min: unboundedScoreMinimum, Max: unboundedScoreMaximum}
	if !receivedAfter.IsZero() {
		scoreRange.Min = strconv.FormatInt(receivedAfter.UnixMilli(), 10)
	}

	return scoreRange
}
