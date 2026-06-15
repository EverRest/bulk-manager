package service_test

import (
	"testing"

	"m-bulk-manager-go/internal/domain/entity"
	domainerrors "m-bulk-manager-go/internal/domain/errors"
	"m-bulk-manager-go/internal/domain/service"
	"m-bulk-manager-go/internal/domain/valueobject"
)

func TestParentChildPolicy_CanStartChild(t *testing.T) {
	p := service.NewParentChildPolicy()
	parentKey, _ := valueobject.NewProcessKey("parent")
	childKey, _ := valueobject.NewProcessKey("child")

	child := &entity.BulkProcess{Key: childKey, ParentKey: &parentKey}
	parentFinished := &entity.BulkProcess{Key: parentKey, Status: valueobject.StatusFinished}
	parentProcessing := &entity.BulkProcess{Key: parentKey, Status: valueobject.StatusProcessing}

	if err := p.CanStartChild(child, parentFinished); err != nil {
		t.Fatalf("finished parent should allow child: %v", err)
	}
	if err := p.CanStartChild(child, parentProcessing); err != domainerrors.ErrParentNotFinished {
		t.Fatalf("processing parent should block child: %v", err)
	}

	orphan := &entity.BulkProcess{Key: childKey}
	if err := p.CanStartChild(orphan, nil); err != nil {
		t.Fatalf("orphan child should pass: %v", err)
	}

	childWithMissingParent := &entity.BulkProcess{Key: childKey, ParentKey: &parentKey}
	if err := p.CanStartChild(childWithMissingParent, nil); err != domainerrors.ErrParentNotFinished {
		t.Fatalf("missing parent should block child: %v", err)
	}
}
