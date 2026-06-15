package command_test

import (
	"context"
	"testing"

	"m-bulk-manager-go/internal/application/dto"
	"m-bulk-manager-go/internal/bootstrap"
	domainerrors "m-bulk-manager-go/internal/domain/errors"
	"m-bulk-manager-go/internal/domain/valueobject"
)

func TestStartEligibleChildrenUseCase_NoChildren(t *testing.T) {
	mem := bootstrap.NewMemory()
	ctx := context.Background()
	key := mustKey(t, "solo")
	if _, err := mem.Create.Execute(ctx, dto.CreateBulkProcessInput{Key: key.String(), Items: 1}); err != nil {
		t.Fatal(err)
	}
	if err := mem.StartChildren.Execute(ctx, key); err != nil {
		t.Fatal(err)
	}
}

func TestStartEligibleChildrenUseCase_StartsChildren(t *testing.T) {
	mem := bootstrap.NewMemory()
	ctx := context.Background()
	parent := "start-parent"
	child := "start-child"

	if _, err := mem.Create.Execute(ctx, dto.CreateBulkProcessInput{
		Key: parent, Items: 1, Status: valueobject.StatusProcessing,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := mem.Create.Execute(ctx, dto.CreateBulkProcessInput{
		Key: child, ParentKey: parent, Items: 1,
	}); err != nil {
		t.Fatal(err)
	}
	finished := valueobject.StatusFinished
	if _, err := mem.Update.Execute(ctx, dto.UpdateBulkProcessInput{
		Key: mustKey(t, parent), Status: &finished,
	}); err != nil {
		t.Fatal(err)
	}

	if err := mem.StartChildren.Execute(ctx, mustKey(t, parent)); err != nil {
		t.Fatal(err)
	}
	got, err := mem.GetBulkProcess.Execute(ctx, mustKey(t, child))
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != valueobject.StatusProcessing.String() {
		t.Fatalf("child status: %s", got.Status)
	}
}

func TestStartEligibleChildrenUseCase_BlockedChild(t *testing.T) {
	mem := bootstrap.NewMemory()
	ctx := context.Background()
	parent := "block-parent"
	child := "block-child"

	if _, err := mem.Create.Execute(ctx, dto.CreateBulkProcessInput{Key: parent, Items: 1}); err != nil {
		t.Fatal(err)
	}
	if _, err := mem.Create.Execute(ctx, dto.CreateBulkProcessInput{
		Key: child, ParentKey: parent, Items: 1,
	}); err != nil {
		t.Fatal(err)
	}
	// Parent still created — child must not start.
	if err := mem.StartChildren.Execute(ctx, mustKey(t, parent)); err != domainerrors.ErrParentNotFinished {
		t.Fatalf("err: %v", err)
	}
}
