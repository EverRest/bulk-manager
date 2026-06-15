package mysql

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"m-bulk-manager-go/internal/domain/entity"
	domainerrors "m-bulk-manager-go/internal/domain/errors"
	"m-bulk-manager-go/internal/domain/repository"
	"m-bulk-manager-go/internal/domain/valueobject"
)

// BulkProcessRepository persists bulk_processes rows.
type BulkProcessRepository struct {
	DB *sql.DB
}

func NewBulkProcessRepository(db *sql.DB) *BulkProcessRepository {
	return &BulkProcessRepository{DB: db}
}

func (r *BulkProcessRepository) FindByKey(ctx context.Context, key valueobject.ProcessKey) (*entity.BulkProcess, error) {
	row := r.DB.QueryRowContext(ctx, bulkProcessSelect+` WHERE `+"`key`"+` = ?`, key.String())
	p, err := scanBulkProcess(row)
	if err == sql.ErrNoRows {
		return nil, domainerrors.ErrNotFound
	}
	return p, err
}

func (r *BulkProcessRepository) FindFiltered(ctx context.Context, filter repository.BulkProcessFilter, page repository.Page) ([]*entity.BulkProcess, int, error) {
	where, args := buildBulkProcessFilter(filter)

	countSQL := `SELECT COUNT(DISTINCT bp.` + "`key`" + `) FROM bulk_processes bp` + where
	var total int
	if err := r.DB.QueryRowContext(ctx, countSQL, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	offset := (page.Number - 1) * page.PerPage
	listSQL := `SELECT bp.` + "`key`" + `, bp.name, bp.bulk_process_key, bp.status, bp.busy, bp.chunk_size, bp.svc,
       bp.items, bp.processed, bp.failed, bp.client_id, bp.event_id, bp.user_id, bp.user_email, bp.user_name,
       bp.created_at, bp.updated_at
FROM bulk_processes bp` + where + ` ORDER BY bp.created_at DESC LIMIT ? OFFSET ?`
	listArgs := append(append([]any{}, args...), page.PerPage, offset)

	rows, err := r.DB.QueryContext(ctx, listSQL, listArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var out []*entity.BulkProcess
	for rows.Next() {
		p, err := scanBulkProcess(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, p)
	}
	return out, total, rows.Err()
}

func buildBulkProcessFilter(filter repository.BulkProcessFilter) (string, []any) {
	var clauses []string
	var args []any
	if filter.Name != "" {
		clauses = append(clauses, "bp.name = ?")
		args = append(args, filter.Name)
	}
	if filter.SVC != "" {
		clauses = append(clauses, "bp.svc = ?")
		args = append(args, filter.SVC)
	}
	if filter.ClientID != 0 {
		clauses = append(clauses, "bp.client_id = ?")
		args = append(args, filter.ClientID)
	}
	if filter.EventID != 0 {
		clauses = append(clauses, "bp.event_id = ?")
		args = append(args, filter.EventID)
	}
	if len(filter.Tags) > 0 {
		placeholders := strings.Repeat("?,", len(filter.Tags))
		placeholders = strings.TrimSuffix(placeholders, ",")
		clauses = append(clauses, fmt.Sprintf(
			`EXISTS (SELECT 1 FROM bulk_process_tags t WHERE t.bulk_process_key = bp.`+"`key`"+` AND t.tag IN (%s))`,
			placeholders,
		))
		for _, t := range filter.Tags {
			args = append(args, strings.TrimSpace(t))
		}
	}
	if len(clauses) == 0 {
		return "", args
	}
	return " WHERE " + strings.Join(clauses, " AND "), args
}

func (r *BulkProcessRepository) FindProcessingKeys(ctx context.Context) ([]valueobject.ProcessKey, error) {
	rows, err := r.DB.QueryContext(ctx,
		`SELECT `+"`key`"+` FROM bulk_processes WHERE status = ?`, valueobject.StatusProcessing,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var keys []valueobject.ProcessKey
	for rows.Next() {
		var k string
		if err := rows.Scan(&k); err != nil {
			return nil, err
		}
		pk, err := valueobject.NewProcessKey(k)
		if err != nil {
			return nil, err
		}
		keys = append(keys, pk)
	}
	return keys, rows.Err()
}

func (r *BulkProcessRepository) FindChildrenToStart(ctx context.Context, parentKey valueobject.ProcessKey) ([]*entity.BulkProcess, error) {
	rows, err := r.DB.QueryContext(ctx,
		bulkProcessSelect+` WHERE bulk_process_key = ? AND status IN (?, ?)`,
		parentKey.String(), valueobject.StatusCreated, valueobject.StatusPaused,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*entity.BulkProcess
	for rows.Next() {
		p, err := scanBulkProcess(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (r *BulkProcessRepository) Save(ctx context.Context, process *entity.BulkProcess) error {
	now := time.Now().UTC()
	createdAt := process.CreatedAt
	if createdAt.IsZero() {
		createdAt = now
	}
	updatedAt := process.UpdatedAt
	if updatedAt.IsZero() {
		updatedAt = now
	}
	_, err := r.DB.ExecContext(ctx, `
INSERT INTO bulk_processes (
    `+"`key`"+`, name, bulk_process_key, status, busy, chunk_size, svc,
    items, processed, failed, client_id, event_id, user_id, user_email, user_name,
    created_at, updated_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON DUPLICATE KEY UPDATE
    name = VALUES(name),
    bulk_process_key = VALUES(bulk_process_key),
    status = VALUES(status),
    busy = VALUES(busy),
    chunk_size = VALUES(chunk_size),
    svc = VALUES(svc),
    items = VALUES(items),
    processed = VALUES(processed),
    failed = VALUES(failed),
    client_id = VALUES(client_id),
    event_id = VALUES(event_id),
    user_id = VALUES(user_id),
    user_email = VALUES(user_email),
    user_name = VALUES(user_name),
    updated_at = VALUES(updated_at)
`,
		process.Key.String(),
		nullString(process.Name),
		nullParentKey(process.ParentKey),
		process.Status.String(),
		process.Busy,
		process.ChunkSize.Int(),
		nullString(process.SVC),
		process.Items,
		process.Processed,
		process.Failed,
		nullInt64(process.ClientID),
		nullInt64(process.EventID),
		nullInt64(process.UserID),
		nullString(process.UserEmail),
		nullString(process.UserName),
		createdAt,
		updatedAt,
	)
	return err
}

func (r *BulkProcessRepository) Delete(ctx context.Context, key valueobject.ProcessKey) error {
	res, err := r.DB.ExecContext(ctx, `DELETE FROM bulk_processes WHERE `+"`key`"+` = ?`, key.String())
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return domainerrors.ErrNotFound
	}
	return nil
}

func (r *BulkProcessRepository) DeleteChildren(ctx context.Context, parentKey valueobject.ProcessKey) error {
	rows, err := r.DB.QueryContext(ctx,
		`SELECT `+"`key`"+` FROM bulk_processes WHERE bulk_process_key = ?`, parentKey.String(),
	)
	if err != nil {
		return err
	}
	defer rows.Close()
	var childKeys []valueobject.ProcessKey
	for rows.Next() {
		var k string
		if err := rows.Scan(&k); err != nil {
			return err
		}
		pk, err := valueobject.NewProcessKey(k)
		if err != nil {
			return err
		}
		childKeys = append(childKeys, pk)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for _, ck := range childKeys {
		if err := r.DeleteChildren(ctx, ck); err != nil {
			return err
		}
		if _, err := r.DB.ExecContext(ctx, `DELETE FROM bulk_process_tags WHERE bulk_process_key = ?`, ck.String()); err != nil {
			return err
		}
		if _, err := r.DB.ExecContext(ctx, `DELETE FROM process_notifications WHERE bulk_process_key = ?`, ck.String()); err != nil {
			return err
		}
		if _, err := r.DB.ExecContext(ctx, `DELETE FROM process_notification_users WHERE bulk_process_key = ?`, ck.String()); err != nil {
			return err
		}
		if _, err := r.DB.ExecContext(ctx, `DELETE FROM bulk_process_errors WHERE bulk_process_key = ?`, ck.String()); err != nil {
			return err
		}
		if _, err := r.DB.ExecContext(ctx, `DELETE FROM bulk_processes WHERE `+"`key`"+` = ?`, ck.String()); err != nil {
			return err
		}
	}
	return nil
}
