package query

import (
	"context"

	"m-bulk-manager-go/internal/application/dto"
	"m-bulk-manager-go/internal/application/mapper"
	"m-bulk-manager-go/internal/domain/repository"
)

type ListBulkProcessErrorsUseCase struct {
	Processes repository.BulkProcessRepository
	Errors    repository.BulkProcessErrorRepository
}

func NewListBulkProcessErrorsUseCase(
	processes repository.BulkProcessRepository,
	errors repository.BulkProcessErrorRepository,
) *ListBulkProcessErrorsUseCase {
	return &ListBulkProcessErrorsUseCase{
		Processes: processes,
		Errors:    errors,
	}
}

func (uc *ListBulkProcessErrorsUseCase) Execute(ctx context.Context, input dto.ListBulkProcessErrorsInput) (dto.PaginatedBulkProcessErrors, error) {
	if _, err := uc.Processes.FindByKey(ctx, input.Key); err != nil {
		return dto.PaginatedBulkProcessErrors{}, err
	}

	page := input.Page
	if page < 1 {
		page = 1
	}
	perPage := input.PerPage
	if perPage < 1 {
		perPage = 15
	}

	items, total, err := uc.Errors.FindByProcessKey(ctx, input.Key, repository.Page{Number: page, PerPage: perPage})
	if err != nil {
		return dto.PaginatedBulkProcessErrors{}, err
	}
	return mapper.PaginateErrors(items, total, page, perPage, input.Path), nil
}
