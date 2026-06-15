package command

import (
	"context"

	"m-bulk-manager-go/internal/application/dto"
	"m-bulk-manager-go/internal/domain/repository"
	"m-bulk-manager-go/internal/domain/service"
	"m-bulk-manager-go/internal/domain/valueobject"
)

type StartEligibleChildrenUseCase struct {
	Processes   repository.BulkProcessRepository
	ParentChild *service.ParentChildPolicy
	Update      UpdateBulkProcess
}

func NewStartEligibleChildrenUseCase(
	processes repository.BulkProcessRepository,
	parentChild *service.ParentChildPolicy,
	update UpdateBulkProcess,
) *StartEligibleChildrenUseCase {
	return &StartEligibleChildrenUseCase{
		Processes:   processes,
		ParentChild: parentChild,
		Update:      update,
	}
}

func (uc *StartEligibleChildrenUseCase) Execute(ctx context.Context, parentKey valueobject.ProcessKey) error {
	children, err := uc.Processes.FindChildrenToStart(ctx, parentKey)
	if err != nil {
		return err
	}
	if len(children) == 0 {
		return nil
	}

	parent, err := uc.Processes.FindByKey(ctx, parentKey)
	if err != nil {
		return err
	}

	status := valueobject.StatusProcessing
	for _, child := range children {
		if err := uc.ParentChild.CanStartChild(child, parent); err != nil {
			return err
		}
		_, err := uc.Update.Execute(ctx, dto.UpdateBulkProcessInput{
			Key:    child.Key,
			Status: &status,
		})
		if err != nil {
			return err
		}
	}
	return nil
}
