package handler

import (
	"m-bulk-manager-go/internal/application/command"
	"m-bulk-manager-go/internal/application/query"
)

// Deps holds use cases injected into HTTP handlers.
type Deps struct {
	CreateBulkProcess command.CreateBulkProcess
	UpdateBulkProcess command.UpdateBulkProcess
	DeleteBulkProcess command.DeleteBulkProcess
	GetBulkProcess    query.GetBulkProcess
	ListBulkProcesses query.ListBulkProcesses
	ListErrors        query.ListBulkProcessErrors
}
