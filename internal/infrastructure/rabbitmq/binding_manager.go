package rabbitmq

import (
	"context"

	amqp "github.com/rabbitmq/amqp091-go"

	"m-bulk-manager-go/internal/config"
	"m-bulk-manager-go/internal/domain/valueobject"
	"m-bulk-manager-go/pkg/bulkprocess"
)

var bindingOpenChannel = func(conn *amqp.Connection) (*amqp.Channel, error) {
	return conn.Channel()
}

// BindingManager deletes per-key tmp queue and exchange on process finish.
type BindingManager struct {
	base config.RabbitMQ
}

func NewBindingManager(base config.RabbitMQ) *BindingManager {
	return &BindingManager{base: base}
}

func (m *BindingManager) DeleteBindings(ctx context.Context, key valueobject.ProcessKey) error {
	cfg := TmpFromApp(m.base)
	cfg.Queue = bulkprocess.TmpQueueName(cfg.Queue, key.String())
	cfg.Exchange = bulkprocess.TmpExchangeName(cfg.Exchange, key.String())

	conn, err := Dial(cfg)
	if err != nil {
		return err
	}
	defer conn.Close()

	ch, err := bindingOpenChannel(conn)
	if err != nil {
		return err
	}
	defer ch.Close()

	if cfg.Exchange != "" {
		_ = ch.ExchangeDelete(cfg.Exchange, false, false)
	}
	if cfg.Queue != "" {
		_, _ = ch.QueueDelete(cfg.Queue, false, false, false)
	}
	return nil
}
