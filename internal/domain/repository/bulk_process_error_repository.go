package repository

import (
	"context"

	"m-bulk-manager-go/internal/domain/entity"
	"m-bulk-manager-go/internal/domain/valueobject"
)

// BulkProcessErrorRepository persists item-level failure logs.
type BulkProcessErrorRepository interface {
	Save(ctx context.Context, record *entity.BulkProcessError) error
	FindByProcessKey(ctx context.Context, key valueobject.ProcessKey, page Page) ([]*entity.BulkProcessError, int, error)
}
