//go:build integration

package bootstrap

import (
	"errors"
	"strings"
	"testing"

	amqp "github.com/rabbitmq/amqp091-go"

	"m-bulk-manager-go/internal/application/command"
	"m-bulk-manager-go/internal/config"
	"m-bulk-manager-go/internal/infrastructure/rabbitmq"
)

func TestOpenInfrastructure_InformerFailure(t *testing.T) {
	cfg := config.Load()
	cfg.App.UseMemory = false

	orig := newInformer
	newInformer = func(_ *amqp.Connection, _ rabbitmq.Config) (*rabbitmq.Informer, error) {
		return nil, errors.New("informer failed")
	}
	defer func() { newInformer = orig }()

	_, err := OpenInfrastructure(cfg)
	if err == nil || !strings.Contains(err.Error(), "informer:") {
		t.Fatalf("err: %v", err)
	}
}

func TestOpenInfrastructure_InformConsumerFailure(t *testing.T) {
	cfg := config.Load()
	cfg.App.UseMemory = false

	orig := newInformConsumer
	newInformConsumer = func(_ *amqp.Connection, _ rabbitmq.Config, _ command.ProcessInform) (*rabbitmq.InformConsumer, error) {
		return nil, errors.New("consumer failed")
	}
	defer func() { newInformConsumer = orig }()

	_, err := OpenInfrastructure(cfg)
	if err == nil || !strings.Contains(err.Error(), "inform consumer:") {
		t.Fatalf("err: %v", err)
	}
}
