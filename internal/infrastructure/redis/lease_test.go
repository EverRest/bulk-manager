package redisinfra_test

import (
	"context"
	"strings"
	"testing"

	redisinfra "m-bulk-manager-go/internal/infrastructure/redis"
)

func TestLease_AcquireRenewRelease(t *testing.T) {
	t.Parallel()
	client, _ := newMiniRedisClient(t)
	lease := redisinfra.NewLease(client, leaseCfg())
	ctx := context.Background()
	key := mustProcessKey(t, "job-1")

	ok, err := lease.Acquire(ctx, key, "worker-a")
	if err != nil || !ok {
		t.Fatalf("acquire: ok=%v err=%v", ok, err)
	}

	ok, err = lease.Acquire(ctx, key, "worker-b")
	if err != nil || ok {
		t.Fatalf("second acquire: ok=%v err=%v", ok, err)
	}

	if err := lease.Renew(ctx, key, "worker-a"); err != nil {
		t.Fatalf("renew: %v", err)
	}

	if err := lease.Renew(ctx, key, "worker-b"); err == nil {
		t.Fatal("expected renew error for wrong worker")
	} else if !strings.Contains(err.Error(), "another worker") {
		t.Fatalf("renew err: %v", err)
	}

	if err := lease.Release(ctx, key, "worker-a"); err != nil {
		t.Fatalf("release: %v", err)
	}

	ok, err = lease.Acquire(ctx, key, "worker-b")
	if err != nil || !ok {
		t.Fatalf("re-acquire: ok=%v err=%v", ok, err)
	}
}

func TestLease_RenewRedisGetError(t *testing.T) {
	t.Parallel()
	client, _ := newMiniRedisClient(t)
	lease := redisinfra.NewLease(client, leaseCfg())
	key := mustProcessKey(t, "redis-err")
	_ = client.Close()
	if err := lease.Renew(context.Background(), key, "worker-a"); err == nil {
		t.Fatal("expected error")
	}
}

func TestLease_ReleaseRedisGetError(t *testing.T) {
	t.Parallel()
	client, _ := newMiniRedisClient(t)
	lease := redisinfra.NewLease(client, leaseCfg())
	key := mustProcessKey(t, "redis-rel-err")
	_ = client.Close()
	if err := lease.Release(context.Background(), key, "worker-a"); err == nil {
		t.Fatal("expected error")
	}
}

func TestLease_RenewMissing(t *testing.T) {
	t.Parallel()
	client, _ := newMiniRedisClient(t)
	lease := redisinfra.NewLease(client, leaseCfg())
	key := mustProcessKey(t, "missing")

	err := lease.Renew(context.Background(), key, "worker-a")
	if err == nil || !strings.Contains(err.Error(), "lease not held") {
		t.Fatalf("err: %v", err)
	}
}

func TestLease_ReleaseNoOpWhenMissingOrOtherWorker(t *testing.T) {
	t.Parallel()
	client, _ := newMiniRedisClient(t)
	lease := redisinfra.NewLease(client, leaseCfg())
	ctx := context.Background()
	key := mustProcessKey(t, "job-2")

	if err := lease.Release(ctx, key, "worker-a"); err != nil {
		t.Fatalf("release missing: %v", err)
	}

	ok, _ := lease.Acquire(ctx, key, "worker-a")
	if !ok {
		t.Fatal("acquire failed")
	}
	if err := lease.Release(ctx, key, "worker-b"); err != nil {
		t.Fatalf("release other worker: %v", err)
	}
	val, err := client.Get(ctx, leaseCfg().KeyPrefix+"job-2").Result()
	if err != nil || val != "worker-a" {
		t.Fatalf("lease still held: %v %v", val, err)
	}
}
