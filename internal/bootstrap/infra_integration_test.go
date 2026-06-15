//go:build integration

package bootstrap

import (
	"context"
	"testing"

	"m-bulk-manager-go/internal/config"
	mysqlrepo "m-bulk-manager-go/internal/infrastructure/mysql"
	"m-bulk-manager-go/internal/infrastructure/rabbitmq"
	redisinfra "m-bulk-manager-go/internal/infrastructure/redis"
)

func TestIntegration_CloseAll(t *testing.T) {
	cfg := config.Load()

	db, err := mysqlrepo.Open(cfg.MySQL)
	if err != nil {
		t.Skip("mysql unavailable:", err)
	}

	redisClient := redisinfra.NewClient(cfg.Redis)
	if err := redisClient.Ping(context.Background()); err != nil {
		_ = db.Close()
		t.Skip("redis unavailable:", err)
	}

	conn, err := rabbitmq.Dial(rabbitmq.FromApp(cfg.RabbitMQ))
	if err != nil {
		closeAll(db, redisClient, nil)
		t.Skip("rabbitmq unavailable:", err)
	}

	closeAll(db, redisClient, conn)
}

func TestIntegration_InfrastructureClose_WithResources(t *testing.T) {
	cfg := config.Load()
	cfg.App.UseMemory = false

	infra, err := OpenInfrastructure(cfg)
	if err != nil {
		t.Skip("infrastructure unavailable:", err)
	}
	if err := infra.Close(); err != nil {
		t.Fatal(err)
	}
}
