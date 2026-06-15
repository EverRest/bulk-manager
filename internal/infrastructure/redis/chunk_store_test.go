package redisinfra_test

import (
	"context"
	"testing"

	redisinfra "m-bulk-manager-go/internal/infrastructure/redis"
)

func TestChunkStore_PushAndDelete(t *testing.T) {
	t.Parallel()
	client, mr := newMiniRedisClient(t)
	store := redisinfra.NewChunkStore(client)
	ctx := context.Background()
	tag := "consumer-tag-1"

	if err := store.Push(ctx, tag, `{"a":1}`); err != nil {
		t.Fatal(err)
	}
	if err := store.Push(ctx, tag, `{"b":2}`); err != nil {
		t.Fatal(err)
	}
	if !mr.Exists(tag) {
		t.Fatal("expected redis list key")
	}
	if got, err := client.LRange(ctx, tag, 0, -1).Result(); err != nil || len(got) != 2 {
		t.Fatalf("list: %v err=%v", got, err)
	}

	if err := store.Delete(ctx, tag); err != nil {
		t.Fatal(err)
	}
	if mr.Exists(tag) {
		t.Fatal("expected key deleted")
	}
}

func TestChunkStore_DeleteMissingKey(t *testing.T) {
	t.Parallel()
	client, _ := newMiniRedisClient(t)
	store := redisinfra.NewChunkStore(client)

	if err := store.Delete(context.Background(), "missing-tag"); err != nil {
		t.Fatalf("delete missing: %v", err)
	}
}
