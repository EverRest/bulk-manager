package command_test

import (
	"context"
	"errors"
	"testing"

	"m-bulk-manager-go/internal/application/command"
	"m-bulk-manager-go/internal/application/dto"
	"m-bulk-manager-go/internal/application/mapper"
	"m-bulk-manager-go/internal/application/query"
	"m-bulk-manager-go/internal/bootstrap"
	"m-bulk-manager-go/internal/domain/entity"
	domainerrors "m-bulk-manager-go/internal/domain/errors"
	"m-bulk-manager-go/internal/domain/service"
	"m-bulk-manager-go/internal/domain/valueobject"
	"m-bulk-manager-go/internal/infrastructure/memory"
	"m-bulk-manager-go/pkg/bulkprocess"
)

func TestProcessInformUseCase_FailAndSkippedLogs(t *testing.T) {
	repos := memory.NewRepos()
	audit := &recordingAudit{}
	informLog := service.NewInformLogPolicy()
	completion := service.NewCompletionPolicy()
	enricher := &mapper.ProcessEnricher{Tags: repos.Tags, Notifications: repos.Notifications}
	lifecycle := service.NewProcessLifecyclePolicy()
	parentChild := service.NewParentChildPolicy()
	tagPolicy := service.NewTagPolicy()
	notifier := memory.NoopNotifier{}
	update := command.NewUpdateBulkProcessUseCase(
		repos.Processes, repos.Tags, repos.Notifications,
		lifecycle, parentChild, tagPolicy, notifier, enricher,
	)
	startChildren := command.NewStartEligibleChildrenUseCase(repos.Processes, parentChild, update)
	processInform := command.NewProcessInformUseCase(
		repos.Processes, repos.Errors, informLog, completion,
		memory.NoopTmpAdmin{}, audit, notifier, startChildren,
	)
	create := command.NewCreateBulkProcessUseCase(
		repos.Processes, repos.Tags, repos.Notifications,
		lifecycle, parentChild, tagPolicy, notifier, enricher,
	)
	listErrors := query.NewListBulkProcessErrorsUseCase(repos.Processes, repos.Errors)

	ctx := context.Background()
	key := "inform-fail"
	if _, err := create.Execute(ctx, dto.CreateBulkProcessInput{
		Key: key, Items: 3, Status: valueobject.StatusProcessing,
	}); err != nil {
		t.Fatal(err)
	}

	err := processInform.Execute(ctx, dto.InformMessage{
		Key: key,
		Logs: []dto.ConsumeLog{
			{Status: bulkprocess.InformStatusFail, Payload: map[string]int{"a": 1}, Message: "failed item"},
			{Status: bulkprocess.InformStatusSkipped, Payload: nil, Message: nil},
			{Status: bulkprocess.InformStatusSuccess, Payload: "{}", Message: 123},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	if audit.errors != 1 || audit.skipped != 1 || audit.success != 1 {
		t.Fatalf("audit counts: success=%d error=%d skipped=%d", audit.success, audit.errors, audit.skipped)
	}

	pk := mustKey(t, key)
	errs, err := listErrors.Execute(ctx, dto.ListBulkProcessErrorsInput{Key: pk})
	if err != nil {
		t.Fatal(err)
	}
	if errs.Total != 2 {
		t.Fatalf("error rows: %d", errs.Total)
	}
}

func TestProcessInformUseCase_InvalidKey(t *testing.T) {
	mem := bootstrap.NewMemory()
	err := mem.ProcessInform.Execute(context.Background(), dto.InformMessage{Key: ""})
	if err != domainerrors.ErrInvalidProcessKey {
		t.Fatalf("err: %v", err)
	}
}

func TestProcessInformUseCase_NotFound(t *testing.T) {
	mem := bootstrap.NewMemory()
	err := mem.ProcessInform.Execute(context.Background(), dto.InformMessage{
		Key:  "missing",
		Logs: []dto.ConsumeLog{{Status: bulkprocess.InformStatusSuccess, Payload: `{}`}},
	})
	if err != domainerrors.ErrNotFound {
		t.Fatalf("err: %v", err)
	}
}

func TestProcessInformUseCase_NotifierError(t *testing.T) {
	repos := memory.NewRepos()
	want := errors.New("notify failed")
	notifier := failingNotifier{err: want}
	enricher := &mapper.ProcessEnricher{Tags: repos.Tags, Notifications: repos.Notifications}
	lifecycle := service.NewProcessLifecyclePolicy()
	parentChild := service.NewParentChildPolicy()
	tagPolicy := service.NewTagPolicy()
	update := command.NewUpdateBulkProcessUseCase(
		repos.Processes, repos.Tags, repos.Notifications,
		lifecycle, parentChild, tagPolicy, memory.NoopNotifier{}, enricher,
	)
	startChildren := command.NewStartEligibleChildrenUseCase(repos.Processes, parentChild, update)
	processInform := command.NewProcessInformUseCase(
		repos.Processes, repos.Errors, service.NewInformLogPolicy(), service.NewCompletionPolicy(),
		memory.NoopTmpAdmin{}, memory.NoopAudit{}, notifier, startChildren,
	)
	create := command.NewCreateBulkProcessUseCase(
		repos.Processes, repos.Tags, repos.Notifications,
		lifecycle, parentChild, tagPolicy, memory.NoopNotifier{}, enricher,
	)
	ctx := context.Background()
	if _, err := create.Execute(ctx, dto.CreateBulkProcessInput{
		Key: "inform-notify", Items: 1, Status: valueobject.StatusProcessing,
	}); err != nil {
		t.Fatal(err)
	}
	err := processInform.Execute(ctx, dto.InformMessage{
		Key:  "inform-notify",
		Logs: []dto.ConsumeLog{{Status: bulkprocess.InformStatusSuccess, Payload: `{}`}},
	})
	if !errors.Is(err, want) {
		t.Fatalf("err: %v", err)
	}
}

type recordingAudit struct {
	success, errors, skipped int
}

func (a *recordingAudit) LogSuccess(context.Context, string, string) { a.success++ }
func (a *recordingAudit) LogError(context.Context, string, string)   { a.errors++ }
func (a *recordingAudit) LogSkipped(context.Context, string, string) { a.skipped++ }

func TestProcessInformUseCase_CompletionTmpAdminError(t *testing.T) {
	repos := memory.NewRepos()
	want := errors.New("tmp cleanup failed")
	tmpAdmin := failingTmpAdmin{err: want}
	enricher := &mapper.ProcessEnricher{Tags: repos.Tags, Notifications: repos.Notifications}
	lifecycle := service.NewProcessLifecyclePolicy()
	parentChild := service.NewParentChildPolicy()
	tagPolicy := service.NewTagPolicy()
	update := command.NewUpdateBulkProcessUseCase(
		repos.Processes, repos.Tags, repos.Notifications,
		lifecycle, parentChild, tagPolicy, memory.NoopNotifier{}, enricher,
	)
	startChildren := command.NewStartEligibleChildrenUseCase(repos.Processes, parentChild, update)
	processInform := command.NewProcessInformUseCase(
		repos.Processes, repos.Errors, service.NewInformLogPolicy(), service.NewCompletionPolicy(),
		tmpAdmin, memory.NoopAudit{}, memory.NoopNotifier{}, startChildren,
	)
	create := command.NewCreateBulkProcessUseCase(
		repos.Processes, repos.Tags, repos.Notifications,
		lifecycle, parentChild, tagPolicy, memory.NoopNotifier{}, enricher,
	)
	ctx := context.Background()
	if _, err := create.Execute(ctx, dto.CreateBulkProcessInput{
		Key: "inform-tmp", Items: 1, Status: valueobject.StatusProcessing,
	}); err != nil {
		t.Fatal(err)
	}
	err := processInform.Execute(ctx, dto.InformMessage{
		Key:  "inform-tmp",
		Logs: []dto.ConsumeLog{{Status: bulkprocess.InformStatusSuccess, Payload: `{}`}},
	})
	if !errors.Is(err, want) {
		t.Fatalf("err: %v", err)
	}
}

type failingTmpAdmin struct {
	err error
}

func (f failingTmpAdmin) DeleteBindings(context.Context, valueobject.ProcessKey) error {
	return f.err
}

func TestProcessInformUseCase_FinishNotifierError(t *testing.T) {
	repos := memory.NewRepos()
	notifier := &finishFailNotifier{}
	enricher := &mapper.ProcessEnricher{Tags: repos.Tags, Notifications: repos.Notifications}
	lifecycle := service.NewProcessLifecyclePolicy()
	parentChild := service.NewParentChildPolicy()
	tagPolicy := service.NewTagPolicy()
	update := command.NewUpdateBulkProcessUseCase(
		repos.Processes, repos.Tags, repos.Notifications,
		lifecycle, parentChild, tagPolicy, memory.NoopNotifier{}, enricher,
	)
	startChildren := command.NewStartEligibleChildrenUseCase(repos.Processes, parentChild, update)
	processInform := command.NewProcessInformUseCase(
		repos.Processes, repos.Errors, service.NewInformLogPolicy(), service.NewCompletionPolicy(),
		memory.NoopTmpAdmin{}, memory.NoopAudit{}, notifier, startChildren,
	)
	create := command.NewCreateBulkProcessUseCase(
		repos.Processes, repos.Tags, repos.Notifications,
		lifecycle, parentChild, tagPolicy, memory.NoopNotifier{}, enricher,
	)
	ctx := context.Background()
	if _, err := create.Execute(ctx, dto.CreateBulkProcessInput{
		Key: "inform-finish-notify", Items: 1, Status: valueobject.StatusProcessing,
	}); err != nil {
		t.Fatal(err)
	}
	err := processInform.Execute(ctx, dto.InformMessage{
		Key:  "inform-finish-notify",
		Logs: []dto.ConsumeLog{{Status: bulkprocess.InformStatusSuccess, Payload: `{}`}},
	})
	if err == nil || err.Error() != "finish notify failed" {
		t.Fatalf("err: %v", err)
	}
}

type finishFailNotifier struct {
	calls int
}

func (f *finishFailNotifier) NotifyBulkProcess(context.Context, *entity.BulkProcess, string) error {
	f.calls++
	if f.calls >= 2 {
		return errors.New("finish notify failed")
	}
	return nil
}
