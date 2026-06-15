package bootstrap_test

import (
	"context"
	"testing"

	"m-bulk-manager-go/internal/bootstrap"
	"m-bulk-manager-go/internal/config"
)

func TestAPI_InformConsumer_MemoryModeDisabled(t *testing.T) {
	cfg := config.Load()
	cfg.App.UseMemory = true

	api, err := bootstrap.NewAPI(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if api.InformConsumerEnabled() {
		t.Fatal("inform consumer should be disabled in memory mode")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := api.RunInformConsumer(ctx); err != nil {
		t.Fatalf("RunInformConsumer should no-op: %v", err)
	}
}

func TestAPI_InformConsumerEnabled_ProductionRequiresInfra(t *testing.T) {
	cfg := config.Config{App: config.App{UseMemory: false}}
	_, err := bootstrap.NewAPI(cfg)
	if err == nil {
		t.Skip("local infra available — expected connection failure in CI without docker")
	}
}
