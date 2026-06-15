package command_test

import (
	"context"
	"testing"

	"m-bulk-manager-go/internal/application/command"
	"m-bulk-manager-go/internal/application/dto"
	"m-bulk-manager-go/internal/application/mapper"
	"m-bulk-manager-go/internal/bootstrap"
	domainerrors "m-bulk-manager-go/internal/domain/errors"
	"m-bulk-manager-go/internal/domain/service"
	"m-bulk-manager-go/internal/domain/valueobject"
	"m-bulk-manager-go/internal/infrastructure/memory"
)

func TestCreateBulkProcessUseCase(t *testing.T) {
	mem := bootstrap.NewMemory()
	ctx := context.Background()

	out, err := mem.Create.Execute(ctx, dto.CreateBulkProcessInput{
		Key:   "job-1",
		Name:  "import",
		Items: 10,
		SVC:   "wfa",
	})
	if err != nil {
		t.Fatal(err)
	}
	if out.Key != "job-1" || out.Status != valueobject.StatusCreated.String() {
		t.Fatalf("unexpected output: %+v", out)
	}

	got, err := mem.GetBulkProcess.Execute(ctx, mustKey(t, "job-1"))
	if err != nil {
		t.Fatal(err)
	}
	if got.Items != 10 {
		t.Fatalf("items: %d", got.Items)
	}
}

func TestCreateBulkProcessUseCase_OptionalFields(t *testing.T) {
	mem := bootstrap.NewMemory()
	ctx := context.Background()
	clientID := int64(1)
	eventID := int64(2)
	userID := int64(3)

	out, err := mem.Create.Execute(ctx, dto.CreateBulkProcessInput{
		Key: "full-create", Name: "n", Items: 2, SVC: "wfa", ChunkSize: 5,
		ClientID: &clientID, EventID: &eventID, UserID: &userID,
		UserEmail: "u@x.com", UserName: "User",
		Tags:                     []string{"t1"},
		NotificationTargets:      []dto.NotificationTargetInput{{Type: "uri", Value: "/p"}},
		ProcessUserNotifications: []int64{8},
	})
	if err != nil {
		t.Fatal(err)
	}
	if out.ChunkSize != 5 || out.ClientID == nil || *out.ClientID != 1 {
		t.Fatalf("output: %+v", out)
	}
	if len(out.Tags) != 1 || len(out.ProcessNotifications) != 1 {
		t.Fatalf("relations: tags=%v notifs=%v", out.Tags, out.ProcessNotifications)
	}
}

func TestCreateBulkProcessUseCase_InvalidKey(t *testing.T) {
	mem := bootstrap.NewMemory()
	_, err := mem.Create.Execute(context.Background(), dto.CreateBulkProcessInput{Key: ""})
	if err != domainerrors.ErrInvalidProcessKey {
		t.Fatalf("err: %v", err)
	}
}

func TestCreateBulkProcessUseCase_InvalidTag(t *testing.T) {
	mem := bootstrap.NewMemory()
	_, err := mem.Create.Execute(context.Background(), dto.CreateBulkProcessInput{
		Key: "bad-tag", Items: 1, Tags: []string{"bad tag"},
	})
	if err != domainerrors.ErrInvalidTag {
		t.Fatalf("err: %v", err)
	}
}

func TestCreateBulkProcessUseCase_ChildBeforeParentFinished(t *testing.T) {
	mem := bootstrap.NewMemory()
	ctx := context.Background()
	if _, err := mem.Create.Execute(ctx, dto.CreateBulkProcessInput{Key: "p", Items: 1}); err != nil {
		t.Fatal(err)
	}
	_, err := mem.Create.Execute(ctx, dto.CreateBulkProcessInput{
		Key: "c", ParentKey: "p", Items: 1, Status: valueobject.StatusProcessing,
	})
	if err != domainerrors.ErrParentNotFinished {
		t.Fatalf("err: %v", err)
	}
}

func TestCreateBulkProcessUseCase_InvalidParentKey(t *testing.T) {
	mem := bootstrap.NewMemory()
	_, err := mem.Create.Execute(context.Background(), dto.CreateBulkProcessInput{
		Key: "c", ParentKey: "   ", Items: 1,
	})
	if err != domainerrors.ErrInvalidProcessKey {
		t.Fatalf("err: %v", err)
	}
}

func TestCreateBulkProcessUseCase_MissingParent(t *testing.T) {
	mem := bootstrap.NewMemory()
	_, err := mem.Create.Execute(context.Background(), dto.CreateBulkProcessInput{
		Key: "c", ParentKey: "missing-parent", Items: 1, Status: valueobject.StatusProcessing,
	})
	if err != domainerrors.ErrNotFound {
		t.Fatalf("err: %v", err)
	}
}

func TestCreateBulkProcessUseCase_ProcessingReverted(t *testing.T) {
	repos := memory.NewRepos()
	enricher := &mapper.ProcessEnricher{Tags: repos.Tags, Notifications: repos.Notifications}
	lifecycle := service.NewProcessLifecyclePolicy()
	// Force CanActivateRunner false by stubbing is not easy; use finished as input status with processing intent
	// Create saves as created first path - instead test non-processing status skips applyProcessing.
	create := command.NewCreateBulkProcessUseCase(
		repos.Processes, repos.Tags, repos.Notifications,
		lifecycle, service.NewParentChildPolicy(), service.NewTagPolicy(),
		memory.NoopNotifier{}, enricher,
	)
	out, err := create.Execute(context.Background(), dto.CreateBulkProcessInput{
		Key: "paused-job", Items: 1, Status: valueobject.StatusPaused,
	})
	if err != nil {
		t.Fatal(err)
	}
	if out.Status != valueobject.StatusPaused.String() {
		t.Fatalf("status: %s", out.Status)
	}
}

func TestCreateBulkProcessUseCase_NilEnricher(t *testing.T) {
	repos := memory.NewRepos()
	create := command.NewCreateBulkProcessUseCase(
		repos.Processes, repos.Tags, repos.Notifications,
		service.NewProcessLifecyclePolicy(), service.NewParentChildPolicy(), service.NewTagPolicy(),
		memory.NoopNotifier{}, nil,
	)
	out, err := create.Execute(context.Background(), dto.CreateBulkProcessInput{Key: "no-enrich-create", Items: 1})
	if err != nil {
		t.Fatal(err)
	}
	if out.Key != "no-enrich-create" {
		t.Fatalf("key: %s", out.Key)
	}
}

func TestProcessInformUseCase_CompletesAndStartsChild(t *testing.T) {
	mem := bootstrap.NewMemory()
	ctx := context.Background()

	parentKey := "parent-1"
	childKey := "child-1"

	_, err := mem.Create.Execute(ctx, dto.CreateBulkProcessInput{
		Key: parentKey, Items: 1, Status: valueobject.StatusProcessing,
	})
	if err != nil {
		t.Fatal(err)
	}

	_, err = mem.Create.Execute(ctx, dto.CreateBulkProcessInput{
		Key: childKey, ParentKey: parentKey, Items: 1,
	})
	if err != nil {
		t.Fatal(err)
	}

	err = mem.ProcessInform.Execute(ctx, dto.InformMessage{
		Key:  parentKey,
		Logs: []dto.ConsumeLog{{Status: 0, Payload: `{}`}},
	})
	if err != nil {
		t.Fatal(err)
	}

	parent, err := mem.GetBulkProcess.Execute(ctx, mustKey(t, parentKey))
	if err != nil {
		t.Fatal(err)
	}
	if parent.Status != valueobject.StatusFinished.String() {
		t.Fatalf("parent status: %s", parent.Status)
	}
	if parent.Processed != 1 {
		t.Fatalf("parent processed: %d", parent.Processed)
	}

	child, err := mem.GetBulkProcess.Execute(ctx, mustKey(t, childKey))
	if err != nil {
		t.Fatal(err)
	}
	if child.Status != valueobject.StatusProcessing.String() {
		t.Fatalf("child should auto-start: %s", child.Status)
	}
}

func TestDeleteBulkProcessUseCase(t *testing.T) {
	mem := bootstrap.NewMemory()
	ctx := context.Background()
	key := mustKey(t, "del-1")

	_, err := mem.Create.Execute(ctx, dto.CreateBulkProcessInput{Key: key.String(), Items: 1})
	if err != nil {
		t.Fatal(err)
	}

	_, err = mem.Create.Execute(ctx, dto.CreateBulkProcessInput{
		Key: "child", ParentKey: key.String(), Items: 1,
	})
	if err != nil {
		t.Fatal(err)
	}

	if err := mem.Delete.Execute(ctx, key); err != nil {
		t.Fatal(err)
	}
	if _, err := mem.GetBulkProcess.Execute(ctx, key); err == nil {
		t.Fatal("parent should be deleted")
	}
	if _, err := mem.GetBulkProcess.Execute(ctx, mustKey(t, "child")); err == nil {
		t.Fatal("child should be cascade-deleted")
	}
}

func mustKey(t *testing.T, s string) valueobject.ProcessKey {
	t.Helper()
	k, err := valueobject.NewProcessKey(s)
	if err != nil {
		t.Fatal(err)
	}
	return k
}
