package mysql

import (
	"context"
	"database/sql"

	domainerrors "m-bulk-manager-go/internal/domain/errors"
	"m-bulk-manager-go/internal/domain/valueobject"
)

// TagRepository manages bulk_process_tags rows.
type TagRepository struct {
	DB *sql.DB
}

func NewTagRepository(db *sql.DB) *TagRepository {
	return &TagRepository{DB: db}
}

func (r *TagRepository) Append(ctx context.Context, key valueobject.ProcessKey, tags []valueobject.Tag) error {
	if len(tags) == 0 {
		return nil
	}
	var exists int
	if err := r.DB.QueryRowContext(ctx, `SELECT 1 FROM bulk_processes WHERE `+"`key`"+` = ?`, key.String()).Scan(&exists); err == sql.ErrNoRows {
		return domainerrors.ErrNotFound
	} else if err != nil {
		return err
	}
	for _, t := range tags {
		if _, err := r.DB.ExecContext(ctx,
			`INSERT INTO bulk_process_tags (tag, bulk_process_key, created_at, updated_at) VALUES (?, ?, NOW(), NOW())`,
			t.String(), key.String(),
		); err != nil {
			return err
		}
	}
	return nil
}

func (r *TagRepository) DeleteByProcessKey(ctx context.Context, key valueobject.ProcessKey) error {
	res, err := r.DB.ExecContext(ctx, `DELETE FROM bulk_process_tags WHERE bulk_process_key = ?`, key.String())
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		var exists int
		err := r.DB.QueryRowContext(ctx, `SELECT 1 FROM bulk_processes WHERE `+"`key`"+` = ?`, key.String()).Scan(&exists)
		if err == sql.ErrNoRows {
			return domainerrors.ErrNotFound
		}
	}
	return nil
}

func (r *TagRepository) ListByProcessKey(ctx context.Context, key valueobject.ProcessKey) ([]string, error) {
	rows, err := r.DB.QueryContext(ctx,
		`SELECT tag FROM bulk_process_tags WHERE bulk_process_key = ? ORDER BY id`, key.String(),
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tags []string
	for rows.Next() {
		var tag string
		if err := rows.Scan(&tag); err != nil {
			return nil, err
		}
		tags = append(tags, tag)
	}
	return tags, rows.Err()
}
