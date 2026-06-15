package service_test

import (
	"testing"

	domainerrors "m-bulk-manager-go/internal/domain/errors"
	"m-bulk-manager-go/internal/domain/service"
	"m-bulk-manager-go/internal/domain/valueobject"
)

func TestProcessLifecyclePolicy_CanActivateRunner(t *testing.T) {
	p := service.NewProcessLifecyclePolicy()

	if !p.CanActivateRunner(valueobject.StatusCreated, valueobject.StatusProcessing) {
		t.Fatal("created -> processing should activate")
	}
	if !p.CanActivateRunner(valueobject.StatusPaused, valueobject.StatusProcessing) {
		t.Fatal("paused -> processing should activate")
	}
	if p.CanActivateRunner(valueobject.StatusFinished, valueobject.StatusProcessing) {
		t.Fatal("finished -> processing should not activate")
	}
	if p.CanActivateRunner(valueobject.StatusCreated, valueobject.StatusCreated) {
		t.Fatal("created -> created should not activate")
	}
}

func TestProcessLifecyclePolicy_ValidateTransitionToProcessing(t *testing.T) {
	p := service.NewProcessLifecyclePolicy()

	for _, s := range []valueobject.ProcessStatus{
		valueobject.StatusCreated,
		valueobject.StatusPaused,
		valueobject.StatusProcessing,
	} {
		if err := p.ValidateTransitionToProcessing(s); err != nil {
			t.Fatalf("status %q should allow processing: %v", s, err)
		}
	}
	if err := p.ValidateTransitionToProcessing(valueobject.StatusFinished); err != domainerrors.ErrInvalidTransition {
		t.Fatalf("finished should reject processing: %v", err)
	}
}
