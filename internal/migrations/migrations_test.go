package migrations

import (
	"context"
	"database/sql"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	_ "github.com/jackc/pgx/v5/stdlib"
)

// A private schema keeps rollback tests isolated from concurrent package tests.
func TestKPIAuthAndBudgetMigrationRoundTrip(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("run make postgres-test")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	admin, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = admin.Close() }()
	schema := "migration_" + uuid.New().String()[0:8]
	if _, err = admin.ExecContext(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if _, err := admin.ExecContext(context.Background(), "DROP SCHEMA "+schema+" CASCADE"); err != nil {
			t.Error(err)
		}
	}()
	u, err := url.Parse(dsn)
	if err != nil {
		t.Fatal(err)
	}
	params := u.Query()
	params.Set("search_path", schema)
	u.RawQuery = params.Encode()
	database, err := sql.Open("pgx", u.String())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = database.Close() }()
	if err = Up(ctx, database); err != nil {
		t.Fatal(err)
	}
	var exists bool
	p, err := provider(database)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = p.Down(ctx); err != nil {
		t.Fatal(err)
	} // account rights
	if _, err = p.Down(ctx); err != nil {
		t.Fatal(err)
	}
	if err = database.QueryRowContext(ctx, "SELECT to_regclass('sync_month') IS NOT NULL").Scan(&exists); err != nil || exists {
		t.Fatal("import rollback", exists, err)
	}
	if _, err = p.Down(ctx); err != nil {
		t.Fatal(err)
	}
	if err = database.QueryRowContext(ctx, "SELECT to_regclass('sync_consent') IS NOT NULL").Scan(&exists); err != nil || exists {
		t.Fatal("sync rollback", exists, err)
	}
	if _, err = p.Down(ctx); err != nil {
		t.Fatal(err)
	}
	if err = database.QueryRowContext(ctx, "SELECT to_regclass('tariff') IS NOT NULL").Scan(&exists); err != nil || exists {
		t.Fatal("tariff rollback", exists, err)
	}
	if _, err = p.Down(ctx); err != nil {
		t.Fatal(err)
	}

	if err = database.QueryRowContext(ctx, "SELECT to_regclass('kpi_definition') IS NOT NULL").Scan(&exists); err != nil || exists {
		t.Fatal("KPI rollback", exists, err)
	}
	if _, err = p.Down(ctx); err != nil {
		t.Fatal(err)
	}
	if err = database.QueryRowContext(ctx, "SELECT to_regclass('session') IS NOT NULL").Scan(&exists); err != nil || exists {
		t.Fatal("auth rollback", exists, err)
	}
	if _, err = p.Down(ctx); err != nil {
		t.Fatal(err)
	}
	if err = database.QueryRowContext(ctx, "SELECT to_regclass('provider_budget') IS NOT NULL").Scan(&exists); err != nil || exists {
		t.Fatal("budget rollback", exists, err)
	}
	if err = Up(ctx, database); err != nil {
		t.Fatal(err)
	}
	if err = Current(ctx, database); err != nil {
		t.Fatal(err)
	}
}
