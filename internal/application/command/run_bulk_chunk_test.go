package command_test

import (
	"context"
	"errors"
	"testing"

	"m-bulk-manager-go/internal/application/command"
	"m-bulk-manager-go/internal/application/dto"
	"m-bulk-manager-go/internal/bootstrap"
	"m-bulk-manager-go/internal/domain/valueobject"
	"m-bulk-manager-go/internal/infrastructure/memory"
	"m-bulk-manager-go/pkg/bulkprocess"
)

func TestRunBulkChunkUseCase_ExplicitBaseURL(t *testing.T) {
	informer := &recordingInformer{}
	chunkStore := &recordingChunkStore{}
	client := &stubConsumeClient{chunkLogs: []dto.ConsumeLog{{Status: bulkprocess.InformStatusSuccess}}}
	uc := command.NewRunBulkChunkUseCase(memory.NewRepos().Processes, memory.StaticRegistry(nil), client, informer, chunkStore)
	key := mustKey(t, "chunk-url")

	if err := uc.Execute(context.Background(), key, "tag-1", "http://direct.test"); err != nil {
		t.Fatal(err)
	}
	if len(informer.logs) != 1 || chunkStore.deleted != 1 {
		t.Fatalf("logs=%d deleted=%d", len(informer.logs), chunkStore.deleted)
	}
}

func TestRunBulkChunkUseCase_ResolveFromProcessSVC(t *testing.T) {
	mem := bootstrap.NewMemory()
	ctx := context.Background()
	key := mustKey(t, "chunk-svc")
	if _, err := mem.Create.Execute(ctx, dto.CreateBulkProcessInput{
		Key: key.String(), Items: 1, SVC: "wfa",
	}); err != nil {
		t.Fatal(err)
	}

	informer := &recordingInformer{}
	chunkStore := &recordingChunkStore{}
	client := &stubConsumeClient{chunkLogs: []dto.ConsumeLog{{Status: bulkprocess.InformStatusSuccess}}}
	registry := memory.StaticRegistry{"wfa": "http://wfa.test"}
	uc := command.NewRunBulkChunkUseCase(mem.Repos.Processes, registry, client, informer, chunkStore)

	if err := uc.Execute(ctx, key, "tag-2", ""); err != nil {
		t.Fatal(err)
	}
	if len(informer.logs) != 1 {
		t.Fatalf("logs: %+v", informer.logs)
	}
}

func TestRunBulkChunkUseCase_ResolveFail(t *testing.T) {
	mem := bootstrap.NewMemory()
	ctx := context.Background()
	key := mustKey(t, "chunk-bad-svc")
	if _, err := mem.Create.Execute(ctx, dto.CreateBulkProcessInput{
		Key: key.String(), Items: 1, SVC: "unknown",
	}); err != nil {
		t.Fatal(err)
	}
	uc := command.NewRunBulkChunkUseCase(
		mem.Repos.Processes, memory.StaticRegistry(nil),
		memory.NoopConsumeClient{}, memory.NoopInformer{}, memory.NoopChunkStore{},
	)
	if err := uc.Execute(ctx, key, "tag-3", ""); err == nil {
		t.Fatal("expected resolve error")
	}
}

func TestRunBulkChunkUseCase_ProcessNotFound(t *testing.T) {
	uc := command.NewRunBulkChunkUseCase(
		memory.NewRepos().Processes, memory.StaticRegistry{"wfa": "http://wfa.test"},
		memory.NoopConsumeClient{}, memory.NoopInformer{}, memory.NoopChunkStore{},
	)
	err := uc.Execute(context.Background(), mustKey(t, "missing"), "tag-4", "")
	if err == nil {
		t.Fatal("expected not found")
	}
}

func TestRunBulkChunkUseCase_ConsumeFailDeletesChunk(t *testing.T) {
	chunkStore := &recordingChunkStore{}
	want := errors.New("chunk failed")
	client := &stubConsumeClient{chunkErr: want}
	uc := command.NewRunBulkChunkUseCase(
		memory.NewRepos().Processes, memory.StaticRegistry{"wfa": "http://wfa.test"},
		client, memory.NoopInformer{}, chunkStore,
	)
	err := uc.Execute(context.Background(), mustKey(t, "x"), "tag-5", "http://wfa.test")
	if !errors.Is(err, want) || chunkStore.deleted != 1 {
		t.Fatalf("err=%v deleted=%d", err, chunkStore.deleted)
	}
}

func TestRunBulkChunkUseCase_InformFailDeletesChunk(t *testing.T) {
	chunkStore := &recordingChunkStore{}
	informer := &failingInformer{err: errors.New("inform failed")}
	client := &stubConsumeClient{chunkLogs: []dto.ConsumeLog{{Status: bulkprocess.InformStatusSuccess}}}
	uc := command.NewRunBulkChunkUseCase(
		memory.NewRepos().Processes, memory.StaticRegistry(nil),
		client, informer, chunkStore,
	)
	err := uc.Execute(context.Background(), mustKey(t, "x"), "tag-6", "http://wfa.test")
	if err == nil || chunkStore.deleted != 1 {
		t.Fatalf("err=%v deleted=%d", err, chunkStore.deleted)
	}
}

type recordingChunkStore struct {
	deleted int
}

func (r *recordingChunkStore) Push(context.Context, string, string) error { return nil }

func (r *recordingChunkStore) Delete(context.Context, string) error {
	r.deleted++
	return nil
}

type failingInformer struct {
	err error
}

func (f *failingInformer) Inform(context.Context, valueobject.ProcessKey, []dto.ConsumeLog) error {
	return f.err
}
