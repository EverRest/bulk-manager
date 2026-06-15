package query

import (
	"context"

	"m-bulk-manager-go/internal/application/dto"
	"m-bulk-manager-go/internal/application/mapper"
	"m-bulk-manager-go/internal/domain/repository"
	"m-bulk-manager-go/internal/domain/valueobject"
)

type GetBulkProcessUseCase struct {
	Processes repository.BulkProcessRepository
	Enricher  *mapper.ProcessEnricher
}

func NewGetBulkProcessUseCase(processes repository.BulkProcessRepository, enricher *mapper.ProcessEnricher) *GetBulkProcessUseCase {
	return &GetBulkProcessUseCase{Processes: processes, Enricher: enricher}
}

func (uc *GetBulkProcessUseCase) Execute(ctx context.Context, key valueobject.ProcessKey) (dto.BulkProcessOutput, error) {
	process, err := uc.Processes.FindByKey(ctx, key)
	if err != nil {
		return dto.BulkProcessOutput{}, err
	}
	out := mapper.BulkProcessToOutput(process)
	return uc.Enricher.Enrich(ctx, key, out)
}
