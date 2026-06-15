package command

import (
	"context"
	"encoding/json"
	"fmt"

	"m-bulk-manager-go/internal/application/dto"
	"m-bulk-manager-go/internal/application/port"
	"m-bulk-manager-go/internal/domain/valueobject"
	"m-bulk-manager-go/pkg/bulkprocess"
)

type RunBulkItemUseCase struct {
	Registry port.ServiceRegistry
	Client   port.BulkConsumeClient
	Informer port.Informer
}

func NewRunBulkItemUseCase(registry port.ServiceRegistry, client port.BulkConsumeClient, informer port.Informer) *RunBulkItemUseCase {
	return &RunBulkItemUseCase{
		Registry: registry,
		Client:   client,
		Informer: informer,
	}
}

func (uc *RunBulkItemUseCase) Execute(ctx context.Context, key valueobject.ProcessKey, msg dto.BulkMessage) error {
	payload := bulkItemPayload(msg)
	log := dto.ConsumeLog{
		Status:  bulkprocess.InformStatusSkipped,
		Message: nil,
		Payload: payload,
	}

	baseURL, err := uc.Registry.Resolve(ctx, msg.Prefix)
	if err != nil {
		log.Status = bulkprocess.InformStatusFail
		log.Message = fmt.Sprintf(
			`While trying to resolve the acronym "%s" the bulk worker had a problem. No service may be linked to the acronym.`,
			msg.Prefix,
		)
		return uc.Informer.Inform(ctx, key, []dto.ConsumeLog{log})
	}

	itemLog, err := uc.Client.ConsumeItem(ctx, baseURL, msg)
	if err != nil {
		log.Status = bulkprocess.InformStatusFail
		log.Message = err.Error()
		return uc.Informer.Inform(ctx, key, []dto.ConsumeLog{log})
	}

	if itemLog.Payload == nil {
		itemLog.Payload = payload
	}
	return uc.Informer.Inform(ctx, key, []dto.ConsumeLog{itemLog})
}

func bulkItemPayload(msg dto.BulkMessage) string {
	b, err := json.Marshal(msg)
	if err != nil {
		return fmt.Sprint(msg)
	}
	return string(b)
}
