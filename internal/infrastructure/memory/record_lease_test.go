package memory

import (
	"context"
	"testing"

	"m-bulk-manager-go/internal/domain/valueobject"
)

func TestRecordingLease(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	key, _ := valueobject.NewProcessKey("proc-1")

	lease := NewRecordingLease()
	if lease.Held == nil || lease.Attempts == nil {
		t.Fatal("NewRecordingLease should init maps")
	}

	ok, err := lease.Acquire(ctx, key, "worker-a")
	if err != nil || !ok {
		t.Fatalf("first acquire: ok=%v err=%v", ok, err)
	}
	if lease.Attempts[key.String()] != 1 {
		t.Fatalf("attempts = %d", lease.Attempts[key.String()])
	}

	ok, err = lease.Acquire(ctx, key, "worker-b")
	if err != nil || ok {
		t.Fatalf("other worker acquire: ok=%v err=%v", ok, err)
	}
	if lease.Attempts[key.String()] != 2 {
		t.Fatalf("attempts = %d", lease.Attempts[key.String()])
	}

	ok, err = lease.Acquire(ctx, key, "worker-a")
	if err != nil || !ok {
		t.Fatalf("same worker re-acquire: ok=%v err=%v", ok, err)
	}
	if lease.Held[key.String()] != "worker-a" {
		t.Fatalf("held = %q", lease.Held[key.String()])
	}

	if err := lease.Renew(ctx, key, "worker-a"); err != nil {
		t.Fatal(err)
	}

	if err := lease.Release(ctx, key, "worker-b"); err != nil {
		t.Fatal(err)
	}
	if _, held := lease.Held[key.String()]; !held {
		t.Fatal("non-owner release should not drop lease")
	}

	if err := lease.Release(ctx, key, "worker-a"); err != nil {
		t.Fatal(err)
	}
	if _, held := lease.Held[key.String()]; held {
		t.Fatal("owner release should drop lease")
	}
}
