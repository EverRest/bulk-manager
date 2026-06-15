package redisinfra_test

import (
	"context"
	"strconv"
	"strings"
	"testing"

	miniredis "github.com/alicebob/miniredis/v2"
	"m-bulk-manager-go/internal/config"
	redisinfra "m-bulk-manager-go/internal/infrastructure/redis"
)

func TestNewClient_Ping(t *testing.T) {
	t.Parallel()
	mr, err := miniredis.Run()
	if err != nil {
		t.Fatal(err)
	}
	defer mr.Close()

	host, port := splitAddr(mr.Addr())
	client := redisinfra.NewClient(config.Redis{Host: host, Port: port})
	if err := client.Ping(context.Background()); err != nil {
		t.Fatalf("ping: %v", err)
	}
}

func splitAddr(addr string) (host string, port int) {
	parts := strings.Split(addr, ":")
	if len(parts) != 2 {
		return addr, 6379
	}
	p, _ := strconv.Atoi(parts[1])
	return parts[0], p
}
