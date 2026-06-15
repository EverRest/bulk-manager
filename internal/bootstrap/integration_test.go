//go:build integration

package bootstrap_test

import (
	"context"
	"testing"

	"m-bulk-manager-go/internal/bootstrap"
	"m-bulk-manager-go/internal/config"
)

func TestIntegration_OpenInfrastructure(t *testing.T) {
	cfg := config.Load()
	cfg.App.UseMemory = false

	infra, err := bootstrap.OpenInfrastructure(cfg)
	if err != nil {
		t.Skip("infrastructure unavailable:", err)
	}
	defer infra.Close()

	repos := infra.Repos()
	if repos.Processes == nil || repos.Errors == nil || repos.Tags == nil || repos.Notifications == nil {
		t.Fatal("expected repos")
	}
}

func TestIntegration_NewWorker(t *testing.T) {
	cfg := config.Load()
	cfg.App.UseMemory = false

	w, err := bootstrap.NewWorker(cfg)
	if err != nil {
		t.Skip("worker infrastructure unavailable:", err)
	}
	defer w.Close()

	if w.Supervisor == nil {
		t.Fatal("expected supervisor")
	}
}

func TestIntegration_NewAPI_Production(t *testing.T) {
	cfg := config.Load()
	cfg.App.UseMemory = false

	api, err := bootstrap.NewAPI(cfg)
	if err != nil {
		t.Skip("api infrastructure unavailable:", err)
	}
	defer api.Close()

	if !api.InformConsumerEnabled() {
		t.Fatal("expected inform consumer enabled")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := api.RunInformConsumer(ctx); err != nil && err != context.Canceled {
		t.Fatalf("RunInformConsumer: %v", err)
	}
}
