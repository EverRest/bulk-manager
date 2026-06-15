package bootstrap

import (
	"strings"
	"testing"

	"m-bulk-manager-go/internal/application/command"
	"m-bulk-manager-go/internal/config"
	"m-bulk-manager-go/internal/infrastructure/memory"
)

func TestNewWorker_OpenInfrastructureError(t *testing.T) {
	orig := openInfrastructure
	openInfrastructure = func(config.Config) (*Infrastructure, error) {
		return nil, errOpenInfra
	}
	defer func() { openInfrastructure = orig }()

	_, err := NewWorker(config.Config{App: config.App{UseMemory: false}})
	if err == nil || !strings.Contains(err.Error(), "bootstrap infrastructure:") {
		t.Fatalf("err: %v", err)
	}
}

func TestNewWorker_SuccessWithStubInfra(t *testing.T) {
	repos := memory.NewRepos()
	orig := openInfrastructure
	openInfrastructure = func(cfg config.Config) (*Infrastructure, error) {
		return &Infrastructure{
			Config:       cfg,
			Processes:    repos.Processes,
			ChunkStore:   memory.NoopChunkStore{},
			Lease:        memory.NewRecordingLease(),
			RunBulkItem: command.NewRunBulkItemUseCase(
				memory.StaticRegistry{"wfa": "http://wfa"},
				memory.NoopConsumeClient{},
				memory.NoopInformer{},
			),
			RunBulkChunk: command.NewRunBulkChunkUseCase(
				repos.Processes,
				memory.StaticRegistry{"wfa": "http://wfa"},
				memory.NoopConsumeClient{},
				memory.NoopInformer{},
				memory.NoopChunkStore{},
			),
		}, nil
	}
	defer func() { openInfrastructure = orig }()

	w, err := NewWorker(config.Config{App: config.App{UseMemory: false}})
	if err != nil {
		t.Fatal(err)
	}
	if w.Supervisor == nil || w.Processes == nil {
		t.Fatal("expected wired worker")
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
}

var errOpenInfra = errOpenInfraType{}

type errOpenInfraType struct{}

func (errOpenInfraType) Error() string { return "infra down" }
