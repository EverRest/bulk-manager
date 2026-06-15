package service

import "m-bulk-manager-go/internal/domain/entity"

// CompletionPolicy decides when a bulk process is finished.
type CompletionPolicy struct{}

func NewCompletionPolicy() *CompletionPolicy {
	return &CompletionPolicy{}
}

func (c *CompletionPolicy) IsComplete(process *entity.BulkProcess) bool {
	return process.IsComplete()
}
