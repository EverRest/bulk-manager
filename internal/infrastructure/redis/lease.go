package redisinfra

import (
	"context"
	"errors"
	"fmt"

	goredis "github.com/redis/go-redis/v9"

	"m-bulk-manager-go/internal/config"
	"m-bulk-manager-go/internal/domain/valueobject"
)

// Lease implements port.Lease via Redis SET NX EX (ADR 003).
type Lease struct {
	client *goredis.Client
	cfg    config.Lease
}

func NewLease(client *goredis.Client, cfg config.Lease) *Lease {
	return &Lease{client: client, cfg: cfg}
}

func (l *Lease) key(processKey valueobject.ProcessKey) string {
	return l.cfg.KeyPrefix + processKey.String()
}

func (l *Lease) Acquire(ctx context.Context, key valueobject.ProcessKey, workerID string) (bool, error) {
	ok, err := l.client.SetNX(ctx, l.key(key), workerID, l.cfg.TTL).Result()
	return ok, err
}

func (l *Lease) Renew(ctx context.Context, key valueobject.ProcessKey, workerID string) error {
	k := l.key(key)
	val, err := l.client.Get(ctx, k).Result()
	if errors.Is(err, goredis.Nil) {
		return fmt.Errorf("lease not held")
	}
	if err != nil {
		return err
	}
	if val != workerID {
		return fmt.Errorf("lease held by another worker")
	}
	return l.client.Expire(ctx, k, l.cfg.TTL).Err()
}

func (l *Lease) Release(ctx context.Context, key valueobject.ProcessKey, workerID string) error {
	k := l.key(key)
	val, err := l.client.Get(ctx, k).Result()
	if errors.Is(err, goredis.Nil) {
		return nil
	}
	if err != nil {
		return err
	}
	if val != workerID {
		return nil
	}
	return l.client.Del(ctx, k).Err()
}

// ChunkStore deletes Redis lists used by chunk consumers.
type ChunkStore struct {
	client *goredis.Client
}

func NewChunkStore(client *goredis.Client) *ChunkStore {
	return &ChunkStore{client: client}
}

func (s *ChunkStore) Push(ctx context.Context, consumerTag, body string) error {
	return s.client.RPush(ctx, consumerTag, body).Err()
}

func (s *ChunkStore) Delete(ctx context.Context, consumerTag string) error {
	return s.client.Del(ctx, consumerTag).Err()
}
