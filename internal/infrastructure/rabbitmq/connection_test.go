package rabbitmq

import (
	"testing"

	"m-bulk-manager-go/internal/config"
)

func TestFromApp(t *testing.T) {
	t.Parallel()
	app := config.RabbitMQ{
		Host: "rabbit", Port: 5672, User: "u", Password: "p", VHost: "/bulk",
		InformQueue: "bulk.process", InformExchange: "bulk.process.topic",
	}
	cfg := FromApp(app)
	if cfg.Host != "rabbit" || cfg.Queue != "bulk.process" || cfg.Exchange != "bulk.process.topic" {
		t.Fatalf("cfg: %+v", cfg)
	}
}

func TestTmpFromApp(t *testing.T) {
	t.Parallel()
	app := config.RabbitMQ{
		Host: "rabbit", Port: 5672, User: "u", Password: "p", VHost: "/",
		TmpQueue: "bulk.tmp", TmpExchange: "bulk.tmp.topic",
	}
	cfg := TmpFromApp(app)
	if cfg.Queue != "bulk.tmp" || cfg.Exchange != "bulk.tmp.topic" {
		t.Fatalf("cfg: %+v", cfg)
	}
}

func TestConfig_URL(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		cfg  Config
		want string
	}{
		{
			name: "default vhost",
			cfg:  Config{User: "bulk", Password: "bulk", Host: "127.0.0.1", Port: 5672},
			want: "amqp://bulk:bulk@127.0.0.1:5672/",
		},
		{
			name: "trim leading slash",
			cfg:  Config{User: "u", Password: "p", Host: "h", Port: 5672, VHost: "/vhost"},
			want: "amqp://u:p@h:5672/vhost",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := tt.cfg.URL(); got != tt.want {
				t.Fatalf("URL() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestTrimSlash(t *testing.T) {
	t.Parallel()
	if got := trimSlash("/"); got != "" {
		t.Fatalf("trimSlash('/'): %q", got)
	}
	if got := trimSlash("vhost"); got != "vhost" {
		t.Fatalf("trimSlash('vhost'): %q", got)
	}
}

func TestDial_InvalidHost(t *testing.T) {
	t.Parallel()
	_, err := Dial(Config{
		Host: "127.0.0.1", Port: 1, User: "u", Password: "p",
	})
	if err == nil {
		t.Fatal("expected dial error")
	}
}

func TestChannel(t *testing.T) {
	cfg := Config{
		Host:     "127.0.0.1",
		Port:     5672,
		User:     "bulk",
		Password: "bulk",
		VHost:    "/",
	}
	conn, err := Dial(cfg)
	if err != nil {
		t.Skip("rabbitmq unavailable:", err)
	}
	defer conn.Close()

	ch, err := Channel(conn)
	if err != nil {
		t.Fatal(err)
	}
	if err := ch.Close(); err != nil {
		t.Fatal(err)
	}
}
