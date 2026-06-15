package mysql

import (
	"database/sql"
	"time"

	"m-bulk-manager-go/internal/domain/entity"
	"m-bulk-manager-go/internal/domain/valueobject"
)

const bulkProcessSelect = `
SELECT ` + "`key`" + `, name, bulk_process_key, status, busy, chunk_size, svc,
       items, processed, failed, client_id, event_id, user_id, user_email, user_name,
       created_at, updated_at
FROM bulk_processes`

type scanner interface {
	Scan(dest ...any) error
}

func scanBulkProcess(row scanner) (*entity.BulkProcess, error) {
	var (
		key, status string
		name        sql.NullString
		parentKey   sql.NullString
		svc         sql.NullString
		userEmail   sql.NullString
		userName    sql.NullString
		clientID    sql.NullInt64
		eventID     sql.NullInt64
		userID      sql.NullInt64
		chunkSize   int64
		items       uint64
		processed   uint64
		failed      uint64
		busy        bool
		createdAt   time.Time
		updatedAt   time.Time
	)
	if err := row.Scan(
		&key, &name, &parentKey, &status, &busy, &chunkSize, &svc,
		&items, &processed, &failed, &clientID, &eventID, &userID, &userEmail, &userName,
		&createdAt, &updatedAt,
	); err != nil {
		return nil, err
	}

	pk, err := valueobject.NewProcessKey(key)
	if err != nil {
		return nil, err
	}

	p := &entity.BulkProcess{
		Key:       pk,
		Status:    valueobject.ProcessStatus(status),
		Busy:      busy,
		ChunkSize: valueobject.ChunkSize(chunkSize),
		Items:     items,
		Processed: processed,
		Failed:    failed,
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
	}
	if name.Valid {
		p.Name = name.String
	}
	if parentKey.Valid && parentKey.String != "" {
		k, err := valueobject.NewProcessKey(parentKey.String)
		if err != nil {
			return nil, err
		}
		p.ParentKey = &k
	}
	if svc.Valid {
		p.SVC = svc.String
	}
	if clientID.Valid {
		v := clientID.Int64
		p.ClientID = &v
	}
	if eventID.Valid {
		v := eventID.Int64
		p.EventID = &v
	}
	if userID.Valid {
		v := userID.Int64
		p.UserID = &v
	}
	if userEmail.Valid {
		p.UserEmail = userEmail.String
	}
	if userName.Valid {
		p.UserName = userName.String
	}
	return p, nil
}

func nullString(s string) sql.NullString {
	if s == "" {
		return sql.NullString{}
	}
	return sql.NullString{String: s, Valid: true}
}

func nullParentKey(pk *valueobject.ProcessKey) sql.NullString {
	if pk == nil {
		return sql.NullString{}
	}
	return sql.NullString{String: pk.String(), Valid: true}
}

func nullInt64(v *int64) sql.NullInt64 {
	if v == nil {
		return sql.NullInt64{}
	}
	return sql.NullInt64{Int64: *v, Valid: true}
}
