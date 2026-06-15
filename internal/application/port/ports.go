package port

import (
	"context"

	"m-bulk-manager-go/internal/application/dto"
	"m-bulk-manager-go/internal/domain/entity"
	"m-bulk-manager-go/internal/domain/valueobject"
)

// Informer publishes progress to bulk.process.
type Informer interface {
	Inform(ctx context.Context, key valueobject.ProcessKey, logs []dto.ConsumeLog) error
}

// TmpQueueConsumer listens on bulk.tmp-{key}.
type TmpQueueConsumer interface {
	Listen(ctx context.Context, key valueobject.ProcessKey, handler func(context.Context, dto.BulkMessage) error) error
}

// TmpQueueAdmin manages per-key tmp topology cleanup.
type TmpQueueAdmin interface {
	DeleteBindings(ctx context.Context, key valueobject.ProcessKey) error
}

// BulkConsumeClient calls WFA /api/bulk/consume endpoints.
type BulkConsumeClient interface {
	ConsumeItem(ctx context.Context, baseURL string, msg dto.BulkMessage) (dto.ConsumeLog, error)
	ConsumeChunk(ctx context.Context, baseURL, consumerTag string) ([]dto.ConsumeLog, error)
}

// ServiceRegistry resolves target service base URLs (replaces K8s getUriByAcronym).
type ServiceRegistry interface {
	Resolve(ctx context.Context, acronym string) (string, error)
}

// Notifier sends live notifications on process changes.
type Notifier interface {
	NotifyBulkProcess(ctx context.Context, process *entity.BulkProcess, phase string) error
}

// Lease coordinates single consumer per bulk key (ADR 003).
type Lease interface {
	Acquire(ctx context.Context, key valueobject.ProcessKey, workerID string) (bool, error)
	Renew(ctx context.Context, key valueobject.ProcessKey, workerID string) error
	Release(ctx context.Context, key valueobject.ProcessKey, workerID string) error
}

// AuditLogger mirrors PHP Audit success/error/skip on inform handling.
type AuditLogger interface {
	LogSuccess(ctx context.Context, payload, message string)
	LogError(ctx context.Context, payload, message string)
	LogSkipped(ctx context.Context, payload, message string)
}

// ChunkStore stages chunk-mode messages in Redis lists keyed by consumer tag.
type ChunkStore interface {
	Push(ctx context.Context, consumerTag, body string) error
	Delete(ctx context.Context, consumerTag string) error
}
