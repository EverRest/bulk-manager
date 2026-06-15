package service

import (
	"m-bulk-manager-go/internal/domain/entity"
	"m-bulk-manager-go/internal/domain/valueobject"
)

// InformBatchResult holds counter deltas from an inform message batch.
type InformBatchResult struct {
	ProcessedDelta uint64
	FailedDelta    uint64
	Errors         []*entity.BulkProcessError
}

// InformLogPolicy maps inform log statuses to counter deltas and error rows.
type InformLogPolicy struct{}

func NewInformLogPolicy() *InformLogPolicy {
	return &InformLogPolicy{}
}

func (p *InformLogPolicy) ApplyLog(key valueobject.ProcessKey, status valueobject.InformLogStatus, message string, payload string) InformBatchResult {
	result := InformBatchResult{ProcessedDelta: 1}
	if status.IsSuccess() {
		return result
	}
	result.FailedDelta = 1
	errStatus := entity.ErrorStatusFailed
	if status == valueobject.InformSkipped {
		errStatus = entity.ErrorStatusSkipped
	}
	result.Errors = append(result.Errors, &entity.BulkProcessError{
		BulkProcessKey: key,
		Payload:        payload,
		Status:         errStatus,
		Message:        message,
	})
	return result
}
