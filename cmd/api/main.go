package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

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
	app, err := bootstrap.NewAPI(cfg)
	if err != nil {
		return fmt.Errorf("bootstrap: %w", err)
	}
	defer app.Close()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 2)

	go func() {
		slog.Info("http server listening", "addr", cfg.App.HTTPAddr, "version", version.Version)
		if err := app.Server.Run(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- fmt.Errorf("http: %w", err)
		}
	}()

	if app.InformConsumerEnabled() {
		go func() {
			if err := app.RunInformConsumer(ctx); err != nil && ctx.Err() == nil {
				errCh <- fmt.Errorf("inform consumer: %w", err)
			}
		}()
	} else {
		slog.Info("inform consumer disabled (memory mode or not configured)")
	}

	select {
	case <-ctx.Done():
		slog.Info("shutdown signal received")
	case err := <-errCh:
		return err
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := app.Server.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown: %w", err)
	}
	slog.Info("server stopped")
	return nil
}
