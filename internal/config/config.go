package config

import (
	"os"
	"strconv"
	"strings"
	"time"
)

// Config holds all runtime settings loaded from environment.
type Config struct {
	App           App
	MySQL         MySQL
	Redis         Redis
	RabbitMQ      RabbitMQ
	Worker        Worker
	Lease         Lease
	Notifications Notifications
}

type App struct {
	Name      string
	Env       string
	HTTPAddr  string
	LogLevel  string
	UseMemory bool
}

type MySQL struct {
	Host     string
	Port     int
	Database string
	User     string
	Password string
}

type Redis struct {
	Host     string
	Port     int
	Password string
}

type RabbitMQ struct {
	Host           string
	Port           int
	User           string
	Password       string
	VHost          string
	InformQueue    string
	InformExchange string
	TmpQueue       string
	TmpExchange    string
}

type Worker struct {
	ID             string
	ProcessKey     string
	ChunkSize      int
	SVC            string
	Secret         string
	ThinkingTime   time.Duration
	PollInterval   time.Duration
	KeyConcurrency int
	ServiceURLs    map[string]string
}

type Lease struct {
	TTL           time.Duration
	RenewInterval time.Duration
	KeyPrefix     string
}

type Notifications struct {
	URL string
}

// Load reads configuration from environment variables with PHP-aligned defaults.
func Load() Config {
	return Config{
		App: App{
			Name:      env("APP_NAME", "m-bulk-manager-go"),
			Env:       env("APP_ENV", "local"),
			HTTPAddr:  env("HTTP_ADDR", ":8012"),
			LogLevel:  env("LOG_LEVEL", "info"),
			UseMemory: envBool("APP_USE_MEMORY", false),
		},
		MySQL: MySQL{
			Host:     env("DB_HOST", "127.0.0.1"),
			Port:     envInt("DB_PORT", 3306),
			Database: env("DB_DATABASE", "bulk"),
			User:     env("DB_USERNAME", "root"),
			Password: env("DB_PASSWORD", ""),
		},
		Redis: Redis{
			Host:     env("REDIS_HOST", "127.0.0.1"),
			Port:     envInt("REDIS_PORT", 6379),
			Password: env("REDIS_PASSWORD", ""),
		},
		RabbitMQ: RabbitMQ{
			Host:           env("RABBITMQ_HOST", "127.0.0.1"),
			Port:           envInt("RABBITMQ_PORT", 5672),
			User:           env("RABBITMQ_USER", "guest"),
			Password:       env("RABBITMQ_PASSWORD", "guest"),
			VHost:          env("RABBITMQ_VHOST", "/"),
			InformQueue:    env("RABBITMQ_QUEUE", "bulk.process"),
			InformExchange: env("RABBITMQ_EXCHANGE", "bulk.process.topic"),
			TmpQueue:       env("RABBITMQ_BULKTMP_QUEUE", "bulk.tmp"),
			TmpExchange:    env("RABBITMQ_BULKTMP_EXCHANGE", "bulk.tmp.topic"),
		},
		Worker: Worker{
			ID:             env("WORKER_ID", hostnamePID()),
			ProcessKey:     env("BULK_PROCESS_KEY", ""),
			ChunkSize:      envInt("BULK_PROCESS_CHUNK", 1),
			SVC:            env("BULK_PROCESS_SVC", "wfa"),
			Secret:         env("BULK_PROCESS_SECRET", ""),
			ThinkingTime:   time.Duration(envInt("BULK_PROCESS_THINKING_TIME", 0)) * time.Second,
			PollInterval:   time.Duration(envInt("WORKER_POLL_INTERVAL_SEC", 5)) * time.Second,
			KeyConcurrency: workerKeyConcurrency(),
			ServiceURLs:    loadServiceURLs(),
		},
		Lease: Lease{
			TTL:           time.Duration(envInt("LEASE_TTL", 300)) * time.Second,
			RenewInterval: time.Duration(envInt("LEASE_RENEW_INTERVAL", 60)) * time.Second,
			KeyPrefix:     env("LEASE_KEY_PREFIX", "bulk:lease:"),
		},
		Notifications: Notifications{
			URL: env("LIVE_NOTIFICATION_URL", ""),
		},
	}
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func envInt(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return n
}

func envBool(key string, fallback bool) bool {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return fallback
	}
	return b
}

func hostnamePID() string {
	host, _ := os.Hostname()
	return host + "-" + strconv.Itoa(os.Getpid())
}

// workerKeyConcurrency is how many bulk keys one worker process may consume in parallel.
// Default 4 in poll mode; 1 when BULK_PROCESS_KEY pins a single job (dev / legacy runner).
func workerKeyConcurrency() int {
	if v := os.Getenv("WORKER_KEY_CONCURRENCY"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 {
			return 1
		}
		return n
	}
	if env("BULK_PROCESS_KEY", "") != "" {
		return 1
	}
	return 4
}

func loadServiceURLs() map[string]string {
	return loadServiceURLsFrom(os.Environ())
}

func loadServiceURLsFrom(environ []string) map[string]string {
	out := make(map[string]string)
	for _, e := range environ {
		const prefix = "SERVICE_"
		if !strings.HasPrefix(e, prefix) {
			continue
		}
		parts := strings.SplitN(e, "=", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSuffix(strings.TrimPrefix(parts[0], prefix), "_URL")
		key = strings.ToLower(key)
		out[key] = parts[1]
	}
	return out
}
