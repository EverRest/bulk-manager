package rabbitmq

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"

	"m-bulk-manager-go/internal/application/dto"
	"m-bulk-manager-go/internal/application/port"
	"m-bulk-manager-go/internal/config"
	"m-bulk-manager-go/internal/domain/valueobject"
	"m-bulk-manager-go/pkg/bulkprocess"
)

var tmpChannelQos = func(ch *amqp.Channel, prefetch int) error {
	return ch.Qos(prefetch, 0, false)
}

var itemChannelQos = func(ch *amqp.Channel) error {
	return ch.Qos(1, 0, false)
}

var tmpOpenChannel = func(conn *amqp.Connection) (*amqp.Channel, error) {
	return conn.Channel()
}

var tmpConsume = func(ch *amqp.Channel, queue string) (<-chan amqp.Delivery, error) {
	return ch.Consume(queue, "", false, false, false, false, nil)
}

var waitThinking = func(ctx context.Context, d time.Duration) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(d):
		return nil
	}
}

func tmpConfig(base config.RabbitMQ, processKey string) Config {
	cfg := TmpFromApp(base)
	cfg.Queue = bulkprocess.TmpQueueName(cfg.Queue, processKey)
	cfg.Exchange = bulkprocess.TmpExchangeName(cfg.Exchange, processKey)
	return cfg
}

// ItemListener consumes bulk.tmp-{key} one message at a time (chunk_size <= 1).
type ItemListener struct {
	Base config.RabbitMQ
}

func NewItemListener(base config.RabbitMQ) *ItemListener {
	return &ItemListener{Base: base}
}

func (l *ItemListener) Listen(ctx context.Context, key valueobject.ProcessKey, thinkingTime time.Duration, handler func(context.Context, dto.BulkMessage) error) error {
	cfg := tmpConfig(l.Base, key.String())
	conn, err := Dial(cfg)
	if err != nil {
		return err
	}
	defer conn.Close()

	ch, err := tmpOpenChannel(conn)
	if err != nil {
		return err
	}
	defer ch.Close()

	if err := itemChannelQos(ch); err != nil {
		return err
	}

	deliveries, err := tmpConsume(ch, cfg.Queue)
	if err != nil {
		return fmt.Errorf("consume %s: %w", cfg.Queue, err)
	}

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case d, ok := <-deliveries:
			if !ok {
				return nil
			}
			if thinkingTime > 0 {
				if err := waitThinking(ctx, thinkingTime); err != nil {
					return err
				}
			}
			var msg dto.BulkMessage
			if err := json.Unmarshal(d.Body, &msg); err != nil {
				_ = d.Ack(false)
				continue
			}
			_ = handler(ctx, msg)
			_ = d.Ack(false)
		}
	}
}

// ChunkListener batches messages into Redis lists then invokes the chunk handler (BulkChunkConsumer parity).
type ChunkListener struct {
	Base       config.RabbitMQ
	ChunkStore port.ChunkStore
}

func NewChunkListener(base config.RabbitMQ, store port.ChunkStore) *ChunkListener {
	return &ChunkListener{Base: base, ChunkStore: store}
}

func (l *ChunkListener) Run(ctx context.Context, key valueobject.ProcessKey, chunkSize int, thinkingTime time.Duration, handler func(context.Context, string) bool) error {
	if chunkSize <= 1 {
		chunkSize = 1
	}
	for {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		done, err := l.consumeBatch(ctx, key, chunkSize, thinkingTime, handler)
		if err != nil {
			return err
		}
		if done {
			return nil
		}
	}
}

func (l *ChunkListener) consumeBatch(ctx context.Context, key valueobject.ProcessKey, chunkSize int, thinkingTime time.Duration, handler func(context.Context, string) bool) (queueEmpty bool, err error) {
	cfg := tmpConfig(l.Base, key.String())
	conn, err := Dial(cfg)
	if err != nil {
		return false, err
	}
	defer conn.Close()

	ch, err := tmpOpenChannel(conn)
	if err != nil {
		return false, err
	}
	defer ch.Close()

	q, err := ch.QueueDeclarePassive(cfg.Queue, true, false, false, false, nil)
	if err != nil {
		return true, nil
	}
	if q.Messages == 0 {
		return true, nil
	}
	available := q.Messages

	if err := tmpChannelQos(ch, chunkSize); err != nil {
		return false, err
	}

	deliveries, err := tmpConsume(ch, cfg.Queue)
	if err != nil {
		return false, err
	}

	index := 1
	var consumerTag string
	var last amqp.Delivery

	for {
		select {
		case <-ctx.Done():
			return false, ctx.Err()
		case d, ok := <-deliveries:
			if !ok {
				return false, fmt.Errorf("delivery channel closed")
			}
			if consumerTag == "" {
				consumerTag = d.ConsumerTag
			}
			if err := l.ChunkStore.Push(ctx, consumerTag, string(d.Body)); err != nil {
				_ = d.Nack(false, true)
				return false, err
			}
			last = d
			index++
			if index > chunkSize || index > available {
				if thinkingTime > 0 {
					select {
					case <-ctx.Done():
						return false, ctx.Err()
					case <-time.After(thinkingTime):
					}
				}
				ok := handler(ctx, consumerTag)
				if ok {
					_ = last.Ack(true)
				} else {
					_ = last.Nack(true, true)
				}
				_ = ch.Cancel(consumerTag, false)
				return false, nil
			}
		}
	}
}
