package command

import (
	"context"
	"fmt"

	"m-bulk-manager-go/internal/application/port"
	"m-bulk-manager-go/internal/domain/repository"
	"m-bulk-manager-go/internal/domain/valueobject"
)

type RunBulkChunkUseCase struct {
	Processes  repository.BulkProcessRepository
	Registry   port.ServiceRegistry
	Client     port.BulkConsumeClient
	Informer   port.Informer
	ChunkStore port.ChunkStore
}

func NewRunBulkChunkUseCase(
	processes repository.BulkProcessRepository,
	registry port.ServiceRegistry,
	client port.BulkConsumeClient,
	informer port.Informer,
	chunkStore port.ChunkStore,
) *RunBulkChunkUseCase {
	return &RunBulkChunkUseCase{
		Processes:  processes,
		Registry:   registry,
		Client:     client,
		Informer:   informer,
		ChunkStore: chunkStore,
	}
}

func (uc *RunBulkChunkUseCase) Execute(ctx context.Context, key valueobject.ProcessKey, consumerTag, baseURL string) error {
	resolved, err := uc.resolveBaseURL(ctx, key, baseURL)
	if err != nil {
		return err
	}

	logs, err := uc.Client.ConsumeChunk(ctx, resolved, consumerTag)
	if err != nil {
		_ = uc.ChunkStore.Delete(ctx, consumerTag)
		return err
	}

	if err := uc.Informer.Inform(ctx, key, logs); err != nil {
		_ = uc.ChunkStore.Delete(ctx, consumerTag)
		return err
	}
	return uc.ChunkStore.Delete(ctx, consumerTag)
}

func (uc *RunBulkChunkUseCase) resolveBaseURL(ctx context.Context, key valueobject.ProcessKey, baseURL string) (string, error) {
	if baseURL != "" {
		return baseURL, nil
	}
	process, err := uc.Processes.FindByKey(ctx, key)
	if err != nil {
		return "", err
	}
	u, err := uc.Registry.Resolve(ctx, process.SVC)
	if err != nil {
		return "", fmt.Errorf(
			`while trying to resolve svc "%s" the bulk worker had a problem: %w`,
			process.SVC, err,
		)
	}
	return u, nil
}
