package memory

import (
	"context"
	"testing"

	"m-bulk-manager-go/internal/application/dto"
	domainerrors "m-bulk-manager-go/internal/domain/errors"
	"m-bulk-manager-go/internal/domain/valueobject"
)

func TestNoopPorts(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	key, _ := valueobject.NewProcessKey("k1")

	var notifier NoopNotifier
	if err := notifier.NotifyBulkProcess(ctx, nil, "start"); err != nil {
		t.Fatal(err)
	}

	var tmp NoopTmpAdmin
	if err := tmp.DeleteBindings(ctx, key); err != nil {
		t.Fatal(err)
	}

	var audit NoopAudit
	audit.LogSuccess(ctx, "k", "ok")
	audit.LogError(ctx, "k", "err")
	audit.LogSkipped(ctx, "k", "skip")

	var informer NoopInformer
	if err := informer.Inform(ctx, key, []dto.ConsumeLog{{Status: 0}}); err != nil {
		t.Fatal(err)
	}

	var client NoopConsumeClient
	log, err := client.ConsumeItem(ctx, "http://x", dto.BulkMessage{})
	if err != nil || log.Status != 0 {
		t.Fatalf("ConsumeItem: log=%+v err=%v", log, err)
	}
	logs, err := client.ConsumeChunk(ctx, "http://x", "secret")
	if err != nil || len(logs) != 1 || logs[0].Status != 0 {
		t.Fatalf("ConsumeChunk: logs=%+v err=%v", logs, err)
	}

	var chunks NoopChunkStore
	if err := chunks.Push(ctx, "k", "v"); err != nil {
		t.Fatal(err)
	}
	if err := chunks.Delete(ctx, "k"); err != nil {
		t.Fatal(err)
	}
}

func TestStaticRegistry_Resolve(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	reg := StaticRegistry{"wfa": "http://wfa.local"}
	url, err := reg.Resolve(ctx, "wfa")
	if err != nil || url != "http://wfa.local" {
		t.Fatalf("resolve wfa: url=%q err=%v", url, err)
	}

	_, err = reg.Resolve(ctx, "missing")
	if err != domainerrors.ErrNotFound {
		t.Fatalf("missing: %v", err)
	}
}
