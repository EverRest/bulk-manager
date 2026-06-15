package entity

import (
	"time"

	"m-bulk-manager-go/internal/domain/valueobject"
)

// BulkProcess is the aggregate root for bulk orchestration state.
type BulkProcess struct {
	Key       valueobject.ProcessKey
	Name      string
	ParentKey *valueobject.ProcessKey
	Status    valueobject.ProcessStatus
	Busy      bool
	ChunkSize valueobject.ChunkSize
	SVC       string
	Items     uint64
	Processed uint64
	Failed    uint64
	ClientID  *int64
	EventID   *int64
	UserID    *int64
	UserEmail string
	UserName  string
	Tags      []valueobject.Tag
	CreatedAt time.Time
	UpdatedAt time.Time
}

// IsComplete returns true when all items have been reported via inform logs.
func (p *BulkProcess) IsComplete() bool {
	return p.Items > 0 && p.Items == p.Processed
}
