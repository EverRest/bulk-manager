package mysql_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"m-bulk-manager-go/internal/domain/entity"
	"m-bulk-manager-go/internal/domain/repository"
	mysqlrepo "m-bulk-manager-go/internal/infrastructure/mysql"
)

func TestErrorRepository_Save(t *testing.T) {
	t.Parallel()
	db, mock := newMockDB(t)
	repo := mysqlrepo.NewErrorRepository(db)
	now := time.Now().UTC()

	record := &entity.BulkProcessError{
		BulkProcessKey: mustKey(t, "job-1"),
		Payload:        `{"x":1}`,
		Status:         entity.ErrorStatusFailed,
		Message:        "boom",
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	mock.ExpectExec("INSERT INTO bulk_process_errors").
		WithArgs("job-1", `{"x":1}`, "failed", "boom", now, now).
		WillReturnResult(sqlmock.NewResult(42, 1))

	if err := repo.Save(context.Background(), record); err != nil {
		t.Fatal(err)
	}
	if record.ID != 42 {
		t.Fatalf("id: %d", record.ID)
	}
}

func TestErrorRepository_Save_ExecError(t *testing.T) {
	t.Parallel()
	db, mock := newMockDB(t)
	repo := mysqlrepo.NewErrorRepository(db)

	mock.ExpectExec("INSERT INTO bulk_process_errors").
		WillReturnError(errors.New("db down"))

	record := &entity.BulkProcessError{BulkProcessKey: mustKey(t, "k")}
	if err := repo.Save(context.Background(), record); err == nil {
		t.Fatal("expected error")
	}
}

func TestErrorRepository_FindByProcessKey(t *testing.T) {
	t.Parallel()
	db, mock := newMockDB(t)
	repo := mysqlrepo.NewErrorRepository(db)
	now := time.Now().UTC()

	mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM bulk_process_errors WHERE bulk_process_key = \\?").
		WithArgs("job-1").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))

	mock.ExpectQuery("SELECT id, bulk_process_key, payload, status, message, created_at, updated_at").
		WithArgs("job-1", 10, 0).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "bulk_process_key", "payload", "status", "message", "created_at", "updated_at",
		}).AddRow(int64(1), "job-1", "p", "skipped", "msg", now, now))

	list, total, err := repo.FindByProcessKey(context.Background(), mustKey(t, "job-1"), repository.Page{Number: 1, PerPage: 10})
	if err != nil {
		t.Fatal(err)
	}
	if total != 1 || len(list) != 1 {
		t.Fatalf("total=%d len=%d", total, len(list))
	}
	if list[0].Status != entity.ErrorStatusSkipped || list[0].Message != "msg" {
		t.Fatalf("record: %+v", list[0])
	}
}

func TestErrorRepository_Save_LastInsertIDError(t *testing.T) {
	t.Parallel()
	db, mock := newMockDB(t)
	repo := mysqlrepo.NewErrorRepository(db)

	mock.ExpectExec("INSERT INTO bulk_process_errors").
		WillReturnResult(sqlmock.NewErrorResult(errors.New("last insert id failed")))

	record := &entity.BulkProcessError{BulkProcessKey: mustKey(t, "k")}
	if err := repo.Save(context.Background(), record); err == nil {
		t.Fatal("expected error")
	}
}

func TestErrorRepository_FindByProcessKey_ScanError(t *testing.T) {
	t.Parallel()
	db, mock := newMockDB(t)
	repo := mysqlrepo.NewErrorRepository(db)

	mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM bulk_process_errors WHERE bulk_process_key = \\?").
		WithArgs("job-1").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))

	mock.ExpectQuery("SELECT id, bulk_process_key, payload, status, message, created_at, updated_at").
		WithArgs("job-1", 10, 0).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("not-int"))

	_, _, err := repo.FindByProcessKey(context.Background(), mustKey(t, "job-1"), repository.Page{Number: 1, PerPage: 10})
	if err == nil {
		t.Fatal("expected scan error")
	}
}

func TestErrorRepository_FindByProcessKey_CountError(t *testing.T) {
	t.Parallel()
	db, mock := newMockDB(t)
	repo := mysqlrepo.NewErrorRepository(db)

	mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM bulk_process_errors WHERE bulk_process_key = \\?").
		WillReturnError(errors.New("count failed"))

	_, _, err := repo.FindByProcessKey(context.Background(), mustKey(t, "job-1"), repository.Page{Number: 1, PerPage: 10})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestErrorRepository_FindByProcessKey_QueryError(t *testing.T) {
	t.Parallel()
	db, mock := newMockDB(t)
	repo := mysqlrepo.NewErrorRepository(db)

	mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM bulk_process_errors WHERE bulk_process_key = \\?").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	mock.ExpectQuery("SELECT id, bulk_process_key, payload, status, message, created_at, updated_at").
		WillReturnError(errors.New("query failed"))

	_, _, err := repo.FindByProcessKey(context.Background(), mustKey(t, "job-1"), repository.Page{Number: 1, PerPage: 10})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestErrorRepository_FindByProcessKey_InvalidProcessKey(t *testing.T) {
	t.Parallel()
	db, mock := newMockDB(t)
	repo := mysqlrepo.NewErrorRepository(db)
	now := time.Now().UTC()

	mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM bulk_process_errors WHERE bulk_process_key = \\?").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	mock.ExpectQuery("SELECT id, bulk_process_key, payload, status, message, created_at, updated_at").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "bulk_process_key", "payload", "status", "message", "created_at", "updated_at",
		}).AddRow(int64(1), "", "p", "failed", "msg", now, now))

	_, _, err := repo.FindByProcessKey(context.Background(), mustKey(t, "job-1"), repository.Page{Number: 1, PerPage: 10})
	if err == nil {
		t.Fatal("expected invalid key error")
	}
}

func TestErrorRepository_FindByProcessKey_RowsErr(t *testing.T) {
	t.Parallel()
	db, mock := newMockDB(t)
	repo := mysqlrepo.NewErrorRepository(db)
	now := time.Now().UTC()

	mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM bulk_process_errors WHERE bulk_process_key = \\?").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	mock.ExpectQuery("SELECT id, bulk_process_key, payload, status, message, created_at, updated_at").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "bulk_process_key", "payload", "status", "message", "created_at", "updated_at",
		}).AddRow(int64(1), "job-1", "p", "failed", "msg", now, now).RowError(0, errors.New("rows err")))

	_, _, err := repo.FindByProcessKey(context.Background(), mustKey(t, "job-1"), repository.Page{Number: 1, PerPage: 10})
	if err == nil {
		t.Fatal("expected rows err")
	}
}
