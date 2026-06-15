package command

import (
	"context"

	"m-bulk-manager-go/internal/application/dto"
	"m-bulk-manager-go/internal/domain/valueobject"
)

type CreateBulkProcess interface {
	Execute(ctx context.Context, input dto.CreateBulkProcessInput) (dto.BulkProcessOutput, error)
}

type UpdateBulkProcess interface {
	Execute(ctx context.Context, input dto.UpdateBulkProcessInput) (dto.BulkProcessOutput, error)
}

type DeleteBulkProcess interface {
	Execute(ctx context.Context, key valueobject.ProcessKey) error
}

type ProcessInform interface {
	Execute(ctx context.Context, msg dto.InformMessage) error
}

type StartEligibleChildren interface {
	Execute(ctx context.Context, parentKey valueobject.ProcessKey) error
}

type RunBulkItem interface {
	Execute(ctx context.Context, key valueobject.ProcessKey, msg dto.BulkMessage) error
}

type RunBulkChunk interface {
	Execute(ctx context.Context, key valueobject.ProcessKey, consumerTag string, baseURL string) error
}
