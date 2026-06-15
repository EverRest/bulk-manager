package worker_test

import (
	"context"
	"testing"

	"m-bulk-manager-go/internal/application/dto"
	"m-bulk-manager-go/internal/bootstrap"
	"m-bulk-manager-go/internal/config"
	"m-bulk-manager-go/internal/domain/valueobject"
	"m-bulk-manager-go/internal/infrastructure/memory"
	"m-bulk-manager-go/internal/worker"
)

func TestDiscoverKeys_FixedProcessKey(t *testing.T) {
	cfg := config.Config{Worker: config.Worker{ProcessKey: "dev-key-1"}}
	mem := bootstrap.NewMemory()
	s := newTestSupervisor(cfg, mem)

	keys, err := s.DiscoverKeys(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(keys) != 1 || keys[0].String() != "dev-key-1" {
		t.Fatalf("keys: %v", keys)
	}
}

func TestDiscoverKeys_ProcessingFromStore(t *testing.T) {
	cfg := config.Config{}
	mem := bootstrap.NewMemory()
	ctx := context.Background()

	_, err := mem.Create.Execute(ctx, dto.CreateBulkProcessInput{
		Key: "proc-1", Items: 1, Status: valueobject.StatusProcessing,
	})
	if err != nil {
		t.Fatal(err)
	}

	s := newTestSupervisor(cfg, mem)
	keys, err := s.DiscoverKeys(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(keys) != 1 || keys[0].String() != "proc-1" {
		t.Fatalf("keys: %v", keys)
	}
}

func newTestSupervisor(cfg config.Config, mem bootstrap.Memory) *worker.Supervisor {
	return &worker.Supervisor{Config: cfg, Processes: mem.Repos.Processes}
}

func TestRecordingLease_Exclusive(t *testing.T) {
	t.Parallel()
	lease := memory.NewRecordingLease()
	ctx := context.Background()
	key, _ := valueobject.NewProcessKey("k1")

	ok, err := lease.Acquire(ctx, key, "w1")
	if err != nil || !ok {
		t.Fatalf("w1 acquire: ok=%v err=%v", ok, err)
	}
	ok, err = lease.Acquire(ctx, key, "w2")
	if err != nil || ok {
		t.Fatalf("w2 should fail: ok=%v err=%v", ok, err)
	}
	_ = lease.Release(ctx, key, "w1")
	ok, err = lease.Acquire(ctx, key, "w2")
	if err != nil || !ok {
		t.Fatalf("w2 after release: ok=%v err=%v", ok, err)
	}
}
