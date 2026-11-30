package db

import (
	"context"
	"github.com/LeonNonnast/ekd_board/internal/migrations"
	"os"
	"sync"
	"testing"
	"time"
)

// Dedicated disposable database only: this test migrates it and modifies its version.
func TestPostgresIntegration(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL absent; run make postgres-test for real PostgreSQL")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	var wg sync.WaitGroup
	for range 3 {
		wg.Go(func() {
			database, err := Open(ctx, dsn)
			if err != nil {
				t.Error(err)
				return
			}
			defer func() { _ = database.Close() }()
			if err = migrations.Current(ctx, database); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	database, err := Open(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = database.Close() }()
	if _, err = database.ExecContext(ctx, "UPDATE goose_db_version SET version_id = 99 WHERE version_id = 1"); err != nil {
		t.Fatal(err)
	}
	if err = migrations.Current(ctx, database); err == nil {
		t.Error("future migration version accepted")
	}
	if _, err = database.ExecContext(ctx, "UPDATE goose_db_version SET version_id = 1 WHERE version_id = 99"); err != nil {
		t.Fatal(err)
	}
}
