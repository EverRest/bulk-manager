package mysql_test

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	domainerrors "m-bulk-manager-go/internal/domain/errors"
	"m-bulk-manager-go/internal/domain/valueobject"
	mysqlrepo "m-bulk-manager-go/internal/infrastructure/mysql"
)

func TestTagRepository_Append_Empty(t *testing.T) {
	t.Parallel()
	db, mock := newMockDB(t)
	repo := mysqlrepo.NewTagRepository(db)

	if err := repo.Append(context.Background(), mustKey(t, "k"), nil); err != nil {
		t.Fatal(err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestTagRepository_Append_Success(t *testing.T) {
	t.Parallel()
	db, mock := newMockDB(t)
	repo := mysqlrepo.NewTagRepository(db)
	key := mustKey(t, "job-1")
	tag, _ := valueobject.NewTag("alpha")

	mock.ExpectQuery("SELECT 1 FROM bulk_processes WHERE").
		WithArgs("job-1").
		WillReturnRows(sqlmock.NewRows([]string{"1"}).AddRow(1))

	mock.ExpectExec("INSERT INTO bulk_process_tags").
		WithArgs("alpha", "job-1").
		WillReturnResult(sqlmock.NewResult(1, 1))

	if err := repo.Append(context.Background(), key, []valueobject.Tag{tag}); err != nil {
		t.Fatal(err)
	}
}

func TestTagRepository_Append_ProcessNotFound(t *testing.T) {
	t.Parallel()
	db, mock := newMockDB(t)
	repo := mysqlrepo.NewTagRepository(db)
	tag, _ := valueobject.NewTag("x")

	mock.ExpectQuery("SELECT 1 FROM bulk_processes WHERE").
		WithArgs("missing").
		WillReturnError(sql.ErrNoRows)

	err := repo.Append(context.Background(), mustKey(t, "missing"), []valueobject.Tag{tag})
	if !errors.Is(err, domainerrors.ErrNotFound) {
		t.Fatalf("err: %v", err)
	}
}

func TestTagRepository_DeleteByProcessKey_NoTagsButProcessExists(t *testing.T) {
	t.Parallel()
	db, mock := newMockDB(t)
	repo := mysqlrepo.NewTagRepository(db)

	mock.ExpectExec("DELETE FROM bulk_process_tags WHERE bulk_process_key = \\?").
		WithArgs("job-1").
		WillReturnResult(sqlmock.NewResult(0, 0))

	mock.ExpectQuery("SELECT 1 FROM bulk_processes WHERE").
		WithArgs("job-1").
		WillReturnRows(sqlmock.NewRows([]string{"1"}).AddRow(1))

	if err := repo.DeleteByProcessKey(context.Background(), mustKey(t, "job-1")); err != nil {
		t.Fatal(err)
	}
}

func TestTagRepository_DeleteByProcessKey_NotFound(t *testing.T) {
	t.Parallel()
	db, mock := newMockDB(t)
	repo := mysqlrepo.NewTagRepository(db)

	mock.ExpectExec("DELETE FROM bulk_process_tags WHERE bulk_process_key = \\?").
		WithArgs("nope").
		WillReturnResult(sqlmock.NewResult(0, 0))

	mock.ExpectQuery("SELECT 1 FROM bulk_processes WHERE").
		WithArgs("nope").
		WillReturnError(sql.ErrNoRows)

	err := repo.DeleteByProcessKey(context.Background(), mustKey(t, "nope"))
	if !errors.Is(err, domainerrors.ErrNotFound) {
		t.Fatalf("err: %v", err)
	}
}

func TestTagRepository_ListByProcessKey(t *testing.T) {
	t.Parallel()
	db, mock := newMockDB(t)
	repo := mysqlrepo.NewTagRepository(db)

	mock.ExpectQuery("SELECT tag FROM bulk_process_tags WHERE bulk_process_key = \\? ORDER BY id").
		WithArgs("job-1").
		WillReturnRows(sqlmock.NewRows([]string{"tag"}).AddRow("a").AddRow("b"))

	tags, err := repo.ListByProcessKey(context.Background(), mustKey(t, "job-1"))
	if err != nil {
		t.Fatal(err)
	}
	if len(tags) != 2 || tags[0] != "a" {
		t.Fatalf("tags: %v", tags)
	}
}

func TestTagRepository_ListByProcessKey_QueryError(t *testing.T) {
	t.Parallel()
	db, mock := newMockDB(t)
	repo := mysqlrepo.NewTagRepository(db)

	mock.ExpectQuery("SELECT tag FROM bulk_process_tags").
		WillReturnError(errors.New("query failed"))

	_, err := repo.ListByProcessKey(context.Background(), mustKey(t, "k"))
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestTagRepository_Append_InsertError(t *testing.T) {
	t.Parallel()
	db, mock := newMockDB(t)
	repo := mysqlrepo.NewTagRepository(db)
	tag, _ := valueobject.NewTag("x")

	mock.ExpectQuery("SELECT 1 FROM bulk_processes WHERE").
		WithArgs("job-1").
		WillReturnRows(sqlmock.NewRows([]string{"1"}).AddRow(1))

	mock.ExpectExec("INSERT INTO bulk_process_tags").
		WillReturnError(errors.New("insert failed"))

	err := repo.Append(context.Background(), mustKey(t, "job-1"), []valueobject.Tag{tag})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestTagRepository_DeleteByProcessKey_ExecError(t *testing.T) {
	t.Parallel()
	db, mock := newMockDB(t)
	repo := mysqlrepo.NewTagRepository(db)

	mock.ExpectExec("DELETE FROM bulk_process_tags WHERE bulk_process_key = \\?").
		WillReturnError(errors.New("delete failed"))

	if err := repo.DeleteByProcessKey(context.Background(), mustKey(t, "k")); err == nil {
		t.Fatal("expected error")
	}
}

func TestTagRepository_ListByProcessKey_ScanError(t *testing.T) {
	t.Parallel()
	db, mock := newMockDB(t)
	repo := mysqlrepo.NewTagRepository(db)

	mock.ExpectQuery("SELECT tag FROM bulk_process_tags").
		WillReturnRows(sqlmock.NewRows([]string{"tag"}).AddRow(nil))

	_, err := repo.ListByProcessKey(context.Background(), mustKey(t, "k"))
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestTagRepository_Append_EnsureProcessQueryError(t *testing.T) {
	t.Parallel()
	db, mock := newMockDB(t)
	repo := mysqlrepo.NewTagRepository(db)
	tag, _ := valueobject.NewTag("x")

	mock.ExpectQuery("SELECT 1 FROM bulk_processes WHERE").
		WillReturnError(errors.New("lookup failed"))

	err := repo.Append(context.Background(), mustKey(t, "job-1"), []valueobject.Tag{tag})
	if err == nil {
		t.Fatal("expected error")
	}
}
