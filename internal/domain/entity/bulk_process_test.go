package entity_test

import (
	"testing"

	"m-bulk-manager-go/internal/domain/entity"
	"m-bulk-manager-go/internal/domain/valueobject"
)

func TestBulkProcess_IsComplete(t *testing.T) {
	t.Parallel()
	key, _ := valueobject.NewProcessKey("k1")

	incomplete := &entity.BulkProcess{Key: key, Items: 10, Processed: 5}
	if incomplete.IsComplete() {
		t.Fatal("expected incomplete")
	}

	complete := &entity.BulkProcess{Key: key, Items: 10, Processed: 10}
	if !complete.IsComplete() {
		t.Fatal("expected complete")
	}

	empty := &entity.BulkProcess{Key: key, Items: 0, Processed: 0}
	if empty.IsComplete() {
		t.Fatal("zero items should not be complete")
	}
}
