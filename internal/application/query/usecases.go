package query

import (
	"context"

	"m-bulk-manager-go/internal/application/dto"
	"m-bulk-manager-go/internal/domain/valueobject"
)

type GetBulkProcess interface {
	Execute(ctx context.Context, key valueobject.ProcessKey) (dto.BulkProcessOutput, error)
}

type ListBulkProcesses interface {
	Execute(ctx context.Context, input dto.ListBulkProcessesInput) (dto.PaginatedBulkProcesses, error)
}

type ListBulkProcessErrors interface {
	Execute(ctx context.Context, input dto.ListBulkProcessErrorsInput) (dto.PaginatedBulkProcessErrors, error)
}
