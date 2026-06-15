package mysql

import (
	"database/sql"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"m-bulk-manager-go/internal/domain/valueobject"
)

func TestScanBulkProcess_FullRow(t *testing.T) {
	t.Parallel()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	now := time.Date(2024, 6, 1, 12, 0, 0, 0, time.UTC)
	mock.ExpectQuery("SELECT").WillReturnRows(
		sqlmock.NewRows([]string{
			"key", "name", "bulk_process_key", "status", "busy", "chunk_size", "svc",
			"items", "processed", "failed", "client_id", "event_id", "user_id", "user_email", "user_name",
			"created_at", "updated_at",
		}).AddRow(
			"child-1", "child", "parent-1", "created", true, int64(10), "wfa",
			uint64(100), uint64(50), uint64(2),
			int64(11), int64(22), int64(33), "a@b.c", "Alice",
			now, now,
		),
	)

	row := db.QueryRow("SELECT 1")
	p, err := scanBulkProcess(row)
	if err != nil {
		t.Fatal(err)
	}
	if p.Key.String() != "child-1" || p.Name != "child" {
		t.Fatalf("key/name: %s / %s", p.Key, p.Name)
	}
	if p.ParentKey == nil || p.ParentKey.String() != "parent-1" {
		t.Fatalf("parent: %v", p.ParentKey)
	}
	if p.Status != valueobject.StatusCreated || !p.Busy || p.ChunkSize.Int() != 10 {
		t.Fatalf("status/busy/chunk: %s %v %d", p.Status, p.Busy, p.ChunkSize)
	}
	if p.SVC != "wfa" || p.Items != 100 || p.Processed != 50 || p.Failed != 2 {
		t.Fatalf("counts: %+v", p)
	}
	if p.ClientID == nil || *p.ClientID != 11 {
		t.Fatalf("client: %v", p.ClientID)
	}
	if p.UserEmail != "a@b.c" || p.UserName != "Alice" {
		t.Fatalf("user fields: %s %s", p.UserEmail, p.UserName)
	}
}

func TestScanBulkProcess_NullOptionalFields(t *testing.T) {
	t.Parallel()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	now := time.Now().UTC()
	mock.ExpectQuery("SELECT").WillReturnRows(
		sqlmock.NewRows([]string{
			"key", "name", "bulk_process_key", "status", "busy", "chunk_size", "svc",
			"items", "processed", "failed", "client_id", "event_id", "user_id", "user_email", "user_name",
			"created_at", "updated_at",
		}).AddRow(
			"k1", nil, nil, "finished", false, int64(1), nil,
			uint64(0), uint64(0), uint64(0),
			nil, nil, nil, nil, nil,
			now, now,
		),
	)

	p, err := scanBulkProcess(db.QueryRow("SELECT 1"))
	if err != nil {
		t.Fatal(err)
	}
	if p.Name != "" || p.ParentKey != nil || p.SVC != "" {
		t.Fatalf("expected empty optional strings: %+v", p)
	}
	if p.ClientID != nil || p.EventID != nil || p.UserID != nil {
		t.Fatalf("expected nil ids: %+v", p)
	}
}

func TestScanBulkProcess_InvalidKey(t *testing.T) {
	t.Parallel()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	now := time.Now().UTC()
	mock.ExpectQuery("SELECT").WillReturnRows(
		sqlmock.NewRows([]string{
			"key", "name", "bulk_process_key", "status", "busy", "chunk_size", "svc",
			"items", "processed", "failed", "client_id", "event_id", "user_id", "user_email", "user_name",
			"created_at", "updated_at",
		}).AddRow(
			"", nil, nil, "created", false, int64(1), nil,
			uint64(0), uint64(0), uint64(0),
			nil, nil, nil, nil, nil,
			now, now,
		),
	)

	_, err = scanBulkProcess(db.QueryRow("SELECT 1"))
	if err == nil {
		t.Fatal("expected invalid key error")
	}
}

func TestScanBulkProcess_InvalidParentKey(t *testing.T) {
	t.Parallel()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	now := time.Now().UTC()
	mock.ExpectQuery("SELECT").WillReturnRows(
		sqlmock.NewRows([]string{
			"key", "name", "bulk_process_key", "status", "busy", "chunk_size", "svc",
			"items", "processed", "failed", "client_id", "event_id", "user_id", "user_email", "user_name",
			"created_at", "updated_at",
		}).AddRow(
			"k1", nil, " ", "created", false, int64(1), nil,
			uint64(0), uint64(0), uint64(0),
			nil, nil, nil, nil, nil,
			now, now,
		),
	)

	_, err = scanBulkProcess(db.QueryRow("SELECT 1"))
	if err == nil {
		t.Fatal("expected invalid parent key error")
	}
}

func TestNullHelpers(t *testing.T) {
	t.Parallel()

	if ns := nullString(""); ns.Valid {
		t.Fatal("empty nullString should be invalid")
	}
	if ns := nullString("x"); !ns.Valid || ns.String != "x" {
		t.Fatalf("nullString: %+v", ns)
	}

	if ni := nullInt64(nil); ni.Valid {
		t.Fatal("nil nullInt64 should be invalid")
	}
	v := int64(7)
	if ni := nullInt64(&v); !ni.Valid || ni.Int64 != 7 {
		t.Fatalf("nullInt64: %+v", ni)
	}

	if np := nullParentKey(nil); np.Valid {
		t.Fatal("nil parent key should be invalid")
	}
	pk, _ := valueobject.NewProcessKey("p")
	if np := nullParentKey(&pk); !np.Valid || np.String != "p" {
		t.Fatalf("nullParentKey: %+v", np)
	}

	var _ sql.NullString = nullString("ok")
}
