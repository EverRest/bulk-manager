package mysql

import (
	"context"
	"database/sql"

	domainerrors "m-bulk-manager-go/internal/domain/errors"
	"m-bulk-manager-go/internal/domain/repository"
	"m-bulk-manager-go/internal/domain/valueobject"
)

// NotificationRepository manages process_notifications and process_notification_users rows.
type NotificationRepository struct {
	DB *sql.DB
}

func NewNotificationRepository(db *sql.DB) *NotificationRepository {
	return &NotificationRepository{DB: db}
}

func (r *NotificationRepository) Append(ctx context.Context, key valueobject.ProcessKey, targets []repository.NotificationTarget, userIDs []int64) error {
	if len(targets) == 0 && len(userIDs) == 0 {
		return nil
	}
	if err := r.ensureProcess(ctx, key); err != nil {
		return err
	}
	for _, t := range targets {
		if _, err := r.DB.ExecContext(ctx,
			`INSERT INTO process_notifications (bulk_process_key, type, value) VALUES (?, ?, ?)`,
			key.String(), t.Type, t.Value,
		); err != nil {
			return err
		}
	}
	for _, uid := range userIDs {
		if _, err := r.DB.ExecContext(ctx,
			`INSERT INTO process_notification_users (bulk_process_key, user_id) VALUES (?, ?)`,
			key.String(), uid,
		); err != nil {
			return err
		}
	}
	return nil
}

func (r *NotificationRepository) DeleteByProcessKey(ctx context.Context, key valueobject.ProcessKey) error {
	if _, err := r.DB.ExecContext(ctx, `DELETE FROM process_notifications WHERE bulk_process_key = ?`, key.String()); err != nil {
		return err
	}
	if _, err := r.DB.ExecContext(ctx, `DELETE FROM process_notification_users WHERE bulk_process_key = ?`, key.String()); err != nil {
		return err
	}
	return nil
}

func (r *NotificationRepository) ensureProcess(ctx context.Context, key valueobject.ProcessKey) error {
	var n int
	err := r.DB.QueryRowContext(ctx, `SELECT 1 FROM bulk_processes WHERE `+"`key`"+` = ?`, key.String()).Scan(&n)
	if err == sql.ErrNoRows {
		return domainerrors.ErrNotFound
	}
	return err
}

// NotificationData holds rows for building live notification payloads.
type NotificationData struct {
	URIs      []string
	Resources []string
	Roles     []string
	UserIDs   []int64
}

func (r *NotificationRepository) LoadByProcessKey(ctx context.Context, key valueobject.ProcessKey) (NotificationData, error) {
	var data NotificationData

	rows, err := r.DB.QueryContext(ctx,
		`SELECT type, value FROM process_notifications WHERE bulk_process_key = ?`, key.String(),
	)
	if err != nil {
		return data, err
	}
	defer rows.Close()
	for rows.Next() {
		var typ, val string
		if err := rows.Scan(&typ, &val); err != nil {
			return data, err
		}
		switch typ {
		case "uri":
			data.URIs = append(data.URIs, val)
		case "resource":
			data.Resources = append(data.Resources, val)
		case "role":
			data.Roles = append(data.Roles, val)
		}
	}
	if err := rows.Err(); err != nil {
		return data, err
	}

	userRows, err := r.DB.QueryContext(ctx,
		`SELECT user_id FROM process_notification_users WHERE bulk_process_key = ?`, key.String(),
	)
	if err != nil {
		return data, err
	}
	defer userRows.Close()
	for userRows.Next() {
		var uid int64
		if err := userRows.Scan(&uid); err != nil {
			return data, err
		}
		data.UserIDs = append(data.UserIDs, uid)
	}
	return data, userRows.Err()
}

func (r *NotificationRepository) ListByProcessKey(ctx context.Context, key valueobject.ProcessKey) ([]repository.NotificationTarget, []int64, error) {
	rows, err := r.DB.QueryContext(ctx,
		`SELECT type, value FROM process_notifications WHERE bulk_process_key = ?`, key.String(),
	)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	var targets []repository.NotificationTarget
	for rows.Next() {
		var t repository.NotificationTarget
		if err := rows.Scan(&t.Type, &t.Value); err != nil {
			return nil, nil, err
		}
		targets = append(targets, t)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}

	userRows, err := r.DB.QueryContext(ctx,
		`SELECT user_id FROM process_notification_users WHERE bulk_process_key = ?`, key.String(),
	)
	if err != nil {
		return nil, nil, err
	}
	defer userRows.Close()

	var userIDs []int64
	for userRows.Next() {
		var uid int64
		if err := userRows.Scan(&uid); err != nil {
			return nil, nil, err
		}
		userIDs = append(userIDs, uid)
	}
	return targets, userIDs, userRows.Err()
}
