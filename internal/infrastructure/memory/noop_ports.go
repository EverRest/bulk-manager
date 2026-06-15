package memory

import (
	"context"

	"m-bulk-manager-go/internal/application/dto"
	"m-bulk-manager-go/internal/application/port"
	"m-bulk-manager-go/internal/domain/entity"
	domainerrors "m-bulk-manager-go/internal/domain/errors"
	"m-bulk-manager-go/internal/domain/valueobject"
)

// NoopNotifier discards live notification calls (Stage 6).
type NoopNotifier struct{}

func (NoopNotifier) NotifyBulkProcess(_ context.Context, _ *entity.BulkProcess, _ string) error {
	return nil
}

// NoopTmpAdmin discards queue cleanup (Stage 6).
type NoopTmpAdmin struct{}

func (NoopTmpAdmin) DeleteBindings(_ context.Context, _ valueobject.ProcessKey) error {
	return nil
}

// NoopAudit discards audit lines (Stage 6).
type NoopAudit struct{}

func (NoopAudit) LogSuccess(_ context.Context, _, _ string) { _ = 0 }
func (NoopAudit) LogError(_ context.Context, _, _ string)   { _ = 0 }
func (NoopAudit) LogSkipped(_ context.Context, _, _ string) { _ = 0 }

// NoopInformer records nothing (Stage 6 worker tests inject real fake).
type NoopInformer struct{}

func (NoopInformer) Inform(_ context.Context, _ valueobject.ProcessKey, _ []dto.ConsumeLog) error {
	return nil
}

// NoopConsumeClient returns success without HTTP (Stage 6).
type NoopConsumeClient struct{}

func (NoopConsumeClient) ConsumeItem(_ context.Context, _ string, _ dto.BulkMessage) (dto.ConsumeLog, error) {
	return dto.ConsumeLog{Status: 0}, nil
}

func (NoopConsumeClient) ConsumeChunk(_ context.Context, _, _ string) ([]dto.ConsumeLog, error) {
	return []dto.ConsumeLog{{Status: 0}}, nil
}

// NoopChunkStore discards Redis chunk cleanup (Stage 6).
type NoopChunkStore struct{}

func (NoopChunkStore) Push(_ context.Context, _, _ string) error { return nil }

func (NoopChunkStore) Delete(_ context.Context, _ string) error { return nil }

// StaticRegistry resolves URLs from a map.
type StaticRegistry map[string]string

func (r StaticRegistry) Resolve(_ context.Context, acronym string) (string, error) {
	if u, ok := r[acronym]; ok {
		return u, nil
	}
	return "", domainerrors.ErrNotFound
}

var (
	_ port.Notifier          = NoopNotifier{}
	_ port.TmpQueueAdmin     = NoopTmpAdmin{}
	_ port.AuditLogger       = NoopAudit{}
	_ port.Informer          = NoopInformer{}
	_ port.BulkConsumeClient = NoopConsumeClient{}
	_ port.ChunkStore        = NoopChunkStore{}
	_ port.ServiceRegistry   = StaticRegistry{}
)
