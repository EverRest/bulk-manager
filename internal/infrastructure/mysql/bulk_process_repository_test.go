package mysql_test

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"m-bulk-manager-go/internal/domain/entity"
	domainerrors "m-bulk-manager-go/internal/domain/errors"
	"m-bulk-manager-go/internal/domain/repository"
	"m-bulk-manager-go/internal/domain/valueobject"
	mysqlrepo "m-bulk-manager-go/internal/infrastructure/mysql"
)

func TestBulkProcessRepository_FindByKey(t *testing.T) {
	t.Parallel()
	db, mock := newMockDB(t)
	repo := mysqlrepo.NewBulkProcessRepository(db)
	ctx := context.Background()
	now := time.Now().UTC()

	mock.ExpectQuery("SELECT .+ FROM bulk_processes WHERE").
		WithArgs("job-1").
		WillReturnRows(sampleBulkProcessRow(now))

	p, err := repo.FindByKey(ctx, mustKey(t, "job-1"))
	if err != nil {
		t.Fatal(err)
	}
	if p.Key.String() != "job-1" {
		t.Fatalf("key: %s", p.Key)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestBulkProcessRepository_FindByKey_NotFound(t *testing.T) {
	t.Parallel()
	db, mock := newMockDB(t)
	repo := mysqlrepo.NewBulkProcessRepository(db)

	mock.ExpectQuery("SELECT .+ FROM bulk_processes WHERE").
		WithArgs("missing").
		WillReturnError(sql.ErrNoRows)

	_, err := repo.FindByKey(context.Background(), mustKey(t, "missing"))
	if !errors.Is(err, domainerrors.ErrNotFound) {
		t.Fatalf("err: %v", err)
	}
}

func TestBulkProcessRepository_FindFiltered(t *testing.T) {
	t.Parallel()
	db, mock := newMockDB(t)
	repo := mysqlrepo.NewBulkProcessRepository(db)
	ctx := context.Background()
	now := time.Now().UTC()

	mock.ExpectQuery("SELECT COUNT\\(DISTINCT bp\\.`key`\\) FROM bulk_processes bp WHERE bp\\.name = \\? AND bp\\.svc = \\?").
		WithArgs("n", "wfa").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))

	mock.ExpectQuery("SELECT bp\\.`key`").
		WithArgs("n", "wfa", 10, 0).
		WillReturnRows(sampleBulkProcessRow(now))

	list, total, err := repo.FindFiltered(ctx, repository.BulkProcessFilter{Name: "n", SVC: "wfa"}, repository.Page{Number: 1, PerPage: 10})
	if err != nil {
		t.Fatal(err)
	}
	if total != 1 || len(list) != 1 {
		t.Fatalf("total=%d len=%d", total, len(list))
	}
}

func TestBulkProcessRepository_FindFiltered_WithTags(t *testing.T) {
	t.Parallel()
	db, mock := newMockDB(t)
	repo := mysqlrepo.NewBulkProcessRepository(db)

	mock.ExpectQuery("SELECT COUNT\\(DISTINCT bp\\.`key`\\) FROM bulk_processes bp WHERE EXISTS").
		WithArgs("a", "b").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))

	mock.ExpectQuery("SELECT bp\\.`key`").
		WithArgs("a", "b", 5, 5).
		WillReturnRows(sqlmock.NewRows(bulkProcessColumns()))

	list, total, err := repo.FindFiltered(
		context.Background(),
		repository.BulkProcessFilter{Tags: []string{"a", "b"}},
		repository.Page{Number: 2, PerPage: 5},
	)
	if err != nil {
		t.Fatal(err)
	}
	if total != 0 || len(list) != 0 {
		t.Fatalf("total=%d len=%d", total, len(list))
	}
}

func TestBulkProcessRepository_FindProcessingKeys(t *testing.T) {
	t.Parallel()
	db, mock := newMockDB(t)
	repo := mysqlrepo.NewBulkProcessRepository(db)

	mock.ExpectQuery("SELECT `key` FROM bulk_processes WHERE status = \\?").
		WithArgs(valueobject.StatusProcessing).
		WillReturnRows(sqlmock.NewRows([]string{"key"}).AddRow("k1").AddRow("k2"))

	keys, err := repo.FindProcessingKeys(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(keys) != 2 || keys[0].String() != "k1" {
		t.Fatalf("keys: %v", keys)
	}
}

func TestBulkProcessRepository_FindChildrenToStart(t *testing.T) {
	t.Parallel()
	db, mock := newMockDB(t)
	repo := mysqlrepo.NewBulkProcessRepository(db)
	now := time.Now().UTC()

	mock.ExpectQuery("SELECT .+ FROM bulk_processes WHERE bulk_process_key = \\? AND status IN").
		WithArgs("parent", valueobject.StatusCreated, valueobject.StatusPaused).
		WillReturnRows(sampleBulkProcessRow(now))

	children, err := repo.FindChildrenToStart(context.Background(), mustKey(t, "parent"))
	if err != nil {
		t.Fatal(err)
	}
	if len(children) != 1 {
		t.Fatalf("len: %d", len(children))
	}
}

func TestBulkProcessRepository_Save(t *testing.T) {
	t.Parallel()
	db, mock := newMockDB(t)
	repo := mysqlrepo.NewBulkProcessRepository(db)

	key := mustKey(t, "save-1")
	clientID := int64(9)
	process := &entity.BulkProcess{
		Key:       key,
		Name:      "save",
		Status:    valueobject.StatusCreated,
		ChunkSize: valueobject.ChunkSize(1),
		SVC:       "wfa",
		ClientID:  &clientID,
	}

	mock.ExpectExec("INSERT INTO bulk_processes").
		WithArgs(
			"save-1", "save", nil, string(valueobject.StatusCreated), false, 1, "wfa",
			uint64(0), uint64(0), uint64(0), int64(9), nil, nil, nil, nil,
			sqlmock.AnyArg(), sqlmock.AnyArg(),
		).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := repo.Save(context.Background(), process); err != nil {
		t.Fatal(err)
	}
}

func TestBulkProcessRepository_Delete(t *testing.T) {
	t.Parallel()
	db, mock := newMockDB(t)
	repo := mysqlrepo.NewBulkProcessRepository(db)

	mock.ExpectExec("DELETE FROM bulk_processes WHERE").
		WithArgs("del-1").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := repo.Delete(context.Background(), mustKey(t, "del-1")); err != nil {
		t.Fatal(err)
	}
}

func TestBulkProcessRepository_Delete_NotFound(t *testing.T) {
	t.Parallel()
	db, mock := newMockDB(t)
	repo := mysqlrepo.NewBulkProcessRepository(db)

	mock.ExpectExec("DELETE FROM bulk_processes WHERE").
		WithArgs("nope").
		WillReturnResult(sqlmock.NewResult(0, 0))

	err := repo.Delete(context.Background(), mustKey(t, "nope"))
	if !errors.Is(err, domainerrors.ErrNotFound) {
		t.Fatalf("err: %v", err)
	}
}

func TestBulkProcessRepository_DeleteChildren(t *testing.T) {
	t.Parallel()
	db, mock := newMockDB(t)
	repo := mysqlrepo.NewBulkProcessRepository(db)
	parent := mustKey(t, "parent")

	mock.ExpectQuery("SELECT `key` FROM bulk_processes WHERE bulk_process_key = \\?").
		WithArgs("parent").
		WillReturnRows(sqlmock.NewRows([]string{"key"}).AddRow("child-1"))

	mock.ExpectQuery("SELECT `key` FROM bulk_processes WHERE bulk_process_key = \\?").
		WithArgs("child-1").
		WillReturnRows(sqlmock.NewRows([]string{"key"}))

	for _, table := range []string{
		"bulk_process_tags",
		"process_notifications",
		"process_notification_users",
		"bulk_process_errors",
	} {
		mock.ExpectExec("DELETE FROM "+table+" WHERE bulk_process_key = \\?").
			WithArgs("child-1").
			WillReturnResult(sqlmock.NewResult(0, 1))
	}
	mock.ExpectExec("DELETE FROM bulk_processes WHERE").
		WithArgs("child-1").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := repo.DeleteChildren(context.Background(), parent); err != nil {
		t.Fatal(err)
	}
}

func TestBulkProcessRepository_FindFiltered_WithClientAndEvent(t *testing.T) {
	t.Parallel()
	db, mock := newMockDB(t)
	repo := mysqlrepo.NewBulkProcessRepository(db)

	mock.ExpectQuery("SELECT COUNT\\(DISTINCT bp\\.`key`\\) FROM bulk_processes bp WHERE bp\\.client_id = \\? AND bp\\.event_id = \\?").
		WithArgs(int64(5), int64(9)).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))

	mock.ExpectQuery("SELECT bp\\.`key`").
		WithArgs(int64(5), int64(9), 20, 0).
		WillReturnRows(sqlmock.NewRows(bulkProcessColumns()))

	_, total, err := repo.FindFiltered(
		context.Background(),
		repository.BulkProcessFilter{ClientID: 5, EventID: 9},
		repository.Page{Number: 1, PerPage: 20},
	)
	if err != nil || total != 0 {
		t.Fatalf("err=%v total=%d", err, total)
	}
}

func TestBulkProcessRepository_FindFiltered_CountError(t *testing.T) {
	t.Parallel()
	db, mock := newMockDB(t)
	repo := mysqlrepo.NewBulkProcessRepository(db)

	mock.ExpectQuery("SELECT COUNT\\(DISTINCT bp\\.`key`\\) FROM bulk_processes bp").
		WillReturnError(errors.New("count failed"))

	_, _, err := repo.FindFiltered(context.Background(), repository.BulkProcessFilter{}, repository.Page{Number: 1, PerPage: 10})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestBulkProcessRepository_Delete_ExecError(t *testing.T) {
	t.Parallel()
	db, mock := newMockDB(t)
	repo := mysqlrepo.NewBulkProcessRepository(db)

	mock.ExpectExec("DELETE FROM bulk_processes WHERE").
		WillReturnError(errors.New("delete failed"))

	if err := repo.Delete(context.Background(), mustKey(t, "k")); err == nil {
		t.Fatal("expected error")
	}
}

func TestBulkProcessRepository_DeleteChildren_QueryError(t *testing.T) {
	t.Parallel()
	db, mock := newMockDB(t)
	repo := mysqlrepo.NewBulkProcessRepository(db)

	mock.ExpectQuery("SELECT `key` FROM bulk_processes WHERE bulk_process_key = \\?").
		WillReturnError(errors.New("query failed"))

	if err := repo.DeleteChildren(context.Background(), mustKey(t, "parent")); err == nil {
		t.Fatal("expected error")
	}
}

func TestBulkProcessRepository_DeleteChildren_ScanError(t *testing.T) {
	t.Parallel()
	db, mock := newMockDB(t)
	repo := mysqlrepo.NewBulkProcessRepository(db)

	mock.ExpectQuery("SELECT `key` FROM bulk_processes WHERE bulk_process_key = \\?").
		WithArgs("parent").
		WillReturnRows(sqlmock.NewRows([]string{"key"}).AddRow("child-1"))

	mock.ExpectQuery("SELECT `key` FROM bulk_processes WHERE bulk_process_key = \\?").
		WithArgs("child-1").
		WillReturnError(errors.New("nested query failed"))

	if err := repo.DeleteChildren(context.Background(), mustKey(t, "parent")); err == nil {
		t.Fatal("expected error")
	}
}

func TestBulkProcessRepository_DeleteChildren_InvalidChildKey(t *testing.T) {
	t.Parallel()
	db, mock := newMockDB(t)
	repo := mysqlrepo.NewBulkProcessRepository(db)

	mock.ExpectQuery("SELECT `key` FROM bulk_processes WHERE bulk_process_key = \\?").
		WithArgs("parent").
		WillReturnRows(sqlmock.NewRows([]string{"key"}).AddRow(""))

	if err := repo.DeleteChildren(context.Background(), mustKey(t, "parent")); err == nil {
		t.Fatal("expected error")
	}
}

func TestBulkProcessRepository_DeleteChildren_DeleteExecError(t *testing.T) {
	t.Parallel()
	db, mock := newMockDB(t)
	repo := mysqlrepo.NewBulkProcessRepository(db)

	mock.ExpectQuery("SELECT `key` FROM bulk_processes WHERE bulk_process_key = \\?").
		WithArgs("parent").
		WillReturnRows(sqlmock.NewRows([]string{"key"}).AddRow("child-1"))

	mock.ExpectQuery("SELECT `key` FROM bulk_processes WHERE bulk_process_key = \\?").
		WithArgs("child-1").
		WillReturnRows(sqlmock.NewRows([]string{"key"}))

	for _, table := range []string{
		"bulk_process_tags",
		"process_notifications",
		"process_notification_users",
		"bulk_process_errors",
	} {
		mock.ExpectExec("DELETE FROM "+table+" WHERE bulk_process_key = \\?").
			WithArgs("child-1").
			WillReturnResult(sqlmock.NewResult(0, 1))
	}
	mock.ExpectExec("DELETE FROM bulk_processes WHERE").
		WithArgs("child-1").
		WillReturnError(errors.New("delete failed"))

	if err := repo.DeleteChildren(context.Background(), mustKey(t, "parent")); err == nil {
		t.Fatal("expected error")
	}
}

func TestBulkProcessRepository_Delete_RowsAffectedError(t *testing.T) {
	t.Parallel()
	db, mock := newMockDB(t)
	repo := mysqlrepo.NewBulkProcessRepository(db)

	mock.ExpectExec("DELETE FROM bulk_processes WHERE").
		WithArgs("del-1").
		WillReturnResult(sqlmock.NewErrorResult(errors.New("rows affected failed")))

	if err := repo.Delete(context.Background(), mustKey(t, "del-1")); err == nil {
		t.Fatal("expected error")
	}
}

func TestBulkProcessRepository_FindProcessingKeys_ScanError(t *testing.T) {
	t.Parallel()
	db, mock := newMockDB(t)
	repo := mysqlrepo.NewBulkProcessRepository(db)

	mock.ExpectQuery("SELECT `key` FROM bulk_processes WHERE status = \\?").
		WithArgs(valueobject.StatusProcessing).
		WillReturnRows(sqlmock.NewRows([]string{"key"}).AddRow(nil))

	if _, err := repo.FindProcessingKeys(context.Background()); err == nil {
		t.Fatal("expected error")
	}
}

func TestBulkProcessRepository_FindProcessingKeys_QueryError(t *testing.T) {
	t.Parallel()
	db, mock := newMockDB(t)
	repo := mysqlrepo.NewBulkProcessRepository(db)

	mock.ExpectQuery("SELECT `key` FROM bulk_processes WHERE status = \\?").
		WillReturnError(errors.New("query failed"))

	if _, err := repo.FindProcessingKeys(context.Background()); err == nil {
		t.Fatal("expected error")
	}
}

func TestBulkProcessRepository_FindProcessingKeys_RowsErr(t *testing.T) {
	t.Parallel()
	db, mock := newMockDB(t)
	repo := mysqlrepo.NewBulkProcessRepository(db)

	mock.ExpectQuery("SELECT `key` FROM bulk_processes WHERE status = \\?").
		WithArgs(valueobject.StatusProcessing).
		WillReturnRows(sqlmock.NewRows([]string{"key"}).AddRow("job-1").RowError(0, errors.New("rows err")))

	if _, err := repo.FindProcessingKeys(context.Background()); err == nil {
		t.Fatal("expected error")
	}
}

func TestBulkProcessRepository_DeleteChildren_RowsErr(t *testing.T) {
	t.Parallel()
	db, mock := newMockDB(t)
	repo := mysqlrepo.NewBulkProcessRepository(db)

	mock.ExpectQuery("SELECT `key` FROM bulk_processes WHERE bulk_process_key = \\?").
		WithArgs("parent").
		WillReturnRows(sqlmock.NewRows([]string{"key"}).AddRow("child-1").RowError(0, errors.New("rows err")))

	if err := repo.DeleteChildren(context.Background(), mustKey(t, "parent")); err == nil {
		t.Fatal("expected error")
	}
}

func TestBulkProcessRepository_DeleteChildren_ChildKeyScanError(t *testing.T) {
	t.Parallel()
	db, mock := newMockDB(t)
	repo := mysqlrepo.NewBulkProcessRepository(db)

	mock.ExpectQuery("SELECT `key` FROM bulk_processes WHERE bulk_process_key = \\?").
		WithArgs("parent").
		WillReturnRows(sqlmock.NewRows([]string{"key"}).AddRow(nil))

	if err := repo.DeleteChildren(context.Background(), mustKey(t, "parent")); err == nil {
		t.Fatal("expected error")
	}
}

func TestBulkProcessRepository_DeleteChildren_ErrorsTableDeleteError(t *testing.T) {
	t.Parallel()
	db, mock := newMockDB(t)
	repo := mysqlrepo.NewBulkProcessRepository(db)

	mock.ExpectQuery("SELECT `key` FROM bulk_processes WHERE bulk_process_key = \\?").
		WithArgs("parent").
		WillReturnRows(sqlmock.NewRows([]string{"key"}).AddRow("child-1"))
	mock.ExpectQuery("SELECT `key` FROM bulk_processes WHERE bulk_process_key = \\?").
		WithArgs("child-1").
		WillReturnRows(sqlmock.NewRows([]string{"key"}))
	mock.ExpectExec("DELETE FROM bulk_process_tags WHERE bulk_process_key = \\?").
		WithArgs("child-1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec("DELETE FROM process_notifications WHERE bulk_process_key = \\?").
		WithArgs("child-1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec("DELETE FROM process_notification_users WHERE bulk_process_key = \\?").
		WithArgs("child-1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec("DELETE FROM bulk_process_errors WHERE bulk_process_key = \\?").
		WithArgs("child-1").
		WillReturnError(errors.New("errors delete failed"))

	if err := repo.DeleteChildren(context.Background(), mustKey(t, "parent")); err == nil {
		t.Fatal("expected error")
	}
}

func TestBulkProcessRepository_DeleteChildren_TagsDeleteError(t *testing.T) {
	t.Parallel()
	db, mock := newMockDB(t)
	repo := mysqlrepo.NewBulkProcessRepository(db)

	mock.ExpectQuery("SELECT `key` FROM bulk_processes WHERE bulk_process_key = \\?").
		WithArgs("parent").
		WillReturnRows(sqlmock.NewRows([]string{"key"}).AddRow("child-1"))
	mock.ExpectQuery("SELECT `key` FROM bulk_processes WHERE bulk_process_key = \\?").
		WithArgs("child-1").
		WillReturnRows(sqlmock.NewRows([]string{"key"}))
	mock.ExpectExec("DELETE FROM bulk_process_tags WHERE bulk_process_key = \\?").
		WithArgs("child-1").
		WillReturnError(errors.New("tags delete failed"))

	if err := repo.DeleteChildren(context.Background(), mustKey(t, "parent")); err == nil {
		t.Fatal("expected error")
	}
}

func TestBulkProcessRepository_DeleteChildren_NestedGrandchild(t *testing.T) {
	t.Parallel()
	db, mock := newMockDB(t)
	repo := mysqlrepo.NewBulkProcessRepository(db)
	parent := mustKey(t, "parent")

	mock.ExpectQuery("SELECT `key` FROM bulk_processes WHERE bulk_process_key = \\?").
		WithArgs("parent").
		WillReturnRows(sqlmock.NewRows([]string{"key"}).AddRow("child-1"))
	mock.ExpectQuery("SELECT `key` FROM bulk_processes WHERE bulk_process_key = \\?").
		WithArgs("child-1").
		WillReturnRows(sqlmock.NewRows([]string{"key"}).AddRow("grand-1"))
	mock.ExpectQuery("SELECT `key` FROM bulk_processes WHERE bulk_process_key = \\?").
		WithArgs("grand-1").
		WillReturnRows(sqlmock.NewRows([]string{"key"}))

	for _, key := range []string{"grand-1", "child-1"} {
		for _, table := range []string{
			"bulk_process_tags",
			"process_notifications",
			"process_notification_users",
			"bulk_process_errors",
		} {
			mock.ExpectExec("DELETE FROM "+table+" WHERE bulk_process_key = \\?").
				WithArgs(key).
				WillReturnResult(sqlmock.NewResult(0, 1))
		}
		mock.ExpectExec("DELETE FROM bulk_processes WHERE").
			WithArgs(key).
			WillReturnResult(sqlmock.NewResult(0, 1))
	}

	if err := repo.DeleteChildren(context.Background(), parent); err != nil {
		t.Fatal(err)
	}
}

func TestBulkProcessRepository_FindChildrenToStart_QueryError(t *testing.T) {
	t.Parallel()
	db, mock := newMockDB(t)
	repo := mysqlrepo.NewBulkProcessRepository(db)

	mock.ExpectQuery("SELECT bp\\.`key`").
		WithArgs("parent", valueobject.StatusCreated, valueobject.StatusPaused).
		WillReturnError(errors.New("query failed"))

	if _, err := repo.FindChildrenToStart(context.Background(), mustKey(t, "parent")); err == nil {
		t.Fatal("expected error")
	}
}

func TestBulkProcessRepository_FindChildrenToStart_ScanError(t *testing.T) {
	db, mock := newMockDB(t)
	repo := mysqlrepo.NewBulkProcessRepository(db)

	mock.ExpectQuery("SELECT `key`, name, bulk_process_key").
		WithArgs("parent", valueobject.StatusCreated, valueobject.StatusPaused).
		WillReturnRows(sqlmock.NewRows([]string{"key", "name"}).AddRow("child-1", "n"))

	if _, err := repo.FindChildrenToStart(context.Background(), mustKey(t, "parent")); err == nil {
		t.Fatal("expected error")
	}
}

func TestBulkProcessRepository_FindFiltered_ListQueryError(t *testing.T) {
	t.Parallel()
	db, mock := newMockDB(t)
	repo := mysqlrepo.NewBulkProcessRepository(db)

	mock.ExpectQuery("SELECT COUNT\\(DISTINCT bp\\.`key`\\) FROM bulk_processes bp").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	mock.ExpectQuery("SELECT bp\\.`key`").
		WillReturnError(errors.New("list failed"))

	_, _, err := repo.FindFiltered(context.Background(), repository.BulkProcessFilter{}, repository.Page{Number: 1, PerPage: 10})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestBulkProcessRepository_FindFiltered_ListScanError(t *testing.T) {
	t.Parallel()
	db, mock := newMockDB(t)
	repo := mysqlrepo.NewBulkProcessRepository(db)

	mock.ExpectQuery("SELECT COUNT\\(DISTINCT bp\\.`key`\\) FROM bulk_processes bp").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	mock.ExpectQuery("SELECT bp\\.`key`").
		WillReturnRows(sqlmock.NewRows(bulkProcessColumns()).AddRow(
			nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil,
		))

	_, _, err := repo.FindFiltered(context.Background(), repository.BulkProcessFilter{}, repository.Page{Number: 1, PerPage: 10})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestBulkProcessRepository_FindFiltered_RowsErr(t *testing.T) {
	t.Parallel()
	db, mock := newMockDB(t)
	repo := mysqlrepo.NewBulkProcessRepository(db)

	mock.ExpectQuery("SELECT COUNT\\(DISTINCT bp\\.`key`\\) FROM bulk_processes bp").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	mock.ExpectQuery("SELECT bp\\.`key`").
		WillReturnRows(sqlmock.NewRows(bulkProcessColumns()).AddRow(
			"job-1", "n", nil, "processing", false, int64(1), "wfa",
			uint64(0), uint64(0), uint64(0), int64(0), int64(0), int64(0),
			nil, nil, time.Now().UTC(), time.Now().UTC(),
		).RowError(0, errors.New("rows err")))

	_, _, err := repo.FindFiltered(context.Background(), repository.BulkProcessFilter{}, repository.Page{Number: 1, PerPage: 10})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestBulkProcessRepository_FindChildrenToStart_RowsErr(t *testing.T) {
	t.Parallel()
	db, mock := newMockDB(t)
	repo := mysqlrepo.NewBulkProcessRepository(db)

	mock.ExpectQuery("SELECT bp\\.`key`").
		WithArgs("parent", valueobject.StatusCreated, valueobject.StatusPaused).
		WillReturnRows(sqlmock.NewRows(bulkProcessColumns()).AddRow(
			"child-1", "n", "parent", "created", false, int64(1), "wfa",
			uint64(0), uint64(0), uint64(0), int64(0), int64(0), int64(0),
			nil, nil, time.Now().UTC(), time.Now().UTC(),
		).RowError(0, errors.New("rows err")))

	if _, err := repo.FindChildrenToStart(context.Background(), mustKey(t, "parent")); err == nil {
		t.Fatal("expected error")
	}
}

func TestBulkProcessRepository_DeleteChildren_NotificationsDeleteError(t *testing.T) {
	t.Parallel()
	db, mock := newMockDB(t)
	repo := mysqlrepo.NewBulkProcessRepository(db)

	mock.ExpectQuery("SELECT `key` FROM bulk_processes WHERE bulk_process_key = \\?").
		WithArgs("parent").
		WillReturnRows(sqlmock.NewRows([]string{"key"}).AddRow("child-1"))
	mock.ExpectQuery("SELECT `key` FROM bulk_processes WHERE bulk_process_key = \\?").
		WithArgs("child-1").
		WillReturnRows(sqlmock.NewRows([]string{"key"}))
	mock.ExpectExec("DELETE FROM bulk_process_tags WHERE bulk_process_key = \\?").
		WithArgs("child-1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec("DELETE FROM process_notifications WHERE bulk_process_key = \\?").
		WithArgs("child-1").
		WillReturnError(errors.New("notifications delete failed"))

	if err := repo.DeleteChildren(context.Background(), mustKey(t, "parent")); err == nil {
		t.Fatal("expected error")
	}
}

func TestBulkProcessRepository_DeleteChildren_UsersDeleteError(t *testing.T) {
	t.Parallel()
	db, mock := newMockDB(t)
	repo := mysqlrepo.NewBulkProcessRepository(db)

	mock.ExpectQuery("SELECT `key` FROM bulk_processes WHERE bulk_process_key = \\?").
		WithArgs("parent").
		WillReturnRows(sqlmock.NewRows([]string{"key"}).AddRow("child-1"))
	mock.ExpectQuery("SELECT `key` FROM bulk_processes WHERE bulk_process_key = \\?").
		WithArgs("child-1").
		WillReturnRows(sqlmock.NewRows([]string{"key"}))
	mock.ExpectExec("DELETE FROM bulk_process_tags WHERE bulk_process_key = \\?").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec("DELETE FROM process_notifications WHERE bulk_process_key = \\?").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec("DELETE FROM process_notification_users WHERE bulk_process_key = \\?").
		WithArgs("child-1").
		WillReturnError(errors.New("users delete failed"))

	if err := repo.DeleteChildren(context.Background(), mustKey(t, "parent")); err == nil {
		t.Fatal("expected error")
	}
}

func TestBulkProcessRepository_FindProcessingKeys_InvalidKeyInRow(t *testing.T) {
	t.Parallel()
	db, mock := newMockDB(t)
	repo := mysqlrepo.NewBulkProcessRepository(db)

	mock.ExpectQuery("SELECT `key` FROM bulk_processes WHERE status = \\?").
		WithArgs(valueobject.StatusProcessing).
		WillReturnRows(sqlmock.NewRows([]string{"key"}).AddRow("valid").AddRow(""))

	if _, err := repo.FindProcessingKeys(context.Background()); err == nil {
		t.Fatal("expected error")
	}
}

func mustKey(t *testing.T, s string) valueobject.ProcessKey {
	t.Helper()
	k, err := valueobject.NewProcessKey(s)
	if err != nil {
		t.Fatal(err)
	}
	return k
}
