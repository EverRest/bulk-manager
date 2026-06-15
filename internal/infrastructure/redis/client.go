package redisinfra

import (
	"context"
	"fmt"
	"time"

	goredis "github.com/redis/go-redis/v9"

	"m-bulk-manager-go/internal/config"
)

// Client wraps go-redis for bulk infrastructure.
type Client struct {
	*goredis.Client
}

func NewClient(cfg config.Redis) *Client {
	return &Client{Client: goredis.NewClient(&goredis.Options{
		Addr:     fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
		Password: cfg.Password,
		DB:       0,
	})}
}

func (c *Client) Ping(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	return c.Client.Ping(ctx).Err()
}
