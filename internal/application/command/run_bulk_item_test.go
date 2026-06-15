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

func TestRunBulkItemUseCase_Success(t *testing.T) {
	informer := &recordingInformer{}
	registry := memory.StaticRegistry{"wfa": "http://wfa.test"}
	client := &stubConsumeClient{log: dto.ConsumeLog{Status: bulkprocess.InformStatusSuccess}}
	uc := command.NewRunBulkItemUseCase(registry, client, informer)
	key := mustKey(t, "item-ok")

	if err := uc.Execute(context.Background(), key, dto.BulkMessage{Prefix: "wfa", Data: map[string]any{"id": 1}}); err != nil {
		t.Fatal(err)
	}
	if len(informer.logs) != 1 || informer.logs[0].Status != bulkprocess.InformStatusSuccess {
		t.Fatalf("logs: %+v", informer.logs)
	}
	if informer.logs[0].Payload == nil {
		t.Fatal("expected payload on success log")
	}
}

func TestRunBulkItemUseCase_ResolveFail(t *testing.T) {
	informer := &recordingInformer{}
	uc := command.NewRunBulkItemUseCase(memory.StaticRegistry(nil), memory.NoopConsumeClient{}, informer)
	key := mustKey(t, "item-resolve")

	if err := uc.Execute(context.Background(), key, dto.BulkMessage{Prefix: "missing"}); err != nil {
		t.Fatal(err)
	}
	if len(informer.logs) != 1 || informer.logs[0].Status != bulkprocess.InformStatusFail {
		t.Fatalf("logs: %+v", informer.logs)
	}
}

func TestRunBulkItemUseCase_ConsumeFail(t *testing.T) {
	informer := &recordingInformer{}
	want := errors.New("consume failed")
	client := &stubConsumeClient{err: want}
	uc := command.NewRunBulkItemUseCase(memory.StaticRegistry{"wfa": "http://wfa.test"}, client, informer)
	key := mustKey(t, "item-consume")

	if err := uc.Execute(context.Background(), key, dto.BulkMessage{Prefix: "wfa"}); err != nil {
		t.Fatal(err)
	}
	if len(informer.logs) != 1 || informer.logs[0].Status != bulkprocess.InformStatusFail {
		t.Fatalf("logs: %+v", informer.logs)
	}
}

func TestRunBulkItemUseCase_FillsNilPayload(t *testing.T) {
	informer := &recordingInformer{}
	client := &stubConsumeClient{log: dto.ConsumeLog{Status: bulkprocess.InformStatusSuccess}}
	uc := command.NewRunBulkItemUseCase(memory.StaticRegistry{"wfa": "http://wfa.test"}, client, informer)
	key := mustKey(t, "item-payload")

	if err := uc.Execute(context.Background(), key, dto.BulkMessage{Prefix: "wfa", Entity: "x"}); err != nil {
		t.Fatal(err)
	}
	if informer.logs[0].Payload == nil {
		t.Fatal("expected filled payload")
	}
}

func TestRunBulkItemUseCase_BootstrapNoop(t *testing.T) {
	mem := bootstrap.NewMemory()
	ctx := context.Background()
	key := mustKey(t, "item-mem")
	if _, err := mem.Create.Execute(ctx, dto.CreateBulkProcessInput{Key: key.String(), Items: 1}); err != nil {
		t.Fatal(err)
	}
	if err := mem.RunBulkItem.Execute(ctx, key, dto.BulkMessage{Prefix: "wfa"}); err != nil {
		t.Fatal(err)
	}
}

type recordingInformer struct {
	logs []dto.ConsumeLog
}

func (r *recordingInformer) Inform(_ context.Context, _ valueobject.ProcessKey, logs []dto.ConsumeLog) error {
	r.logs = append(r.logs, logs...)
	return nil
}

type stubConsumeClient struct {
	log       dto.ConsumeLog
	err       error
	chunkLogs []dto.ConsumeLog
	chunkErr  error
}

func (s *stubConsumeClient) ConsumeItem(context.Context, string, dto.BulkMessage) (dto.ConsumeLog, error) {
	if s.err != nil {
		return dto.ConsumeLog{}, s.err
	}
	return s.log, nil
}

func (s *stubConsumeClient) ConsumeChunk(context.Context, string, string) ([]dto.ConsumeLog, error) {
	if s.chunkErr != nil {
		return nil, s.chunkErr
	}
	if s.chunkLogs != nil {
		return s.chunkLogs, nil
	}
	return []dto.ConsumeLog{{Status: bulkprocess.InformStatusSuccess}}, s.err
}
