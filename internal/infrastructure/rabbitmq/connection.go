package rabbitmq

import (
	"fmt"

	amqp "github.com/rabbitmq/amqp091-go"

	"m-bulk-manager-go/internal/config"
)

// Config holds connection parameters for one RabbitMQ instance.
type Config struct {
	Host     string
	Port     int
	User     string
	Password string
	VHost    string
	Queue    string
	Exchange string
}

func FromApp(cfg config.RabbitMQ) Config {
	return Config{
		Host: cfg.Host, Port: cfg.Port, User: cfg.User, Password: cfg.Password,
		VHost: cfg.VHost, Queue: cfg.InformQueue, Exchange: cfg.InformExchange,
	}
}

func TmpFromApp(cfg config.RabbitMQ) Config {
	return Config{
		Host: cfg.Host, Port: cfg.Port, User: cfg.User, Password: cfg.Password,
		VHost: cfg.VHost, Queue: cfg.TmpQueue, Exchange: cfg.TmpExchange,
	}
}

func (c Config) URL() string {
	vhost := c.VHost
	if vhost == "" {
		vhost = "/"
	}
	return fmt.Sprintf("amqp://%s:%s@%s:%d/%s", c.User, c.Password, c.Host, c.Port, trimSlash(vhost))
}

func trimSlash(v string) string {
	if len(v) > 0 && v[0] == '/' {
		return v[1:]
	}
	return v
}

// Dial opens a new AMQP connection.
func Dial(cfg Config) (*amqp.Connection, error) {
	return amqp.Dial(cfg.URL())
}

// Channel opens a channel on conn.
func Channel(conn *amqp.Connection) (*amqp.Channel, error) {
	return conn.Channel()
}
