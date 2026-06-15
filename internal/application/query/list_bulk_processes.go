package query

import (
	"context"

	"m-bulk-manager-go/internal/application/dto"
	"m-bulk-manager-go/internal/application/mapper"
	"m-bulk-manager-go/internal/domain/repository"
)

type ListBulkProcessesUseCase struct {
	Processes repository.BulkProcessRepository
	Enricher  *mapper.ProcessEnricher
}

func NewListBulkProcessesUseCase(processes repository.BulkProcessRepository, enricher *mapper.ProcessEnricher) *ListBulkProcessesUseCase {
	return &ListBulkProcessesUseCase{Processes: processes, Enricher: enricher}
}

func (uc *ListBulkProcessesUseCase) Execute(ctx context.Context, input dto.ListBulkProcessesInput) (dto.PaginatedBulkProcesses, error) {
	page := input.Page
	if page < 1 {
		page = 1
	}
	perPage := input.PerPage
	if perPage < 1 {
		perPage = 15
	}

	filter := repository.BulkProcessFilter{
		Name:     input.Name,
		SVC:      input.SVC,
		ClientID: input.ClientID,
		EventID:  input.EventID,
		Tags:     input.Tags,
	}
	items, total, err := uc.Processes.FindFiltered(ctx, filter, repository.Page{Number: page, PerPage: perPage})
	if err != nil {
		return dto.PaginatedBulkProcesses{}, err
	}

	out := mapper.PaginateBulkProcesses(items, total, page, perPage, input.Path)
	for i := range out.Data {
		enriched, err := uc.Enricher.Enrich(ctx, items[i].Key, out.Data[i])
		if err != nil {
			return dto.PaginatedBulkProcesses{}, err
		}
		out.Data[i] = enriched
	}
	return out, nil
}
