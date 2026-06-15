package mysql_test

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	domainerrors "m-bulk-manager-go/internal/domain/errors"
	"m-bulk-manager-go/internal/domain/repository"
	mysqlrepo "m-bulk-manager-go/internal/infrastructure/mysql"
)

func TestNotificationRepository_Append_NoOp(t *testing.T) {
	t.Parallel()
	db, mock := newMockDB(t)
	repo := mysqlrepo.NewNotificationRepository(db)

	if err := repo.Append(context.Background(), mustKey(t, "k"), nil, nil); err != nil {
		t.Fatal(err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestNotificationRepository_Append_Success(t *testing.T) {
	t.Parallel()
	db, mock := newMockDB(t)
	repo := mysqlrepo.NewNotificationRepository(db)
	key := mustKey(t, "job-1")

	mock.ExpectQuery("SELECT 1 FROM bulk_processes WHERE").
		WithArgs("job-1").
		WillReturnRows(sqlmock.NewRows([]string{"1"}).AddRow(1))

	mock.ExpectExec("INSERT INTO process_notifications").
		WithArgs("job-1", "uri", "app/path").
		WillReturnResult(sqlmock.NewResult(1, 1))

	mock.ExpectExec("INSERT INTO process_notification_users").
		WithArgs("job-1", int64(99)).
		WillReturnResult(sqlmock.NewResult(1, 1))

	err := repo.Append(context.Background(), key,
		[]repository.NotificationTarget{{Type: "uri", Value: "app/path"}},
		[]int64{99},
	)
	if err != nil {
		t.Fatal(err)
	}
}

func TestNotificationRepository_Append_ProcessNotFound(t *testing.T) {
	t.Parallel()
	db, mock := newMockDB(t)
	repo := mysqlrepo.NewNotificationRepository(db)

	mock.ExpectQuery("SELECT 1 FROM bulk_processes WHERE").
		WithArgs("missing").
		WillReturnError(sql.ErrNoRows)

	err := repo.Append(context.Background(), mustKey(t, "missing"),
		[]repository.NotificationTarget{{Type: "role", Value: "ADMIN"}}, nil)
	if !errors.Is(err, domainerrors.ErrNotFound) {
		t.Fatalf("err: %v", err)
	}
}

func TestNotificationRepository_DeleteByProcessKey(t *testing.T) {
	t.Parallel()
	db, mock := newMockDB(t)
	repo := mysqlrepo.NewNotificationRepository(db)

	mock.ExpectExec("DELETE FROM process_notifications WHERE bulk_process_key = \\?").
		WithArgs("job-1").
		WillReturnResult(sqlmock.NewResult(0, 2))
	mock.ExpectExec("DELETE FROM process_notification_users WHERE bulk_process_key = \\?").
		WithArgs("job-1").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := repo.DeleteByProcessKey(context.Background(), mustKey(t, "job-1")); err != nil {
		t.Fatal(err)
	}
}

func TestNotificationRepository_LoadByProcessKey(t *testing.T) {
	t.Parallel()
	db, mock := newMockDB(t)
	repo := mysqlrepo.NewNotificationRepository(db)

	mock.ExpectQuery("SELECT type, value FROM process_notifications WHERE bulk_process_key = \\?").
		WithArgs("job-1").
		WillReturnRows(sqlmock.NewRows([]string{"type", "value"}).
			AddRow("uri", "u1").
			AddRow("resource", "r1").
			AddRow("role", "ADMIN").
			AddRow("unknown", "ignored"))

	mock.ExpectQuery("SELECT user_id FROM process_notification_users WHERE bulk_process_key = \\?").
		WithArgs("job-1").
		WillReturnRows(sqlmock.NewRows([]string{"user_id"}).AddRow(int64(1)).AddRow(int64(2)))

	data, err := repo.LoadByProcessKey(context.Background(), mustKey(t, "job-1"))
	if err != nil {
		t.Fatal(err)
	}
	if len(data.URIs) != 1 || len(data.Resources) != 1 || len(data.Roles) != 1 {
		t.Fatalf("data: %+v", data)
	}
	if len(data.UserIDs) != 2 {
		t.Fatalf("user ids: %v", data.UserIDs)
	}
}

func TestNotificationRepository_ListByProcessKey(t *testing.T) {
	t.Parallel()
	db, mock := newMockDB(t)
	repo := mysqlrepo.NewNotificationRepository(db)

	mock.ExpectQuery("SELECT type, value FROM process_notifications WHERE bulk_process_key = \\?").
		WithArgs("k").
		WillReturnRows(sqlmock.NewRows([]string{"type", "value"}).AddRow("uri", "x"))

	mock.ExpectQuery("SELECT user_id FROM process_notification_users WHERE bulk_process_key = \\?").
		WithArgs("k").
		WillReturnRows(sqlmock.NewRows([]string{"user_id"}).AddRow(int64(7)))

	targets, userIDs, err := repo.ListByProcessKey(context.Background(), mustKey(t, "k"))
	if err != nil {
		t.Fatal(err)
	}
	if len(targets) != 1 || targets[0].Type != "uri" {
		t.Fatalf("targets: %+v", targets)
	}
	if len(userIDs) != 1 || userIDs[0] != 7 {
		t.Fatalf("users: %v", userIDs)
	}
}

func TestNotificationRepository_LoadByProcessKey_QueryError(t *testing.T) {
	t.Parallel()
	db, mock := newMockDB(t)
	repo := mysqlrepo.NewNotificationRepository(db)

	mock.ExpectQuery("SELECT type, value FROM process_notifications").
		WillReturnError(errors.New("load failed"))

	_, err := repo.LoadByProcessKey(context.Background(), mustKey(t, "k"))
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestNotificationRepository_DeleteByProcessKey_Error(t *testing.T) {
	t.Parallel()
	db, mock := newMockDB(t)
	repo := mysqlrepo.NewNotificationRepository(db)

	mock.ExpectExec("DELETE FROM process_notifications WHERE bulk_process_key = \\?").
		WillReturnError(errors.New("delete failed"))

	if err := repo.DeleteByProcessKey(context.Background(), mustKey(t, "k")); err == nil {
		t.Fatal("expected error")
	}
}

func TestNotificationRepository_ListByProcessKey_UserQueryError(t *testing.T) {
	t.Parallel()
	db, mock := newMockDB(t)
	repo := mysqlrepo.NewNotificationRepository(db)

	mock.ExpectQuery("SELECT type, value FROM process_notifications WHERE bulk_process_key = \\?").
		WithArgs("k").
		WillReturnRows(sqlmock.NewRows([]string{"type", "value"}))

	mock.ExpectQuery("SELECT user_id FROM process_notification_users WHERE bulk_process_key = \\?").
		WillReturnError(errors.New("users query failed"))

	_, _, err := repo.ListByProcessKey(context.Background(), mustKey(t, "k"))
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestNotificationRepository_Append_TargetInsertError(t *testing.T) {
	t.Parallel()
	db, mock := newMockDB(t)
	repo := mysqlrepo.NewNotificationRepository(db)

	mock.ExpectQuery("SELECT 1 FROM bulk_processes WHERE").
		WithArgs("job-1").
		WillReturnRows(sqlmock.NewRows([]string{"1"}).AddRow(1))
	mock.ExpectExec("INSERT INTO process_notifications").
		WillReturnError(errors.New("insert failed"))

	err := repo.Append(context.Background(), mustKey(t, "job-1"),
		[]repository.NotificationTarget{{Type: "uri", Value: "/x"}}, nil)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestNotificationRepository_Append_UserInsertError(t *testing.T) {
	t.Parallel()
	db, mock := newMockDB(t)
	repo := mysqlrepo.NewNotificationRepository(db)

	mock.ExpectQuery("SELECT 1 FROM bulk_processes WHERE").
		WithArgs("job-1").
		WillReturnRows(sqlmock.NewRows([]string{"1"}).AddRow(1))
	mock.ExpectExec("INSERT INTO process_notification_users").
		WithArgs("job-1", int64(1)).
		WillReturnError(errors.New("user insert failed"))

	err := repo.Append(context.Background(), mustKey(t, "job-1"), nil, []int64{1})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestNotificationRepository_Append_EnsureProcessQueryError(t *testing.T) {
	t.Parallel()
	db, mock := newMockDB(t)
	repo := mysqlrepo.NewNotificationRepository(db)

	mock.ExpectQuery("SELECT 1 FROM bulk_processes WHERE").
		WillReturnError(errors.New("lookup failed"))

	err := repo.Append(context.Background(), mustKey(t, "job-1"),
		[]repository.NotificationTarget{{Type: "uri", Value: "/x"}}, nil)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestNotificationRepository_DeleteByProcessKey_UsersError(t *testing.T) {
	t.Parallel()
	db, mock := newMockDB(t)
	repo := mysqlrepo.NewNotificationRepository(db)

	mock.ExpectExec("DELETE FROM process_notifications WHERE bulk_process_key = \\?").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec("DELETE FROM process_notification_users WHERE bulk_process_key = \\?").
		WillReturnError(errors.New("users delete failed"))

	if err := repo.DeleteByProcessKey(context.Background(), mustKey(t, "k")); err == nil {
		t.Fatal("expected error")
	}
}

func TestNotificationRepository_LoadByProcessKey_ScanError(t *testing.T) {
	t.Parallel()
	db, mock := newMockDB(t)
	repo := mysqlrepo.NewNotificationRepository(db)

	mock.ExpectQuery("SELECT type, value FROM process_notifications").
		WillReturnRows(sqlmock.NewRows([]string{"type", "value"}).AddRow(nil, nil))

	_, err := repo.LoadByProcessKey(context.Background(), mustKey(t, "k"))
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestNotificationRepository_LoadByProcessKey_UserScanError(t *testing.T) {
	t.Parallel()
	db, mock := newMockDB(t)
	repo := mysqlrepo.NewNotificationRepository(db)

	mock.ExpectQuery("SELECT type, value FROM process_notifications").
		WillReturnRows(sqlmock.NewRows([]string{"type", "value"}))
	mock.ExpectQuery("SELECT user_id FROM process_notification_users").
		WillReturnRows(sqlmock.NewRows([]string{"user_id"}).AddRow("bad"))

	_, err := repo.LoadByProcessKey(context.Background(), mustKey(t, "k"))
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestNotificationRepository_ListByProcessKey_ScanError(t *testing.T) {
	t.Parallel()
	db, mock := newMockDB(t)
	repo := mysqlrepo.NewNotificationRepository(db)

	mock.ExpectQuery("SELECT type, value FROM process_notifications").
		WillReturnRows(sqlmock.NewRows([]string{"type", "value"}).AddRow(nil, nil))

	_, _, err := repo.ListByProcessKey(context.Background(), mustKey(t, "k"))
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestNotificationRepository_ListByProcessKey_UserScanError(t *testing.T) {
	t.Parallel()
	db, mock := newMockDB(t)
	repo := mysqlrepo.NewNotificationRepository(db)

	mock.ExpectQuery("SELECT type, value FROM process_notifications").
		WillReturnRows(sqlmock.NewRows([]string{"type", "value"}))
	mock.ExpectQuery("SELECT user_id FROM process_notification_users").
		WillReturnRows(sqlmock.NewRows([]string{"user_id"}).AddRow("bad"))

	_, _, err := repo.ListByProcessKey(context.Background(), mustKey(t, "k"))
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestNotificationRepository_LoadByProcessKey_RowsErr(t *testing.T) {
	t.Parallel()
	db, mock := newMockDB(t)
	repo := mysqlrepo.NewNotificationRepository(db)

	mock.ExpectQuery("SELECT type, value FROM process_notifications").
		WillReturnRows(sqlmock.NewRows([]string{"type", "value"}).
			AddRow("uri", "x").RowError(0, errors.New("rows err")))

	_, err := repo.LoadByProcessKey(context.Background(), mustKey(t, "k"))
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestNotificationRepository_LoadByProcessKey_UserQueryError(t *testing.T) {
	t.Parallel()
	db, mock := newMockDB(t)
	repo := mysqlrepo.NewNotificationRepository(db)

	mock.ExpectQuery("SELECT type, value FROM process_notifications").
		WillReturnRows(sqlmock.NewRows([]string{"type", "value"}))
	mock.ExpectQuery("SELECT user_id FROM process_notification_users").
		WillReturnError(errors.New("users query failed"))

	_, err := repo.LoadByProcessKey(context.Background(), mustKey(t, "k"))
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestNotificationRepository_ListByProcessKey_QueryError(t *testing.T) {
	t.Parallel()
	db, mock := newMockDB(t)
	repo := mysqlrepo.NewNotificationRepository(db)

	mock.ExpectQuery("SELECT type, value FROM process_notifications").
		WillReturnError(errors.New("list query failed"))

	_, _, err := repo.ListByProcessKey(context.Background(), mustKey(t, "k"))
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestNotificationRepository_ListByProcessKey_RowsErr(t *testing.T) {
	t.Parallel()
	db, mock := newMockDB(t)
	repo := mysqlrepo.NewNotificationRepository(db)

	mock.ExpectQuery("SELECT type, value FROM process_notifications").
		WillReturnRows(sqlmock.NewRows([]string{"type", "value"}).
			AddRow("uri", "x").RowError(0, errors.New("rows err")))

	_, _, err := repo.ListByProcessKey(context.Background(), mustKey(t, "k"))
	if err == nil {
		t.Fatal("expected error")
	}
}
