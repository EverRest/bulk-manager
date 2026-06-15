package bootstrap

import (
	"context"
	"fmt"

	"m-bulk-manager-go/internal/application/command"
	"m-bulk-manager-go/internal/application/query"
	"m-bulk-manager-go/internal/config"
	httptransport "m-bulk-manager-go/internal/transport/http"
	"m-bulk-manager-go/internal/transport/http/handler"
)

// API wires manager HTTP and inform consumer (inform consumer loop: Stage 9).
type API struct {
	Server *httptransport.Server
	Config config.Config
	Infra  *Infrastructure

	CreateBulkProcess command.CreateBulkProcess
	UpdateBulkProcess command.UpdateBulkProcess
	DeleteBulkProcess command.DeleteBulkProcess
	ProcessInform     command.ProcessInform
	GetBulkProcess    query.GetBulkProcess
	ListBulkProcesses query.ListBulkProcesses
	ListErrors        query.ListBulkProcessErrors
}

func NewAPI(cfg config.Config) (*API, error) {
	if cfg.App.UseMemory {
		return newAPIMemory(cfg)
	}
	infra, err := OpenInfrastructure(cfg)
	if err != nil {
		return nil, fmt.Errorf("bootstrap infrastructure: %w", err)
	}
	return wireAPI(cfg, infra), nil
}

func newAPIMemory(cfg config.Config) (*API, error) {
	mem := NewMemory()
	api := &API{
		Config:            cfg,
		CreateBulkProcess: mem.Create,
		UpdateBulkProcess: mem.Update,
		DeleteBulkProcess: mem.Delete,
		ProcessInform:     mem.ProcessInform,
		GetBulkProcess:    mem.GetBulkProcess,
		ListBulkProcesses: mem.ListBulkProcesses,
		ListErrors:        mem.ListErrors,
	}
	api.Server = buildServer(cfg, handler.Deps{
		CreateBulkProcess: api.CreateBulkProcess,
		UpdateBulkProcess: api.UpdateBulkProcess,
		DeleteBulkProcess: api.DeleteBulkProcess,
		GetBulkProcess:    api.GetBulkProcess,
		ListBulkProcesses: api.ListBulkProcesses,
		ListErrors:        api.ListErrors,
	})
	return api, nil
}

func wireAPI(cfg config.Config, infra *Infrastructure) *API {
	api := &API{
		Config:            cfg,
		Infra:             infra,
		CreateBulkProcess: infra.Create,
		UpdateBulkProcess: infra.Update,
		DeleteBulkProcess: infra.Delete,
		ProcessInform:     infra.ProcessInform,
		GetBulkProcess:    infra.GetBulkProcess,
		ListBulkProcesses: infra.ListBulkProcesses,
		ListErrors:        infra.ListErrors,
	}
	api.Server = buildServer(cfg, handler.Deps{
		CreateBulkProcess: api.CreateBulkProcess,
		UpdateBulkProcess: api.UpdateBulkProcess,
		DeleteBulkProcess: api.DeleteBulkProcess,
		GetBulkProcess:    api.GetBulkProcess,
		ListBulkProcesses: api.ListBulkProcesses,
		ListErrors:        api.ListErrors,
	})
	return api
}

func buildServer(cfg config.Config, deps handler.Deps) *httptransport.Server {
	return httptransport.NewServer(cfg.App.HTTPAddr, httptransport.NewRouter(deps))
}

func (api *API) Close() error {
	if api.Infra != nil {
		return api.Infra.Close()
	}
	return nil
}

// RunInformConsumer listens on bulk.process until ctx is cancelled (Stage 9).
// No-op when running in memory mode or inform consumer is not wired.
func (api *API) RunInformConsumer(ctx context.Context) error {
	if api.Infra == nil || api.Infra.InformConsumer == nil {
		return nil
	}
	return api.Infra.InformConsumer.Run(ctx)
}

// InformConsumerEnabled reports whether the API will consume bulk.process messages.
func (api *API) InformConsumerEnabled() bool {
	return api.Infra != nil && api.Infra.InformConsumer != nil
}
