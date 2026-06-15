package memory

import (
	"context"
	"testing"

	"m-bulk-manager-go/internal/domain/entity"
	"m-bulk-manager-go/internal/domain/valueobject"
)

func TestRecordingNotifier(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	n := &RecordingNotifier{}
	proc := &entity.BulkProcess{Key: valueobject.ProcessKey("job-1")}

	if err := n.NotifyBulkProcess(ctx, proc, "started"); err != nil {
		t.Fatal(err)
	}
	if err := n.NotifyBulkProcess(ctx, proc, "finished"); err != nil {
		t.Fatal(err)
	}

	snap := n.Snapshot()
	if len(snap) != 2 {
		t.Fatalf("calls: %+v", snap)
	}
	if snap[0].Key != "job-1" || snap[0].Phase != "started" {
		t.Fatalf("first call: %+v", snap[0])
	}
	if snap[1].Phase != "finished" {
		t.Fatalf("second call: %+v", snap[1])
	}

	n.Calls[0].Phase = "mutated"
	if snap[0].Phase == "mutated" {
		t.Fatal("Snapshot should return a copy")
	}
}
