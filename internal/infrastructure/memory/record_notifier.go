package memory

import (
	"context"
	"sync"

	"m-bulk-manager-go/internal/application/port"
	"m-bulk-manager-go/internal/domain/entity"
)

// NotificationCall records one NotifyBulkProcess invocation (tests).
type NotificationCall struct {
	Key   string
	Phase string
}

// RecordingNotifier captures live notification calls.
type RecordingNotifier struct {
	mu    sync.Mutex
	Calls []NotificationCall
}

func (n *RecordingNotifier) NotifyBulkProcess(_ context.Context, process *entity.BulkProcess, phase string) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.Calls = append(n.Calls, NotificationCall{Key: process.Key.String(), Phase: phase})
	return nil
}

func (n *RecordingNotifier) Snapshot() []NotificationCall {
	n.mu.Lock()
	defer n.mu.Unlock()
	out := make([]NotificationCall, len(n.Calls))
	copy(out, n.Calls)
	return out
}

var _ port.Notifier = (*RecordingNotifier)(nil)
