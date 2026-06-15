package mysql_test

import (
	"database/sql"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

func newMockDB(t *testing.T) (*sql.DB, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db, mock
}

func bulkProcessColumns() []string {
	return []string{
		"key", "name", "bulk_process_key", "status", "busy", "chunk_size", "svc",
		"items", "processed", "failed", "client_id", "event_id", "user_id", "user_email", "user_name",
		"created_at", "updated_at",
	}
}

func sampleBulkProcessRow(now time.Time) *sqlmock.Rows {
	return sqlmock.NewRows(bulkProcessColumns()).
		AddRow(
			"job-1",
			"test",
			nil,
			"processing",
			false,
			int64(1),
			"wfa",
			uint64(10),
			uint64(5),
			uint64(0),
			int64(1),
			int64(2),
			int64(3),
			"user@test.com",
			"User",
			now,
			now,
		)
}
