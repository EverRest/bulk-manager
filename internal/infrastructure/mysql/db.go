package mysql

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	// register MySQL driver for database/sql
	_ "github.com/go-sql-driver/mysql"

	"m-bulk-manager-go/internal/config"
)

var sqlOpen = sql.Open

// Open connects to the bulk MySQL database.
func Open(cfg config.MySQL) (*sql.DB, error) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?parseTime=true&charset=utf8mb4&loc=UTC",
		cfg.User, cfg.Password, cfg.Host, cfg.Port, cfg.Database,
	)
	db, err := sqlOpen("mysql", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("mysql ping: %w", err)
	}
	return db, nil
}
