package httpclient

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	domainerrors "m-bulk-manager-go/internal/domain/errors"
)

// ServiceRegistry resolves service base URLs from env map then schedulable_services table.
type ServiceRegistry struct {
	DB     *sql.DB
	Static map[string]string
}

func NewServiceRegistry(db *sql.DB, static map[string]string) *ServiceRegistry {
	return &ServiceRegistry{DB: db, Static: static}
}

func (r *ServiceRegistry) Resolve(ctx context.Context, acronym string) (string, error) {
	key := strings.ToLower(strings.TrimSpace(acronym))
	if key == "" {
		return "", domainerrors.ErrNotFound
	}
	if u, ok := r.Static[key]; ok && u != "" {
		return strings.TrimRight(u, "/"), nil
	}
	if r.DB == nil {
		return "", domainerrors.ErrNotFound
	}

	var scheme, host string
	var port int
	var active bool
	err := r.DB.QueryRowContext(ctx, `
SELECT scheme, host, port, active FROM schedulable_services WHERE name = ? LIMIT 1
`, acronym).Scan(&scheme, &host, &port, &active)
	if err == sql.ErrNoRows {
		return "", domainerrors.ErrNotFound
	}
	if err != nil {
		return "", err
	}
	if !active {
		return "", domainerrors.ErrNotFound
	}
	if scheme == "" {
		scheme = "http"
	}
	return fmt.Sprintf("%s://%s:%d", scheme, host, port), nil
}
