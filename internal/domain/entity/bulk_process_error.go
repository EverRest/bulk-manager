package entity

import (
	"time"

	"m-bulk-manager-go/internal/domain/valueobject"
)

// ErrorRecordStatus is persisted in bulk_process_errors.status.
type ErrorRecordStatus string

const (
	ErrorStatusFailed  ErrorRecordStatus = "failed"
	ErrorStatusSkipped ErrorRecordStatus = "skipped"
)

// BulkProcessError is a failed or skipped item log.
type BulkProcessError struct {
	ID             int64
	BulkProcessKey valueobject.ProcessKey
	Payload        string
	Status         ErrorRecordStatus
	Message        string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}
