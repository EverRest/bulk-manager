package worker

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"m-bulk-manager-go/internal/application/command"
	"m-bulk-manager-go/internal/application/dto"
	"m-bulk-manager-go/internal/application/port"
	"m-bulk-manager-go/internal/config"
	"m-bulk-manager-go/internal/domain/repository"
	"m-bulk-manager-go/internal/domain/valueobject"
)

// ItemConsumer listens on per-process tmp queues (single-item mode).
type ItemConsumer interface {
	Listen(ctx context.Context, key valueobject.ProcessKey, thinkingTime time.Duration, handler func(context.Context, dto.BulkMessage) error) error
}

// ChunkConsumer batches tmp queue messages via Redis (chunk mode).
type ChunkConsumer interface {
	Run(ctx context.Context, key valueobject.ProcessKey, chunkSize int, thinkingTime time.Duration, handler func(context.Context, string) bool) error
}

// Supervisor polls for processing bulk keys, acquires leases, and runs tmp consumers.
type Supervisor struct {
	Config    config.Config
	Processes repository.BulkProcessRepository
	Lease     port.Lease
	RunItem   command.RunBulkItem
	RunChunk  command.RunBulkChunk
	Items     ItemConsumer
	Chunks    ChunkConsumer
}

// Run blocks until ctx is cancelled.
func (s *Supervisor) Run(ctx context.Context) error {
	interval := s.Config.Worker.PollInterval
	if interval <= 0 {
		interval = 5 * time.Second
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		if err := s.pollOnce(ctx); err != nil && ctx.Err() == nil {
			slog.Warn("worker poll error", "error", err)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}

func (s *Supervisor) pollOnce(ctx context.Context) error {
	candidates, err := s.discoverKeys(ctx)
	if err != nil {
		return err
	}

	var leased []valueobject.ProcessKey
	for _, key := range candidates {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		acquired, err := s.Lease.Acquire(ctx, key, s.Config.Worker.ID)
		if err != nil {
			slog.Warn("lease acquire failed", "key", key, "error", err)
			continue
		}
		if !acquired {
			continue
		}
		slog.Info("lease acquired", "key", key, "worker", s.Config.Worker.ID)
		leased = append(leased, key)
	}

	if len(leased) == 0 {
		return nil
	}

	limit := s.keyConcurrency()
	sem := make(chan struct{}, limit)
	var wg sync.WaitGroup

	for _, key := range leased {
		if ctx.Err() != nil {
			break
		}
		wg.Add(1)
		key := key
		go func() {
			defer wg.Done()
			select {
			case sem <- struct{}{}:
				defer func() { <-sem }()
			case <-ctx.Done():
				_ = s.Lease.Release(ctx, key, s.Config.Worker.ID)
				return
			}
			s.runKey(ctx, key)
			_ = s.Lease.Release(ctx, key, s.Config.Worker.ID)
			slog.Info("lease released", "key", key)
		}()
	}

	wg.Wait()
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return nil
}

func (s *Supervisor) keyConcurrency() int {
	n := s.Config.Worker.KeyConcurrency
	if n < 1 {
		return 1
	}
	return n
}

func (s *Supervisor) discoverKeys(ctx context.Context) ([]valueobject.ProcessKey, error) {
	if fixed := s.Config.Worker.ProcessKey; fixed != "" {
		k, err := valueobject.NewProcessKey(fixed)
		if err != nil {
			return nil, err
		}
		return []valueobject.ProcessKey{k}, nil
	}
	return s.Processes.FindProcessingKeys(ctx)
}

// DiscoverKeys exposes key discovery for tests and diagnostics.
func (s *Supervisor) DiscoverKeys(ctx context.Context) ([]valueobject.ProcessKey, error) {
	return s.discoverKeys(ctx)
}

func (s *Supervisor) runKey(ctx context.Context, key valueobject.ProcessKey) {
	chunkSize, _ := s.resolveRunParams(ctx, key)

	leaseCtx, stopLease := s.startLeaseRenew(ctx, key)
	defer stopLease()

	thinking := s.Config.Worker.ThinkingTime

	if chunkSize > 1 {
		err := s.Chunks.Run(leaseCtx, key, chunkSize, thinking, func(ctx context.Context, tag string) bool {
			err := s.RunChunk.Execute(ctx, key, tag, "")
			return err == nil
		})
		if err != nil && leaseCtx.Err() == nil {
			slog.Warn("chunk consume stopped", "key", key, "error", err)
		}
		return
	}

	err := s.Items.Listen(leaseCtx, key, thinking, func(ctx context.Context, msg dto.BulkMessage) error {
		return s.RunItem.Execute(ctx, key, msg)
	})
	if err != nil && leaseCtx.Err() == nil {
		slog.Warn("item consume stopped", "key", key, "error", err)
	}
}

func (s *Supervisor) resolveRunParams(ctx context.Context, key valueobject.ProcessKey) (chunkSize int, svc string) {
	if s.Config.Worker.ProcessKey != "" {
		chunkSize = s.Config.Worker.ChunkSize
		if chunkSize <= 0 {
			chunkSize = 1
		}
		return chunkSize, s.Config.Worker.SVC
	}
	process, err := s.Processes.FindByKey(ctx, key)
	if err != nil {
		return 1, ""
	}
	chunkSize = process.ChunkSize.Int()
	if chunkSize <= 0 {
		chunkSize = 1
	}
	return chunkSize, process.SVC
}

func (s *Supervisor) startLeaseRenew(ctx context.Context, key valueobject.ProcessKey) (context.Context, func()) {
	renew := s.Config.Lease.RenewInterval
	if renew <= 0 {
		renew = 60 * time.Second
	}
	leaseCtx, cancel := context.WithCancel(ctx)
	go func() {
		ticker := time.NewTicker(renew)
		defer ticker.Stop()
		for {
			select {
			case <-leaseCtx.Done():
				return
			case <-ticker.C:
				if err := s.Lease.Renew(leaseCtx, key, s.Config.Worker.ID); err != nil {
					slog.Warn("lease renew failed", "key", key, "error", err)
				}
			}
		}
	}()
	return leaseCtx, cancel
}
