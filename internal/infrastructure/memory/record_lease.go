package memory

import (
	"context"
	"sync"

	"m-bulk-manager-go/internal/application/port"
	"m-bulk-manager-go/internal/domain/valueobject"
)

// RecordingLease tracks lease acquire/release for tests.
type RecordingLease struct {
	mu       sync.Mutex
	Held     map[string]string
	Attempts map[string]int
}

func NewRecordingLease() *RecordingLease {
	return &RecordingLease{
		Held:     make(map[string]string),
		Attempts: make(map[string]int),
	}
}

func (l *RecordingLease) Acquire(_ context.Context, key valueobject.ProcessKey, workerID string) (bool, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	k := key.String()
	l.Attempts[k]++
	if owner, ok := l.Held[k]; ok && owner != workerID {
		return false, nil
	}
	l.Held[k] = workerID
	return true, nil
}

func (l *RecordingLease) Renew(_ context.Context, _ valueobject.ProcessKey, _ string) error {
	return nil
}

func (l *RecordingLease) Release(_ context.Context, key valueobject.ProcessKey, workerID string) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	k := key.String()
	if l.Held[k] == workerID {
		delete(l.Held, k)
	}
	return nil
}

var _ port.Lease = (*RecordingLease)(nil)
