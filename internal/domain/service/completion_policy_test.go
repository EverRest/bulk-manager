package service_test

import (
	"testing"

	"m-bulk-manager-go/internal/domain/entity"
	"m-bulk-manager-go/internal/domain/service"
)

func TestCompletionPolicy_IsComplete(t *testing.T) {
	t.Parallel()

	p := service.NewCompletionPolicy()

	t.Run("incomplete zero items", func(t *testing.T) {
		t.Parallel()
		proc := &entity.BulkProcess{Items: 0, Processed: 0}
		if p.IsComplete(proc) {
			t.Fatal("zero items should not be complete")
		}
	})

	t.Run("incomplete partial", func(t *testing.T) {
		t.Parallel()
		proc := &entity.BulkProcess{Items: 10, Processed: 3}
		if p.IsComplete(proc) {
			t.Fatal("partial progress should not be complete")
		}
	})

	t.Run("complete", func(t *testing.T) {
		t.Parallel()
		proc := &entity.BulkProcess{Items: 5, Processed: 5}
		if !p.IsComplete(proc) {
			t.Fatal("all items processed should be complete")
		}
	})
}
