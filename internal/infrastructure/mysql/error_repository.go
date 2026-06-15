package mysql

import (
	"context"
	"database/sql"

	"m-bulk-manager-go/internal/domain/entity"
	"m-bulk-manager-go/internal/domain/repository"
	"m-bulk-manager-go/internal/domain/valueobject"
)

// ErrorRepository persists bulk_process_errors rows.
type ErrorRepository struct {
	DB *sql.DB
}

func NewErrorRepository(db *sql.DB) *ErrorRepository {
	return &ErrorRepository{DB: db}
}

func (r *ErrorRepository) Save(ctx context.Context, record *entity.BulkProcessError) error {
	res, err := r.DB.ExecContext(ctx, `
INSERT INTO bulk_process_errors (bulk_process_key, payload, status, message, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?)
`,
		record.BulkProcessKey.String(),
		record.Payload,
		string(record.Status),
		record.Message,
		record.CreatedAt,
		record.UpdatedAt,
	)
	if err != nil {
		return err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	record.ID = id
	return nil
}

func (r *ErrorRepository) FindByProcessKey(ctx context.Context, key valueobject.ProcessKey, page repository.Page) ([]*entity.BulkProcessError, int, error) {
	var total int
	if err := r.DB.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM bulk_process_errors WHERE bulk_process_key = ?`, key.String(),
	).Scan(&total); err != nil {
		return nil, 0, err
	}

	offset := (page.Number - 1) * page.PerPage
	rows, err := r.DB.QueryContext(ctx, `
SELECT id, bulk_process_key, payload, status, message, created_at, updated_at
FROM bulk_process_errors
WHERE bulk_process_key = ?
ORDER BY created_at ASC
LIMIT ? OFFSET ?
`, key.String(), page.PerPage, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var out []*entity.BulkProcessError
	for rows.Next() {
		var (
			e          entity.BulkProcessError
			processKey string
			status     string
		)
		if err := rows.Scan(&e.ID, &processKey, &e.Payload, &status, &e.Message, &e.CreatedAt, &e.UpdatedAt); err != nil {
			return nil, 0, err
		}
		pk, err := valueobject.NewProcessKey(processKey)
		if err != nil {
			return nil, 0, err
		}
		e.BulkProcessKey = pk
		e.Status = entity.ErrorRecordStatus(status)
		out = append(out, &e)
	}
	return out, total, rows.Err()
}
