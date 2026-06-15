package rabbitmq

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"

	"m-bulk-manager-go/internal/application/command"
	"m-bulk-manager-go/internal/application/dto"
)

var reconnectDelay = 5 * time.Second

var informChannelQos = func(ch *amqp.Channel) error {
	return ch.Qos(1, 0, false)
}

// InformConsumer listens on bulk.process and dispatches to ProcessInform use case.
type InformConsumer struct {
	cfg     Config
	conn    *amqp.Connection
	channel *amqp.Channel
	handler command.ProcessInform
}

func NewInformConsumer(conn *amqp.Connection, cfg Config, handler command.ProcessInform) (*InformConsumer, error) {
	c := &InformConsumer{cfg: cfg, conn: conn, handler: handler}
	if err := c.openChannel(); err != nil {
		return nil, err
	}
	return c, nil
}

func (c *InformConsumer) openChannel() error {
	if c.channel != nil {
		_ = c.channel.Close()
	}
	ch, err := c.conn.Channel()
	if err != nil {
		return err
	}
	if err := informChannelQos(ch); err != nil {
		_ = ch.Close()
		return err
	}
	c.channel = ch
	return nil
}

// Run blocks until ctx is cancelled; reconnects on failure (PHP 5s delay parity).
func (c *InformConsumer) Run(ctx context.Context) error {
	slog.Info("inform consumer started", "queue", c.cfg.Queue)
	for {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err := c.openChannel(); err != nil {
			slog.Warn("inform consumer channel open failed", "error", err)
			if wait(ctx, reconnectDelay) {
				return ctx.Err()
			}
			continue
		}
		err := c.consumeOnce(ctx)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil {
			slog.Warn("inform consumer disconnected", "error", err)
		}
		if wait(ctx, reconnectDelay) {
			return ctx.Err()
		}
	}
}

func wait(ctx context.Context, d time.Duration) bool {
	select {
	case <-ctx.Done():
		return true
	case <-time.After(d):
		return false
	}
}

func (c *InformConsumer) consumeOnce(ctx context.Context) error {
	deliveries, err := c.channel.Consume(c.cfg.Queue, "", false, false, false, false, nil)
	if err != nil {
		return err
	}
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case d, ok := <-deliveries:
			if !ok {
				return fmt.Errorf("delivery channel closed")
			}
			c.handleDelivery(ctx, d)
		}
	}
}

func (c *InformConsumer) handleDelivery(ctx context.Context, d amqp.Delivery) {
	var msg dto.InformMessage
	if err := json.Unmarshal(d.Body, &msg); err != nil {
		slog.Warn("inform message unmarshal failed", "error", err)
		_ = d.Ack(false)
		return
	}
	if err := c.handler.Execute(ctx, msg); err != nil {
		slog.Warn("process inform failed", "key", msg.Key, "error", err)
	}
	_ = d.Ack(false)
}

func (c *InformConsumer) Close() error {
	if c.channel != nil {
		return c.channel.Close()
	}
	return nil
}
