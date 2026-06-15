package service

import (
	"m-bulk-manager-go/internal/domain/entity"
	domainerrors "m-bulk-manager-go/internal/domain/errors"
	"m-bulk-manager-go/internal/domain/valueobject"
)

// ParentChildPolicy gates child process start on parent completion.
type ParentChildPolicy struct{}

func NewParentChildPolicy() *ParentChildPolicy {
	return &ParentChildPolicy{}
}

func (p *ParentChildPolicy) CanStartChild(child *entity.BulkProcess, parent *entity.BulkProcess) error {
	if child.ParentKey == nil {
		return nil
	}
	if parent == nil {
		return domainerrors.ErrParentNotFinished
	}
	if parent.Status != valueobject.StatusFinished {
		return domainerrors.ErrParentNotFinished
	}
	return nil
}
