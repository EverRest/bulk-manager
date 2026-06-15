package bootstrap

import (
	"m-bulk-manager-go/internal/application/command"
	"m-bulk-manager-go/internal/application/mapper"
	"m-bulk-manager-go/internal/application/query"
	"m-bulk-manager-go/internal/domain/service"
	"m-bulk-manager-go/internal/infrastructure/memory"
)

// Memory wires Stage 6 use cases with in-memory repos and noop ports.
type Memory struct {
	Repos memory.Repos

	Create        command.CreateBulkProcess
	Update        command.UpdateBulkProcess
	Delete        command.DeleteBulkProcess
	ProcessInform command.ProcessInform
	StartChildren command.StartEligibleChildren
	RunBulkItem   command.RunBulkItem
	RunBulkChunk  command.RunBulkChunk

	GetBulkProcess    query.GetBulkProcess
	ListBulkProcesses query.ListBulkProcesses
	ListErrors        query.ListBulkProcessErrors
}

func NewMemory() Memory {
	repos := memory.NewRepos()

	lifecycle := service.NewProcessLifecyclePolicy()
	parentChild := service.NewParentChildPolicy()
	tagPolicy := service.NewTagPolicy()
	informLog := service.NewInformLogPolicy()
	completion := service.NewCompletionPolicy()

	notifier := memory.NoopNotifier{}
	tmpAdmin := memory.NoopTmpAdmin{}
	audit := memory.NoopAudit{}
	informer := memory.NoopInformer{}
	consume := memory.NoopConsumeClient{}
	registry := memory.StaticRegistry(nil)
	chunkStore := memory.NoopChunkStore{}

	enricher := &mapper.ProcessEnricher{Tags: repos.Tags, Notifications: repos.Notifications}

	update := command.NewUpdateBulkProcessUseCase(
		repos.Processes, repos.Tags, repos.Notifications,
		lifecycle, parentChild, tagPolicy, notifier, enricher,
	)
	startChildren := command.NewStartEligibleChildrenUseCase(repos.Processes, parentChild, update)

	return Memory{
		Repos: repos,

		Create: command.NewCreateBulkProcessUseCase(
			repos.Processes, repos.Tags, repos.Notifications,
			lifecycle, parentChild, tagPolicy, notifier, enricher,
		),
		Update:        update,
		Delete:        command.NewDeleteBulkProcessUseCase(repos.Processes, repos.Tags, repos.Notifications, tmpAdmin, notifier),
		ProcessInform: command.NewProcessInformUseCase(repos.Processes, repos.Errors, informLog, completion, tmpAdmin, audit, notifier, startChildren),
		StartChildren: startChildren,
		RunBulkItem:   command.NewRunBulkItemUseCase(registry, consume, informer),
		RunBulkChunk:  command.NewRunBulkChunkUseCase(repos.Processes, registry, consume, informer, chunkStore),

		GetBulkProcess:    query.NewGetBulkProcessUseCase(repos.Processes, enricher),
		ListBulkProcesses: query.NewListBulkProcessesUseCase(repos.Processes, enricher),
		ListErrors:        query.NewListBulkProcessErrorsUseCase(repos.Processes, repos.Errors),
	}
}
