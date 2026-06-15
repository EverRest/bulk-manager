package logger_test

import (
	"context"
	"log/slog"
	"testing"

	"m-bulk-manager-go/pkg/logger"
)

func TestNew_returnsNonNil(t *testing.T) {
	t.Parallel()
	for _, level := range []string{"debug", "warn", "warning", "error", "info", "", "unknown"} {
		if logger.New(level) == nil {
			t.Fatalf("level %q returned nil", level)
		}
	}
}

func TestNew_levelFiltering(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	cases := []struct {
		level   string
		check   slog.Level
		enabled bool
	}{
		{"debug", slog.LevelDebug, true},
		{"debug", slog.LevelInfo, true},
		{"info", slog.LevelDebug, false},
		{"info", slog.LevelInfo, true},
		{"error", slog.LevelInfo, false},
		{"error", slog.LevelError, true},
		{"warn", slog.LevelWarn, true},
		{"warning", slog.LevelWarn, true},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.level+"_"+tc.check.String(), func(t *testing.T) {
			t.Parallel()
			l := logger.New(tc.level)
			if l.Enabled(ctx, tc.check) != tc.enabled {
				t.Fatalf("Enabled(%v) = %v want %v", tc.check, l.Enabled(ctx, tc.check), tc.enabled)
			}
		})
	}
}
