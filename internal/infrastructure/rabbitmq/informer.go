package rabbitmq

import (
	"context"
	"encoding/json"
	"sync"

	amqp "github.com/rabbitmq/amqp091-go"

	"m-bulk-manager-go/internal/application/dto"
	"m-bulk-manager-go/internal/domain/valueobject"
)

var marshalInformMessage = func(msg dto.InformMessage) ([]byte, error) { return json.Marshal(msg) }

// Informer publishes inform messages to bulk.process (BulkInformer parity).
type Informer struct {
	cfg Config
	mu  sync.Mutex
	ch  *amqp.Channel
}

func NewInformer(conn *amqp.Connection, cfg Config) (*Informer, error) {
	ch, err := conn.Channel()
	if err != nil {
		return nil, err
	}
	return &Informer{cfg: cfg, ch: ch}, nil
}

func (i *Informer) Inform(ctx context.Context, key valueobject.ProcessKey, logs []dto.ConsumeLog) error {
	_ = ctx
	body, err := marshalInformMessage(dto.InformMessage{
		Key:  key.String(),
		Type: "inform",
		Logs: logs,
	})
	if err != nil {
		return err
	}
	i.mu.Lock()
	defer i.mu.Unlock()
	return i.ch.PublishWithContext(ctx, i.cfg.Exchange, "", false, false, amqp.Publishing{
		ContentType:  "application/json",
		Body:         body,
		DeliveryMode: amqp.Persistent,
	})
}
