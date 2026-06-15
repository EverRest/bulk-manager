package bootstrap_test

import (
	"strings"
	"testing"

	"m-bulk-manager-go/internal/bootstrap"
	"m-bulk-manager-go/internal/config"
	mysqlrepo "m-bulk-manager-go/internal/infrastructure/mysql"
)

func requireMySQL(t *testing.T) {
	t.Helper()
	if _, err := mysqlrepo.Open(config.Load().MySQL); err != nil {
		t.Skip("mysql unavailable:", err)
	}
}

func TestOpenInfrastructure_MySQLUnavailable(t *testing.T) {
	cfg := config.Load()
	cfg.MySQL.Port = 1
	_, err := bootstrap.OpenInfrastructure(cfg)
	if err == nil || !strings.Contains(err.Error(), "mysql:") {
		t.Fatalf("err: %v", err)
	}
}

func TestOpenInfrastructure_RedisUnavailable(t *testing.T) {
	requireMySQL(t)
	cfg := config.Load()
	cfg.Redis.Port = 1
	_, err := bootstrap.OpenInfrastructure(cfg)
	if err == nil || !strings.Contains(err.Error(), "redis:") {
		t.Fatalf("err: %v", err)
	}
}

func TestOpenInfrastructure_RabbitMQUnavailable(t *testing.T) {
	requireMySQL(t)
	cfg := config.Load()
	cfg.RabbitMQ.Port = 1
	_, err := bootstrap.OpenInfrastructure(cfg)
	if err == nil || !strings.Contains(err.Error(), "rabbitmq:") {
		t.Fatalf("err: %v", err)
	}
}

func TestNewAPI_MemoryMode(t *testing.T) {
	cfg := config.Config{App: config.App{UseMemory: true, HTTPAddr: ":0"}}
	api, err := bootstrap.NewAPI(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := api.Close(); err != nil {
		t.Fatal(err)
	}
}
