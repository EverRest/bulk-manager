package mysql

import (
	"strings"
	"testing"

	"database/sql"
	"errors"

	"m-bulk-manager-go/internal/config"
)

func TestOpen_InvalidDSN(t *testing.T) {
	t.Parallel()
	_, err := Open(config.MySQL{
		Host:     "127.0.0.1",
		Port:     1,
		Database: "bulk",
		User:     "root",
		Password: "",
	})
	if err == nil {
		t.Fatal("expected ping error for unreachable host")
	}
	if !strings.Contains(err.Error(), "mysql ping:") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestOpen_SQLOpenError(t *testing.T) {
	t.Parallel()
	orig := sqlOpen
	sqlOpen = func(string, string) (*sql.DB, error) {
		return nil, errors.New("open failed")
	}
	defer func() { sqlOpen = orig }()

	_, err := Open(config.MySQL{Host: "localhost", Port: 3306, Database: "bulk", User: "u", Password: "p"})
	if err == nil || err.Error() != "open failed" {
		t.Fatalf("err: %v", err)
	}
}
