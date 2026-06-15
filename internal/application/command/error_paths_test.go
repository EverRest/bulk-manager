package command_test

import (
	"context"
	"errors"
	"testing"

	"m-bulk-manager-go/internal/application/command"
	"m-bulk-manager-go/internal/application/dto"
	"m-bulk-manager-go/internal/application/mapper"
	"m-bulk-manager-go/internal/domain/entity"
	"m-bulk-manager-go/internal/domain/repository"
	"m-bulk-manager-go/internal/domain/service"
	"m-bulk-manager-go/internal/domain/valueobject"
	"m-bulk-manager-go/internal/infrastructure/memory"
)

type denyLifecycle struct{}

func (denyLifecycle) CanActivateRunner(_, _ valueobject.ProcessStatus) bool { return false }

type errProcessRepo struct {
	repository.BulkProcessRepository
	saveErr            error
	saveErrOnCall      int
	saveCalls          int
	deleteErr          error
	deleteChildrenErr  error
	findChildrenErr    error
	findByKeyErr       error
	findByKeyErrFor    string
}

func (r *errProcessRepo) Save(ctx context.Context, p *entity.BulkProcess) error {
	r.saveCalls++
	if r.saveErrOnCall > 0 && r.saveCalls == r.saveErrOnCall {
		return r.saveErr
	}
	if r.saveErr != nil && r.saveErrOnCall == 0 {
		return r.saveErr
	}
	return r.BulkProcessRepository.Save(ctx, p)
}

func (r *errProcessRepo) FindByKey(ctx context.Context, key valueobject.ProcessKey) (*entity.BulkProcess, error) {
	if r.findByKeyErr != nil && (r.findByKeyErrFor == "" || key.String() == r.findByKeyErrFor) {
		return nil, r.findByKeyErr
	}
	return r.BulkProcessRepository.FindByKey(ctx, key)
}

func (r *errProcessRepo) Delete(ctx context.Context, key valueobject.ProcessKey) error {
	if r.deleteErr != nil {
		return r.deleteErr
	}
	return r.BulkProcessRepository.Delete(ctx, key)
}

func (r *errProcessRepo) DeleteChildren(ctx context.Context, key valueobject.ProcessKey) error {
	if r.deleteChildrenErr != nil {
		return r.deleteChildrenErr
	}
	return r.BulkProcessRepository.DeleteChildren(ctx, key)
}

func (r *errProcessRepo) FindChildrenToStart(ctx context.Context, key valueobject.ProcessKey) ([]*entity.BulkProcess, error) {
	if r.findChildrenErr != nil {
		return nil, r.findChildrenErr
	}
	return r.BulkProcessRepository.FindChildrenToStart(ctx, key)
}

type errTagRepo struct {
	repository.TagRepository
	appendErr error
}

func (r errTagRepo) Append(ctx context.Context, key valueobject.ProcessKey, tags []valueobject.Tag) error {
	if r.appendErr != nil {
		return r.appendErr
	}
	return r.TagRepository.Append(ctx, key, tags)
}

type errNotificationRepo struct {
	repository.NotificationRepository
	appendErr error
}

func (r errNotificationRepo) Append(ctx context.Context, key valueobject.ProcessKey, targets []repository.NotificationTarget, userIDs []int64) error {
	if r.appendErr != nil {
		return r.appendErr
	}
	return r.NotificationRepository.Append(ctx, key, targets, userIDs)
}

type errErrorRepo struct {
	repository.BulkProcessErrorRepository
	saveErr error
}

func (r errErrorRepo) Save(ctx context.Context, record *entity.BulkProcessError) error {
	if r.saveErr != nil {
		return r.saveErr
	}
	return r.BulkProcessErrorRepository.Save(ctx, record)
}

func newCommandDeps(repos memory.Repos) (
	*service.ParentChildPolicy,
	*service.TagPolicy,
	*mapper.ProcessEnricher,
) {
	return service.NewParentChildPolicy(), service.NewTagPolicy(),
		&mapper.ProcessEnricher{Tags: repos.Tags, Notifications: repos.Notifications}
}

func TestCreateBulkProcessUseCase_DenyLifecycle(t *testing.T) {
	repos := memory.NewRepos()
	parentChild, tagPolicy, enricher := newCommandDeps(repos)
	create := command.NewCreateBulkProcessUseCase(
		repos.Processes, repos.Tags, repos.Notifications,
		denyLifecycle{}, parentChild, tagPolicy, memory.NoopNotifier{}, enricher,
	)
	out, err := create.Execute(context.Background(), dto.CreateBulkProcessInput{
		Key: "deny", Items: 1, Status: valueobject.StatusProcessing,
	})
	if err != nil {
		t.Fatal(err)
	}
	if out.Status != valueobject.StatusCreated.String() {
		t.Fatalf("status: %s", out.Status)
	}
}

func TestCreateBulkProcessUseCase_SaveError(t *testing.T) {
	repos := memory.NewRepos()
	parentChild, tagPolicy, enricher := newCommandDeps(repos)
	want := errors.New("save failed")
	create := command.NewCreateBulkProcessUseCase(
		&errProcessRepo{BulkProcessRepository: repos.Processes, saveErr: want},
		repos.Tags, repos.Notifications,
		service.NewProcessLifecyclePolicy(), parentChild, tagPolicy, memory.NoopNotifier{}, enricher,
	)
	_, err := create.Execute(context.Background(), dto.CreateBulkProcessInput{Key: "save-err", Items: 1})
	if !errors.Is(err, want) {
		t.Fatalf("err: %v", err)
	}
}

func TestCreateBulkProcessUseCase_TagsAppendError(t *testing.T) {
	repos := memory.NewRepos()
	parentChild, tagPolicy, enricher := newCommandDeps(repos)
	want := errors.New("tags failed")
	create := command.NewCreateBulkProcessUseCase(
		repos.Processes,
		errTagRepo{TagRepository: repos.Tags, appendErr: want},
		repos.Notifications,
		service.NewProcessLifecyclePolicy(), parentChild, tagPolicy, memory.NoopNotifier{}, enricher,
	)
	_, err := create.Execute(context.Background(), dto.CreateBulkProcessInput{
		Key: "tag-err", Items: 1, Tags: []string{"a"},
	})
	if !errors.Is(err, want) {
		t.Fatalf("err: %v", err)
	}
}

func TestCreateBulkProcessUseCase_NotificationsAppendError(t *testing.T) {
	repos := memory.NewRepos()
	parentChild, tagPolicy, enricher := newCommandDeps(repos)
	want := errors.New("notif failed")
	create := command.NewCreateBulkProcessUseCase(
		repos.Processes, repos.Tags,
		errNotificationRepo{NotificationRepository: repos.Notifications, appendErr: want},
		service.NewProcessLifecyclePolicy(), parentChild, tagPolicy, memory.NoopNotifier{}, enricher,
	)
	_, err := create.Execute(context.Background(), dto.CreateBulkProcessInput{
		Key: "notif-err", Items: 1,
		NotificationTargets: []dto.NotificationTargetInput{{Type: "uri", Value: "/x"}},
	})
	if !errors.Is(err, want) {
		t.Fatalf("err: %v", err)
	}
}

func TestUpdateBulkProcessUseCase_SaveError(t *testing.T) {
	repos := memory.NewRepos()
	parentChild, tagPolicy, enricher := newCommandDeps(repos)
	lifecycle := service.NewProcessLifecyclePolicy()
	create := command.NewCreateBulkProcessUseCase(
		repos.Processes, repos.Tags, repos.Notifications,
		lifecycle, parentChild, tagPolicy, memory.NoopNotifier{}, enricher,
	)
	ctx := context.Background()
	key := mustKey(t, "upd-save-err")
	if _, err := create.Execute(ctx, dto.CreateBulkProcessInput{Key: key.String(), Items: 1}); err != nil {
		t.Fatal(err)
	}
	want := errors.New("save failed")
	update := command.NewUpdateBulkProcessUseCase(
		&errProcessRepo{BulkProcessRepository: repos.Processes, saveErr: want},
		repos.Tags, repos.Notifications,
		lifecycle, parentChild, tagPolicy, memory.NoopNotifier{}, enricher,
	)
	name := "n"
	_, err := update.Execute(ctx, dto.UpdateBulkProcessInput{Key: key, Name: &name})
	if !errors.Is(err, want) {
		t.Fatalf("err: %v", err)
	}
}

func TestUpdateBulkProcessUseCase_TagsAppendError(t *testing.T) {
	repos := memory.NewRepos()
	parentChild, tagPolicy, enricher := newCommandDeps(repos)
	lifecycle := service.NewProcessLifecyclePolicy()
	create := command.NewCreateBulkProcessUseCase(
		repos.Processes, repos.Tags, repos.Notifications,
		lifecycle, parentChild, tagPolicy, memory.NoopNotifier{}, enricher,
	)
	ctx := context.Background()
	key := mustKey(t, "upd-tag-err")
	if _, err := create.Execute(ctx, dto.CreateBulkProcessInput{Key: key.String(), Items: 1}); err != nil {
		t.Fatal(err)
	}
	want := errors.New("tags failed")
	update := command.NewUpdateBulkProcessUseCase(
		repos.Processes,
		errTagRepo{TagRepository: repos.Tags, appendErr: want},
		repos.Notifications,
		lifecycle, parentChild, tagPolicy, memory.NoopNotifier{}, enricher,
	)
	_, err := update.Execute(ctx, dto.UpdateBulkProcessInput{Key: key, Tags: []string{"x"}})
	if !errors.Is(err, want) {
		t.Fatalf("err: %v", err)
	}
}

func TestUpdateBulkProcessUseCase_NotificationsAppendError(t *testing.T) {
	repos := memory.NewRepos()
	parentChild, tagPolicy, enricher := newCommandDeps(repos)
	lifecycle := service.NewProcessLifecyclePolicy()
	create := command.NewCreateBulkProcessUseCase(
		repos.Processes, repos.Tags, repos.Notifications,
		lifecycle, parentChild, tagPolicy, memory.NoopNotifier{}, enricher,
	)
	ctx := context.Background()
	key := mustKey(t, "upd-notif-err")
	if _, err := create.Execute(ctx, dto.CreateBulkProcessInput{Key: key.String(), Items: 1}); err != nil {
		t.Fatal(err)
	}
	want := errors.New("notif failed")
	update := command.NewUpdateBulkProcessUseCase(
		repos.Processes, repos.Tags,
		errNotificationRepo{NotificationRepository: repos.Notifications, appendErr: want},
		lifecycle, parentChild, tagPolicy, memory.NoopNotifier{}, enricher,
	)
	_, err := update.Execute(ctx, dto.UpdateBulkProcessInput{
		Key: key, NotificationTargets: []dto.NotificationTargetInput{{Type: "uri", Value: "/u"}},
	})
	if !errors.Is(err, want) {
		t.Fatalf("err: %v", err)
	}
}

func TestDeleteBulkProcessUseCase_DeleteChildrenError(t *testing.T) {
	repos := memory.NewRepos()
	want := errors.New("children failed")
	deleteUC := command.NewDeleteBulkProcessUseCase(
		&errProcessRepo{BulkProcessRepository: repos.Processes, deleteChildrenErr: want},
		repos.Tags, repos.Notifications, memory.NoopTmpAdmin{}, memory.NoopNotifier{},
	)
	ctx := context.Background()
	key := mustKey(t, "del-child-err")
	create := command.NewCreateBulkProcessUseCase(
		repos.Processes, repos.Tags, repos.Notifications,
		service.NewProcessLifecyclePolicy(), service.NewParentChildPolicy(), service.NewTagPolicy(),
		memory.NoopNotifier{}, nil,
	)
	if _, err := create.Execute(ctx, dto.CreateBulkProcessInput{Key: key.String(), Items: 1}); err != nil {
		t.Fatal(err)
	}
	if err := deleteUC.Execute(ctx, key); !errors.Is(err, want) {
		t.Fatalf("err: %v", err)
	}
}

func TestDeleteBulkProcessUseCase_DeleteError(t *testing.T) {
	repos := memory.NewRepos()
	want := errors.New("delete failed")
	deleteUC := command.NewDeleteBulkProcessUseCase(
		&errProcessRepo{BulkProcessRepository: repos.Processes, deleteErr: want},
		repos.Tags, repos.Notifications, memory.NoopTmpAdmin{}, memory.NoopNotifier{},
	)
	ctx := context.Background()
	key := mustKey(t, "del-err")
	create := command.NewCreateBulkProcessUseCase(
		repos.Processes, repos.Tags, repos.Notifications,
		service.NewProcessLifecyclePolicy(), service.NewParentChildPolicy(), service.NewTagPolicy(),
		memory.NoopNotifier{}, nil,
	)
	if _, err := create.Execute(ctx, dto.CreateBulkProcessInput{Key: key.String(), Items: 1}); err != nil {
		t.Fatal(err)
	}
	if err := deleteUC.Execute(ctx, key); !errors.Is(err, want) {
		t.Fatalf("err: %v", err)
	}
}

func TestProcessInformUseCase_SaveError(t *testing.T) {
	repos := memory.NewRepos()
	parentChild, tagPolicy, enricher := newCommandDeps(repos)
	lifecycle := service.NewProcessLifecyclePolicy()
	update := command.NewUpdateBulkProcessUseCase(
		repos.Processes, repos.Tags, repos.Notifications,
		lifecycle, parentChild, tagPolicy, memory.NoopNotifier{}, enricher,
	)
	startChildren := command.NewStartEligibleChildrenUseCase(repos.Processes, parentChild, update)
	want := errors.New("save failed")
	processInform := command.NewProcessInformUseCase(
		&errProcessRepo{BulkProcessRepository: repos.Processes, saveErr: want},
		repos.Errors, service.NewInformLogPolicy(), service.NewCompletionPolicy(),
		memory.NoopTmpAdmin{}, memory.NoopAudit{}, memory.NoopNotifier{}, startChildren,
	)
	create := command.NewCreateBulkProcessUseCase(
		repos.Processes, repos.Tags, repos.Notifications,
		lifecycle, parentChild, tagPolicy, memory.NoopNotifier{}, enricher,
	)
	ctx := context.Background()
	key := "inform-save-err"
	if _, err := create.Execute(ctx, dto.CreateBulkProcessInput{
		Key: key, Items: 1, Status: valueobject.StatusProcessing,
	}); err != nil {
		t.Fatal(err)
	}
	err := processInform.Execute(ctx, dto.InformMessage{
		Key: key, Logs: []dto.ConsumeLog{{Status: 0, Payload: `{}`}},
	})
	if !errors.Is(err, want) {
		t.Fatalf("err: %v", err)
	}
}

func TestProcessInformUseCase_ErrorSaveError(t *testing.T) {
	repos := memory.NewRepos()
	parentChild, tagPolicy, enricher := newCommandDeps(repos)
	lifecycle := service.NewProcessLifecyclePolicy()
	update := command.NewUpdateBulkProcessUseCase(
		repos.Processes, repos.Tags, repos.Notifications,
		lifecycle, parentChild, tagPolicy, memory.NoopNotifier{}, enricher,
	)
	startChildren := command.NewStartEligibleChildrenUseCase(repos.Processes, parentChild, update)
	want := errors.New("error save failed")
	processInform := command.NewProcessInformUseCase(
		repos.Processes,
		errErrorRepo{BulkProcessErrorRepository: repos.Errors, saveErr: want},
		service.NewInformLogPolicy(), service.NewCompletionPolicy(),
		memory.NoopTmpAdmin{}, memory.NoopAudit{}, memory.NoopNotifier{}, startChildren,
	)
	create := command.NewCreateBulkProcessUseCase(
		repos.Processes, repos.Tags, repos.Notifications,
		lifecycle, parentChild, tagPolicy, memory.NoopNotifier{}, enricher,
	)
	ctx := context.Background()
	key := "inform-err-save"
	if _, err := create.Execute(ctx, dto.CreateBulkProcessInput{
		Key: key, Items: 1, Status: valueobject.StatusProcessing,
	}); err != nil {
		t.Fatal(err)
	}
	err := processInform.Execute(ctx, dto.InformMessage{
		Key: key, Logs: []dto.ConsumeLog{{Status: 1, Payload: `{}`, Message: "fail"}},
	})
	if !errors.Is(err, want) {
		t.Fatalf("err: %v", err)
	}
}

func TestStartEligibleChildrenUseCase_FindChildrenError(t *testing.T) {
	repos := memory.NewRepos()
	parentChild, tagPolicy, enricher := newCommandDeps(repos)
	lifecycle := service.NewProcessLifecyclePolicy()
	update := command.NewUpdateBulkProcessUseCase(
		repos.Processes, repos.Tags, repos.Notifications,
		lifecycle, parentChild, tagPolicy, memory.NoopNotifier{}, enricher,
	)
	want := errors.New("find children failed")
	start := command.NewStartEligibleChildrenUseCase(
		&errProcessRepo{BulkProcessRepository: repos.Processes, findChildrenErr: want},
		parentChild, update,
	)
	err := start.Execute(context.Background(), mustKey(t, "parent"))
	if !errors.Is(err, want) {
		t.Fatalf("err: %v", err)
	}
}

func TestCreateBulkProcessUseCase_NotifyError(t *testing.T) {
	repos := memory.NewRepos()
	parentChild, tagPolicy, enricher := newCommandDeps(repos)
	want := errors.New("notify failed")
	create := command.NewCreateBulkProcessUseCase(
		repos.Processes, repos.Tags, repos.Notifications,
		service.NewProcessLifecyclePolicy(), parentChild, tagPolicy,
		failingNotifier{err: want}, enricher,
	)
	_, err := create.Execute(context.Background(), dto.CreateBulkProcessInput{Key: "notify-err", Items: 1})
	if !errors.Is(err, want) {
		t.Fatalf("err: %v", err)
	}
}

func TestCreateBulkProcessUseCase_ParentCanStartChildError(t *testing.T) {
	repos := memory.NewRepos()
	parentChild, tagPolicy, enricher := newCommandDeps(repos)
	lifecycle := service.NewProcessLifecyclePolicy()
	create := command.NewCreateBulkProcessUseCase(
		repos.Processes, repos.Tags, repos.Notifications,
		lifecycle, parentChild, tagPolicy, memory.NoopNotifier{}, enricher,
	)
	ctx := context.Background()
	parentKey := "parent-block"
	if _, err := create.Execute(ctx, dto.CreateBulkProcessInput{
		Key: parentKey, Items: 1, Status: valueobject.StatusProcessing,
	}); err != nil {
		t.Fatal(err)
	}
	_, err := create.Execute(ctx, dto.CreateBulkProcessInput{
		Key: "child-block", Items: 1, Status: valueobject.StatusProcessing,
		ParentKey: parentKey,
	})
	if err == nil {
		t.Fatal("expected parent child policy error")
	}
}

func TestDeleteBulkProcessUseCase_NotifyError(t *testing.T) {
	repos := memory.NewRepos()
	want := errors.New("notify failed")
	deleteUC := command.NewDeleteBulkProcessUseCase(
		repos.Processes, repos.Tags, repos.Notifications,
		memory.NoopTmpAdmin{}, failingNotifier{err: want},
	)
	ctx := context.Background()
	key := mustKey(t, "del-notify")
	create := command.NewCreateBulkProcessUseCase(
		repos.Processes, repos.Tags, repos.Notifications,
		service.NewProcessLifecyclePolicy(), service.NewParentChildPolicy(), service.NewTagPolicy(),
		memory.NoopNotifier{}, nil,
	)
	if _, err := create.Execute(ctx, dto.CreateBulkProcessInput{Key: key.String(), Items: 1}); err != nil {
		t.Fatal(err)
	}
	if err := deleteUC.Execute(ctx, key); !errors.Is(err, want) {
		t.Fatalf("err: %v", err)
	}
}

type failingUpdate struct {
	command.UpdateBulkProcess
	err error
}

func (f failingUpdate) Execute(context.Context, dto.UpdateBulkProcessInput) (dto.BulkProcessOutput, error) {
	return dto.BulkProcessOutput{}, f.err
}

func TestStartEligibleChildrenUseCase_UpdateError(t *testing.T) {
	repos := memory.NewRepos()
	parentChild, tagPolicy, enricher := newCommandDeps(repos)
	lifecycle := service.NewProcessLifecyclePolicy()
	update := command.NewUpdateBulkProcessUseCase(
		repos.Processes, repos.Tags, repos.Notifications,
		lifecycle, parentChild, tagPolicy, memory.NoopNotifier{}, enricher,
	)
	create := command.NewCreateBulkProcessUseCase(
		repos.Processes, repos.Tags, repos.Notifications,
		lifecycle, parentChild, tagPolicy, memory.NoopNotifier{}, enricher,
	)
	ctx := context.Background()
	parentKey := "parent-upd-err"
	if _, err := create.Execute(ctx, dto.CreateBulkProcessInput{
		Key: parentKey, Items: 1, Status: valueobject.StatusFinished,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := create.Execute(ctx, dto.CreateBulkProcessInput{
		Key: "child-upd-err", Items: 1, ParentKey: parentKey,
	}); err != nil {
		t.Fatal(err)
	}
	want := errors.New("update failed")
	start := command.NewStartEligibleChildrenUseCase(
		repos.Processes, parentChild, failingUpdate{UpdateBulkProcess: update, err: want},
	)
	err := start.Execute(ctx, mustKey(t, parentKey))
	if !errors.Is(err, want) {
		t.Fatalf("err: %v", err)
	}
}

type errParentLookupRepo struct {
	repository.BulkProcessRepository
	parentLookupErr error
}

func (r errParentLookupRepo) FindChildrenToStart(ctx context.Context, key valueobject.ProcessKey) ([]*entity.BulkProcess, error) {
	children, err := r.BulkProcessRepository.FindChildrenToStart(ctx, key)
	if err != nil || len(children) == 0 {
		childKey, _ := valueobject.NewProcessKey("orphan-child")
		return []*entity.BulkProcess{{Key: childKey, Status: valueobject.StatusCreated}}, nil
	}
	return children, nil
}

func (r errParentLookupRepo) FindByKey(ctx context.Context, key valueobject.ProcessKey) (*entity.BulkProcess, error) {
	if r.parentLookupErr != nil {
		return nil, r.parentLookupErr
	}
	return r.BulkProcessRepository.FindByKey(ctx, key)
}

func TestStartEligibleChildrenUseCase_ParentLookupError(t *testing.T) {
	repos := memory.NewRepos()
	parentChild, tagPolicy, enricher := newCommandDeps(repos)
	lifecycle := service.NewProcessLifecyclePolicy()
	update := command.NewUpdateBulkProcessUseCase(
		repos.Processes, repos.Tags, repos.Notifications,
		lifecycle, parentChild, tagPolicy, memory.NoopNotifier{}, enricher,
	)
	want := errors.New("parent lookup failed")
	start := command.NewStartEligibleChildrenUseCase(
		errParentLookupRepo{BulkProcessRepository: repos.Processes, parentLookupErr: want},
		parentChild, update,
	)
	err := start.Execute(context.Background(), mustKey(t, "missing-parent"))
	if !errors.Is(err, want) {
		t.Fatalf("err: %v", err)
	}
}

func TestProcessInformUseCase_FinishSaveError(t *testing.T) {
	repos := memory.NewRepos()
	parentChild, tagPolicy, enricher := newCommandDeps(repos)
	lifecycle := service.NewProcessLifecyclePolicy()
	update := command.NewUpdateBulkProcessUseCase(
		repos.Processes, repos.Tags, repos.Notifications,
		lifecycle, parentChild, tagPolicy, memory.NoopNotifier{}, enricher,
	)
	startChildren := command.NewStartEligibleChildrenUseCase(repos.Processes, parentChild, update)
	want := errors.New("finish save failed")
	processInform := command.NewProcessInformUseCase(
		&errProcessRepo{BulkProcessRepository: repos.Processes, saveErr: want, saveErrOnCall: 2},
		repos.Errors, service.NewInformLogPolicy(), service.NewCompletionPolicy(),
		memory.NoopTmpAdmin{}, memory.NoopAudit{}, memory.NoopNotifier{}, startChildren,
	)
	create := command.NewCreateBulkProcessUseCase(
		repos.Processes, repos.Tags, repos.Notifications,
		lifecycle, parentChild, tagPolicy, memory.NoopNotifier{}, enricher,
	)
	ctx := context.Background()
	key := "inform-finish-save"
	if _, err := create.Execute(ctx, dto.CreateBulkProcessInput{
		Key: key, Items: 1, Status: valueobject.StatusProcessing,
	}); err != nil {
		t.Fatal(err)
	}
	err := processInform.Execute(ctx, dto.InformMessage{
		Key: key, Logs: []dto.ConsumeLog{{Status: 0, Payload: `{}`}},
	})
	if !errors.Is(err, want) {
		t.Fatalf("err: %v", err)
	}
}

func TestUpdateBulkProcessUseCase_ChunkSizeAndSVC(t *testing.T) {
	repos := memory.NewRepos()
	parentChild, tagPolicy, enricher := newCommandDeps(repos)
	lifecycle := service.NewProcessLifecyclePolicy()
	update := command.NewUpdateBulkProcessUseCase(
		repos.Processes, repos.Tags, repos.Notifications,
		lifecycle, parentChild, tagPolicy, memory.NoopNotifier{}, enricher,
	)
	create := command.NewCreateBulkProcessUseCase(
		repos.Processes, repos.Tags, repos.Notifications,
		lifecycle, parentChild, tagPolicy, memory.NoopNotifier{}, enricher,
	)
	ctx := context.Background()
	key := mustKey(t, "upd-fields")
	if _, err := create.Execute(ctx, dto.CreateBulkProcessInput{Key: key.String(), Items: 1, SVC: "old"}); err != nil {
		t.Fatal(err)
	}
	chunk := valueobject.ChunkSize(5)
	svc := "new-svc"
	out, err := update.Execute(ctx, dto.UpdateBulkProcessInput{
		Key: key, ChunkSize: &chunk, SVC: &svc,
	})
	if err != nil {
		t.Fatal(err)
	}
	if out.ChunkSize != 5 || out.SVC == nil || *out.SVC != "new-svc" {
		t.Fatalf("out: %+v", out)
	}
}

func TestUpdateBulkProcessUseCase_ParentLookupError(t *testing.T) {
	repos := memory.NewRepos()
	parentChild, tagPolicy, enricher := newCommandDeps(repos)
	lifecycle := service.NewProcessLifecyclePolicy()
	want := errors.New("parent missing")
	parentKey := mustKey(t, "missing-parent")
	update := command.NewUpdateBulkProcessUseCase(
		&errProcessRepo{BulkProcessRepository: repos.Processes, findByKeyErr: want, findByKeyErrFor: parentKey.String()},
		repos.Tags, repos.Notifications,
		lifecycle, parentChild, tagPolicy, memory.NoopNotifier{}, enricher,
	)
	create := command.NewCreateBulkProcessUseCase(
		repos.Processes, repos.Tags, repos.Notifications,
		lifecycle, parentChild, tagPolicy, memory.NoopNotifier{}, enricher,
	)
	ctx := context.Background()
	childKey := mustKey(t, "child-parent-err")
	if _, err := create.Execute(ctx, dto.CreateBulkProcessInput{
		Key: childKey.String(), Items: 1, ParentKey: parentKey.String(),
	}); err != nil {
		t.Fatal(err)
	}
	processing := valueobject.StatusProcessing
	_, err := update.Execute(ctx, dto.UpdateBulkProcessInput{Key: childKey, Status: &processing})
	if !errors.Is(err, want) {
		t.Fatalf("err: %v", err)
	}
}
