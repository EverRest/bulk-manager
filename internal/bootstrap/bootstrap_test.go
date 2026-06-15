package bootstrap

import (
	"context"
	"testing"

	"m-bulk-manager-go/internal/config"
)

func TestNewApp(t *testing.T) {
	t.Parallel()
	cfg := config.Config{App: config.App{Name: "test"}}
	app := NewApp(cfg)
	if app.Config.App.Name != "test" {
		t.Fatalf("app: %+v", app)
	}
}

func TestWireAPI(t *testing.T) {
	t.Parallel()
	cfg := config.Config{App: config.App{HTTPAddr: ":0", UseMemory: false}}
	mem := NewMemory()
	infra := &Infrastructure{
		Config:            cfg,
		Create:            mem.Create,
		Update:            mem.Update,
		Delete:            mem.Delete,
		ProcessInform:     mem.ProcessInform,
		GetBulkProcess:    mem.GetBulkProcess,
		ListBulkProcesses: mem.ListBulkProcesses,
		ListErrors:        mem.ListErrors,
	}
	api := wireAPI(cfg, infra)
	if api.Server == nil || api.CreateBulkProcess == nil || api.Infra != infra {
		t.Fatalf("api: %+v", api)
	}
}

func TestAPIClose_NilInfra(t *testing.T) {
	t.Parallel()
	api := &API{}
	if err := api.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestAPIRunInformConsumer_NilInfra(t *testing.T) {
	t.Parallel()
	api := &API{}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := api.RunInformConsumer(ctx); err != nil {
		t.Fatal(err)
	}
}

func TestAPIRunInformConsumer_NilConsumer(t *testing.T) {
	t.Parallel()
	api := &API{Infra: &Infrastructure{}}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := api.RunInformConsumer(ctx); err != nil {
		t.Fatal(err)
	}
}

func TestInformConsumerEnabled(t *testing.T) {
	t.Parallel()
	if (&API{}).InformConsumerEnabled() {
		t.Fatal("expected disabled without infra")
	}
	if (&API{Infra: &Infrastructure{}}).InformConsumerEnabled() {
		t.Fatal("expected disabled without consumer")
	}
}

func TestNoopAuditMethods(t *testing.T) {
	t.Parallel()
	var a noopAudit
	ctx := context.Background()
	a.LogSuccess(ctx, "k", "ok")
	a.LogError(ctx, "k", "err")
	a.LogSkipped(ctx, "k", "skip")
}

func TestInfrastructureClose_NilFields(t *testing.T) {
	t.Parallel()
	infra := &Infrastructure{}
	if err := infra.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestCloseAll(t *testing.T) {
	t.Parallel()
	closeAll(nil, nil, nil)
}

func TestWorkerClose_NilInfra(t *testing.T) {
	t.Parallel()
	w := &Worker{}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestNewWorker_MemoryModeRejected(t *testing.T) {
	t.Parallel()
	cfg := config.Config{App: config.App{UseMemory: true}}
	_, err := NewWorker(cfg)
	if err == nil {
		t.Fatal("expected error for memory mode")
	}
}
