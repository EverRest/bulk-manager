package service

import (
	domainerrors "m-bulk-manager-go/internal/domain/errors"
	"m-bulk-manager-go/internal/domain/valueobject"
)

// ProcessLifecyclePolicy validates bulk process status transitions (domain only — no K8s).
type ProcessLifecyclePolicy struct{}

func NewProcessLifecyclePolicy() *ProcessLifecyclePolicy {
	return &ProcessLifecyclePolicy{}
}

// CanActivateRunner returns true when transition to processing should start consumption.
func (p *ProcessLifecyclePolicy) CanActivateRunner(old, new valueobject.ProcessStatus) bool {
	if new != valueobject.StatusProcessing {
		return false
	}
	return old == valueobject.StatusCreated || old == valueobject.StatusPaused
}

// ValidateTransitionToProcessing returns an error if processing is not allowed from old.
func (p *ProcessLifecyclePolicy) ValidateTransitionToProcessing(old valueobject.ProcessStatus) error {
	if old == valueobject.StatusCreated || old == valueobject.StatusPaused || old == valueobject.StatusProcessing {
		return nil
	}
	return domainerrors.ErrInvalidTransition
}
