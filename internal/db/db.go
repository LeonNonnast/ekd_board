package db

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/LeonNonnast/ekd_board/internal/migrations"
	_ "github.com/jackc/pgx/v5/stdlib" // Register pgx for goose and database/sql.
)

func Open(ctx context.Context, dsn string) (*sql.DB, error) {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	db.SetMaxOpenConns(5)
	db.SetMaxIdleConns(2)
	if err = migrations.Up(ctx, db); err != nil {
		_ = db.Close()
		return nil, err
	}
	return db, nil
}
