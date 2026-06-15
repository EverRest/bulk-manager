package rabbitmq

import (
	amqp "github.com/rabbitmq/amqp091-go"
)

// DeclareInformTopology declares bulk.process exchange, queue, and binding (#).
func DeclareInformTopology(ch *amqp.Channel, cfg Config) error {
	if cfg.Exchange != "" {
		if err := ch.ExchangeDeclare(cfg.Exchange, amqp.ExchangeTopic, true, false, false, false, nil); err != nil {
			return err
		}
	}
	if cfg.Queue != "" {
		if _, err := ch.QueueDeclare(cfg.Queue, true, false, false, false, nil); err != nil {
			return err
		}
	}
	if cfg.Exchange != "" && cfg.Queue != "" {
		return ch.QueueBind(cfg.Queue, "#", cfg.Exchange, false, nil)
	}
	return nil
}
