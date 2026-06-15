package redisinfra_test

import (
	"testing"
	"time"

	miniredis "github.com/alicebob/miniredis/v2"
	goredis "github.com/redis/go-redis/v9"
	"m-bulk-manager-go/internal/config"
	"m-bulk-manager-go/internal/domain/valueobject"
)

func newMiniRedisClient(t *testing.T) (*goredis.Client, *miniredis.Miniredis) {
	t.Helper()
	mr, err := miniredis.Run()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(mr.Close)
	return goredis.NewClient(&goredis.Options{Addr: mr.Addr()}), mr
}

func leaseCfg() config.Lease {
	return config.Lease{
		KeyPrefix: "bulk:lease:",
		TTL:       time.Minute,
	}
}

func mustProcessKey(t *testing.T, s string) valueobject.ProcessKey {
	t.Helper()
	k, err := valueobject.NewProcessKey(s)
	if err != nil {
		t.Fatal(err)
	}
	return k
}
