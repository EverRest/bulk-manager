package bootstrap

import (
	"fmt"

	"m-bulk-manager-go/internal/application/command"
	"m-bulk-manager-go/internal/application/port"
	"m-bulk-manager-go/internal/config"
	"m-bulk-manager-go/internal/domain/repository"
	"m-bulk-manager-go/internal/infrastructure/rabbitmq"
	"m-bulk-manager-go/internal/worker"
)

// Worker wires bulk tmp consumers and the supervisor loop (Stage 8).
type Worker struct {
	Config config.Config
	Infra  *Infrastructure

	RunBulkItem  command.RunBulkItem
	RunBulkChunk command.RunBulkChunk
	Lease        port.Lease
	Processes    repository.BulkProcessRepository

	Supervisor *worker.Supervisor
}

var openInfrastructure = OpenInfrastructure

func NewWorker(cfg config.Config) (*Worker, error) {
	if cfg.App.UseMemory {
		return nil, fmt.Errorf("worker requires real infrastructure (set APP_USE_MEMORY=false)")
	}
	infra, err := openInfrastructure(cfg)
	if err != nil {
		return nil, fmt.Errorf("bootstrap infrastructure: %w", err)
	}

	return &Worker{
		Config:       cfg,
		Infra:        infra,
		RunBulkItem:  infra.RunBulkItem,
		RunBulkChunk: infra.RunBulkChunk,
		Lease:        infra.Lease,
		Processes:    infra.Processes,
		Supervisor: &worker.Supervisor{
			Config:    cfg,
			Processes: infra.Processes,
			Lease:     infra.Lease,
			RunItem:   infra.RunBulkItem,
			RunChunk:  infra.RunBulkChunk,
			Items:     rabbitmq.NewItemListener(cfg.RabbitMQ),
			Chunks:    rabbitmq.NewChunkListener(cfg.RabbitMQ, infra.ChunkStore),
		},
	}, nil
}

func (w *Worker) Close() error {
	if w.Infra != nil {
		return w.Infra.Close()
	}
	return nil
}
