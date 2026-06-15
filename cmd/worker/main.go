package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"m-bulk-manager-go/internal/bootstrap"
	"m-bulk-manager-go/internal/config"
	"m-bulk-manager-go/pkg/logger"
	"m-bulk-manager-go/pkg/version"
)

func main() {
	cfg := config.Load()
	log := logger.New(cfg.App.LogLevel)
	slog.SetDefault(log)

	if err := run(cfg); err != nil {
		slog.Error("fatal", "error", err)
		os.Exit(1)
	}
}

func run(cfg config.Config) error {
	w, err := bootstrap.NewWorker(cfg)
	if err != nil {
		return fmt.Errorf("bootstrap: %w", err)
	}
	defer w.Close()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	slog.Info("worker starting",
		"version", version.Version,
		"worker_id", cfg.Worker.ID,
		"process_key", cfg.Worker.ProcessKey,
		"chunk", cfg.Worker.ChunkSize,
	)

	if err := w.Supervisor.Run(ctx); err != nil && err != context.Canceled {
		return err
	}
	slog.Info("worker stopped")
	return nil
}
