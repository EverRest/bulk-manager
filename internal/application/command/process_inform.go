package command

import (
	"context"

	"m-bulk-manager-go/internal/application/dto"
	"m-bulk-manager-go/internal/application/port"
	"m-bulk-manager-go/internal/domain/repository"
	"m-bulk-manager-go/internal/domain/service"
	"m-bulk-manager-go/internal/domain/valueobject"
)

type ProcessInformUseCase struct {
	Processes     repository.BulkProcessRepository
	Errors        repository.BulkProcessErrorRepository
	InformLog     *service.InformLogPolicy
	Completion    *service.CompletionPolicy
	TmpAdmin      port.TmpQueueAdmin
	Audit         port.AuditLogger
	Notifier      port.Notifier
	StartChildren StartEligibleChildren
}

func NewProcessInformUseCase(
	processes repository.BulkProcessRepository,
	errors repository.BulkProcessErrorRepository,
	informLog *service.InformLogPolicy,
	completion *service.CompletionPolicy,
	tmpAdmin port.TmpQueueAdmin,
	audit port.AuditLogger,
	notifier port.Notifier,
	startChildren StartEligibleChildren,
) *ProcessInformUseCase {
	return &ProcessInformUseCase{
		Processes:     processes,
		Errors:        errors,
		InformLog:     informLog,
		Completion:    completion,
		TmpAdmin:      tmpAdmin,
		Audit:         audit,
		Notifier:      notifier,
		StartChildren: startChildren,
	}
}

func (uc *ProcessInformUseCase) Execute(ctx context.Context, msg dto.InformMessage) error {
	key, err := valueobject.NewProcessKey(msg.Key)
	if err != nil {
		return err
	}

	process, err := uc.Processes.FindByKey(ctx, key)
	if err != nil {
		return err
	}

	for _, log := range msg.Logs {
		status := valueobject.InformLogStatus(log.Status)
		payload := stringifyPayload(log.Payload)
		message := stringifyMessage(log.Message)

		result := uc.InformLog.ApplyLog(key, status, message, payload)
		process.Processed += result.ProcessedDelta
		process.Failed += result.FailedDelta

		for _, e := range result.Errors {
			if err := uc.Errors.Save(ctx, e); err != nil {
				return err
			}
		}

		switch {
		case status.IsSuccess():
			uc.Audit.LogSuccess(ctx, payload, message)
		case status == valueobject.InformSkipped:
			uc.Audit.LogSkipped(ctx, payload, message)
		default:
			uc.Audit.LogError(ctx, payload, message)
		}
	}

	if err := uc.Notifier.NotifyBulkProcess(ctx, process, "updating"); err != nil {
		return err
	}
	if err := uc.Processes.Save(ctx, process); err != nil {
		return err
	}

	if !uc.Completion.IsComplete(process) {
		return nil
	}

	process.Status = valueobject.StatusFinished
	if err := uc.Notifier.NotifyBulkProcess(ctx, process, "updating"); err != nil {
		return err
	}
	if err := uc.Processes.Save(ctx, process); err != nil {
		return err
	}
	if err := uc.TmpAdmin.DeleteBindings(ctx, key); err != nil {
		return err
	}
	return uc.StartChildren.Execute(ctx, key)
}
