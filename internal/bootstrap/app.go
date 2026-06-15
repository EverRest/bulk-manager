package bootstrap

import "m-bulk-manager-go/internal/config"

// App holds shared dependencies wired in bootstrap (Stage 4 skeleton).
type App struct {
	Config config.Config
}

func NewApp(cfg config.Config) *App {
	return &App{Config: cfg}
}
