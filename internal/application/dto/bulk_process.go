package dto

import (
	"time"

	"m-bulk-manager-go/internal/domain/valueobject"
)

// CreateBulkProcessInput mirrors POST /v1/bulkProcesses form params.
type CreateBulkProcessInput struct {
	Key                      string
	Name                     string
	ParentKey                string
	Status                   valueobject.ProcessStatus
	ChunkSize                valueobject.ChunkSize
	SVC                      string
	Items                    uint64
	ClientID                 *int64
	EventID                  *int64
	UserID                   *int64
	UserEmail                string
	UserName                 string
	Tags                     []string
	NotificationTargets      []NotificationTargetInput
	ProcessUserNotifications []int64
}

type NotificationTargetInput struct {
	Type  string
	Value string
}

// UpdateBulkProcessInput mirrors PUT /v1/bulkProcesses/{key}.
type UpdateBulkProcessInput struct {
	Key                      valueobject.ProcessKey
	Status                   *valueobject.ProcessStatus
	Name                     *string
	ChunkSize                *valueobject.ChunkSize
	SVC                      *string
	Items                    *uint64
	Tags                     []string
	NotificationTargets      []NotificationTargetInput
	ProcessUserNotifications []int64
}

// ProcessNotificationOutput is one process_notifications row (PHP ProcessNotificationResource).
type ProcessNotificationOutput struct {
	Type  string `json:"type"`
	Value string `json:"value"`
}

// BulkProcessOutput is the API representation of a bulk process.
type BulkProcessOutput struct {
	Key                      string                      `json:"key"`
	Name                     *string                     `json:"name,omitempty"`
	Status                   string                      `json:"status"`
	ChunkSize                int                         `json:"chunk_size"`
	SVC                      *string                     `json:"svc,omitempty"`
	ClientID                 *int64                      `json:"client_id,omitempty"`
	EventID                  *int64                      `json:"event_id,omitempty"`
	Items                    uint64                      `json:"items"`
	Processed                uint64                      `json:"processed"`
	Failed                   uint64                      `json:"failed"`
	Busy                     bool                        `json:"busy"`
	UserID                   *int64                      `json:"user_id,omitempty"`
	UserName                 *string                     `json:"user_name,omitempty"`
	UserEmail                *string                     `json:"user_email,omitempty"`
	CreatedAt                time.Time                   `json:"created_at"`
	UpdatedAt                time.Time                   `json:"updated_at"`
	ProcessNotifications     []ProcessNotificationOutput `json:"process_notifications"`
	ProcessNotificationUsers []int64                     `json:"process_notification_users"`
	Tags                     []string                    `json:"tags"`
}

// PaginatedBulkProcesses is the list response envelope.
type PaginatedBulkProcesses struct {
	CurrentPage int                 `json:"current_page"`
	LastPage    int                 `json:"last_page"`
	Path        string              `json:"path"`
	From        *int                `json:"from"`
	To          *int                `json:"to"`
	PerPage     int                 `json:"per_page"`
	Total       int                 `json:"total"`
	Data        []BulkProcessOutput `json:"data"`
}

// BulkProcessErrorOutput is one errors list item.
type BulkProcessErrorOutput struct {
	ID        int64     `json:"id"`
	Payload   string    `json:"payload"`
	Status    string    `json:"status"`
	Message   string    `json:"message"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// PaginatedBulkProcessErrors is the errors list envelope.
type PaginatedBulkProcessErrors struct {
	CurrentPage int                      `json:"current_page"`
	LastPage    int                      `json:"last_page"`
	Path        string                   `json:"path"`
	From        *int                     `json:"from"`
	To          *int                     `json:"to"`
	PerPage     int                      `json:"per_page"`
	Total       int                      `json:"total"`
	Data        []BulkProcessErrorOutput `json:"data"`
}

// ListBulkProcessesInput is the query for GET /v1/bulkProcesses.
type ListBulkProcessesInput struct {
	Name     string
	SVC      string
	ClientID int64
	EventID  int64
	Tags     []string
	Page     int
	PerPage  int
	Path     string
	Fields   []string
}

// ListBulkProcessErrorsInput is the query for GET .../errors.
type ListBulkProcessErrorsInput struct {
	Key     valueobject.ProcessKey
	Page    int
	PerPage int
	Path    string
}
