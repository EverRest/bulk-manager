package config_test

import (
	"testing"
	"time"

	"m-bulk-manager-go/internal/config"
)

func TestLoad_defaults(t *testing.T) {
	t.Setenv("BULK_PROCESS_KEY", "")
	t.Setenv("WORKER_KEY_CONCURRENCY", "")

	cfg := config.Load()

	if cfg.App.Name != "m-bulk-manager-go" {
		t.Fatalf("App.Name = %q", cfg.App.Name)
	}
	if cfg.App.Env != "local" {
		t.Fatalf("App.Env = %q", cfg.App.Env)
	}
	if cfg.App.HTTPAddr != ":8012" {
		t.Fatalf("HTTPAddr = %q", cfg.App.HTTPAddr)
	}
	if cfg.App.LogLevel != "info" {
		t.Fatalf("LogLevel = %q", cfg.App.LogLevel)
	}
	if cfg.App.UseMemory {
		t.Fatal("UseMemory should default false")
	}
	if cfg.MySQL.Port != 3306 {
		t.Fatalf("MySQL.Port = %d", cfg.MySQL.Port)
	}
	if cfg.Redis.Port != 6379 {
		t.Fatalf("Redis.Port = %d", cfg.Redis.Port)
	}
	if cfg.RabbitMQ.Port != 5672 {
		t.Fatalf("RabbitMQ.Port = %d", cfg.RabbitMQ.Port)
	}
	if cfg.Worker.ChunkSize != 1 {
		t.Fatalf("Worker.ChunkSize = %d", cfg.Worker.ChunkSize)
	}
	if cfg.Worker.PollInterval != 5*time.Second {
		t.Fatalf("PollInterval = %v", cfg.Worker.PollInterval)
	}
	if cfg.Worker.KeyConcurrency != 4 {
		t.Fatalf("KeyConcurrency = %d", cfg.Worker.KeyConcurrency)
	}
	if cfg.Lease.TTL != 300*time.Second {
		t.Fatalf("Lease.TTL = %v", cfg.Lease.TTL)
	}
	if cfg.Lease.RenewInterval != 60*time.Second {
		t.Fatalf("Lease.RenewInterval = %v", cfg.Lease.RenewInterval)
	}
	if cfg.Lease.KeyPrefix != "bulk:lease:" {
		t.Fatalf("KeyPrefix = %q", cfg.Lease.KeyPrefix)
	}
}

func TestLoad_fromEnv(t *testing.T) {
	t.Setenv("APP_NAME", "test-app")
	t.Setenv("APP_ENV", "staging")
	t.Setenv("HTTP_ADDR", ":9090")
	t.Setenv("LOG_LEVEL", "debug")
	t.Setenv("APP_USE_MEMORY", "true")
	t.Setenv("DB_HOST", "db.example")
	t.Setenv("DB_PORT", "3307")
	t.Setenv("DB_DATABASE", "bulk_test")
	t.Setenv("DB_USERNAME", "bulk")
	t.Setenv("DB_PASSWORD", "secret")
	t.Setenv("REDIS_HOST", "redis.example")
	t.Setenv("REDIS_PORT", "6380")
	t.Setenv("REDIS_PASSWORD", "redis-pass")
	t.Setenv("RABBITMQ_HOST", "mq.example")
	t.Setenv("RABBITMQ_PORT", "5673")
	t.Setenv("RABBITMQ_USER", "bulk")
	t.Setenv("RABBITMQ_PASSWORD", "mq-pass")
	t.Setenv("RABBITMQ_VHOST", "/bulk")
	t.Setenv("RABBITMQ_QUEUE", "q.inform")
	t.Setenv("RABBITMQ_EXCHANGE", "ex.inform")
	t.Setenv("RABBITMQ_BULKTMP_QUEUE", "q.tmp")
	t.Setenv("RABBITMQ_BULKTMP_EXCHANGE", "ex.tmp")
	t.Setenv("WORKER_ID", "worker-1")
	t.Setenv("BULK_PROCESS_KEY", "proc-key")
	t.Setenv("BULK_PROCESS_CHUNK", "10")
	t.Setenv("BULK_PROCESS_SVC", "svc")
	t.Setenv("BULK_PROCESS_SECRET", "shh")
	t.Setenv("BULK_PROCESS_THINKING_TIME", "3")
	t.Setenv("WORKER_POLL_INTERVAL_SEC", "15")
	t.Setenv("SERVICE_WFA_URL", "http://wfa.local")
	t.Setenv("SERVICE_API_URL", "http://api.local")
	t.Setenv("LEASE_TTL", "120")
	t.Setenv("LEASE_RENEW_INTERVAL", "30")
	t.Setenv("LEASE_KEY_PREFIX", "lease:")
	t.Setenv("LIVE_NOTIFICATION_URL", "http://notify.local")

	cfg := config.Load()

	if cfg.App.Name != "test-app" {
		t.Fatalf("App.Name = %q", cfg.App.Name)
	}
	if cfg.App.Env != "staging" {
		t.Fatalf("App.Env = %q", cfg.App.Env)
	}
	if cfg.App.HTTPAddr != ":9090" {
		t.Fatalf("HTTPAddr = %q", cfg.App.HTTPAddr)
	}
	if cfg.App.LogLevel != "debug" {
		t.Fatalf("LogLevel = %q", cfg.App.LogLevel)
	}
	if !cfg.App.UseMemory {
		t.Fatal("UseMemory should be true")
	}
	if cfg.MySQL.Host != "db.example" || cfg.MySQL.Port != 3307 {
		t.Fatalf("MySQL: %+v", cfg.MySQL)
	}
	if cfg.MySQL.Database != "bulk_test" || cfg.MySQL.User != "bulk" || cfg.MySQL.Password != "secret" {
		t.Fatalf("MySQL creds: %+v", cfg.MySQL)
	}
	if cfg.Redis.Host != "redis.example" || cfg.Redis.Port != 6380 || cfg.Redis.Password != "redis-pass" {
		t.Fatalf("Redis: %+v", cfg.Redis)
	}
	if cfg.RabbitMQ.Host != "mq.example" || cfg.RabbitMQ.Port != 5673 {
		t.Fatalf("RabbitMQ host/port: %+v", cfg.RabbitMQ)
	}
	if cfg.RabbitMQ.User != "bulk" || cfg.RabbitMQ.Password != "mq-pass" || cfg.RabbitMQ.VHost != "/bulk" {
		t.Fatalf("RabbitMQ auth: %+v", cfg.RabbitMQ)
	}
	if cfg.RabbitMQ.InformQueue != "q.inform" || cfg.RabbitMQ.InformExchange != "ex.inform" {
		t.Fatalf("inform queue/exchange: %+v", cfg.RabbitMQ)
	}
	if cfg.RabbitMQ.TmpQueue != "q.tmp" || cfg.RabbitMQ.TmpExchange != "ex.tmp" {
		t.Fatalf("tmp queue/exchange: %+v", cfg.RabbitMQ)
	}
	if cfg.Worker.ID != "worker-1" {
		t.Fatalf("Worker.ID = %q", cfg.Worker.ID)
	}
	if cfg.Worker.ProcessKey != "proc-key" || cfg.Worker.ChunkSize != 10 {
		t.Fatalf("Worker process: %+v", cfg.Worker)
	}
	if cfg.Worker.SVC != "svc" || cfg.Worker.Secret != "shh" {
		t.Fatalf("Worker svc/secret: %+v", cfg.Worker)
	}
	if cfg.Worker.ThinkingTime != 3*time.Second {
		t.Fatalf("ThinkingTime = %v", cfg.Worker.ThinkingTime)
	}
	if cfg.Worker.PollInterval != 15*time.Second {
		t.Fatalf("PollInterval = %v", cfg.Worker.PollInterval)
	}
	if cfg.Worker.KeyConcurrency != 1 {
		t.Fatalf("KeyConcurrency = %d (fixed process key)", cfg.Worker.KeyConcurrency)
	}
	if cfg.Worker.ServiceURLs["wfa"] != "http://wfa.local" {
		t.Fatalf("wfa url: %v", cfg.Worker.ServiceURLs)
	}
	if cfg.Worker.ServiceURLs["api"] != "http://api.local" {
		t.Fatalf("api url: %v", cfg.Worker.ServiceURLs)
	}
	if cfg.Lease.TTL != 120*time.Second || cfg.Lease.RenewInterval != 30*time.Second {
		t.Fatalf("Lease durations: %+v", cfg.Lease)
	}
	if cfg.Lease.KeyPrefix != "lease:" {
		t.Fatalf("KeyPrefix = %q", cfg.Lease.KeyPrefix)
	}
	if cfg.Notifications.URL != "http://notify.local" {
		t.Fatalf("Notifications.URL = %q", cfg.Notifications.URL)
	}
}

func TestLoad_envIntInvalidFallsBack(t *testing.T) {
	t.Setenv("DB_PORT", "not-a-number")
	cfg := config.Load()
	if cfg.MySQL.Port != 3306 {
		t.Fatalf("invalid DB_PORT should fallback, got %d", cfg.MySQL.Port)
	}
}

func TestLoad_envBoolInvalidFallsBack(t *testing.T) {
	t.Setenv("APP_USE_MEMORY", "maybe")
	cfg := config.Load()
	if cfg.App.UseMemory {
		t.Fatal("invalid APP_USE_MEMORY should fallback to false")
	}
}

func TestLoad_envEmptyUsesFallback(t *testing.T) {
	t.Setenv("APP_NAME", "")
	cfg := config.Load()
	if cfg.App.Name != "m-bulk-manager-go" {
		t.Fatalf("empty env should use fallback, got %q", cfg.App.Name)
	}
}

func TestLoad_envBoolExplicitFalse(t *testing.T) {
	t.Setenv("APP_USE_MEMORY", "false")
	cfg := config.Load()
	if cfg.App.UseMemory {
		t.Fatal("expected false")
	}
}

func TestLoad_workerIDDefault(t *testing.T) {
	t.Setenv("WORKER_ID", "")
	cfg := config.Load()
	if cfg.Worker.ID == "" {
		t.Fatal("default worker ID should be hostname-pid")
	}
}

func TestLoad_serviceURLSuffixTrim(t *testing.T) {
	t.Setenv("SERVICE_MY_SVC_URL", "http://my.local")
	cfg := config.Load()
	if cfg.Worker.ServiceURLs["my_svc"] != "http://my.local" {
		t.Fatalf("service urls: %v", cfg.Worker.ServiceURLs)
	}
}
