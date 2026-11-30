package kpiregistry

import (
	"context"
	"database/sql"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/LeonNonnast/ekd_board/internal/db"
	"github.com/LeonNonnast/ekd_board/internal/kpi"
	"github.com/google/uuid"
	"go.yaml.in/yaml/v3"
)

func testDB(t *testing.T) *sql.DB {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL absent; run make postgres-test")
	}
	admin, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = admin.Close() })
	schema := "kpi_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	if _, err = admin.ExecContext(context.Background(), "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := admin.ExecContext(context.Background(), "DROP SCHEMA "+schema+" CASCADE"); err != nil {
			t.Error(err)
		}
	})
	parsed, err := url.Parse(dsn)
	if err != nil {
		t.Fatal(err)
	}
	params := parsed.Query()
	params.Set("search_path", schema)
	parsed.RawQuery = params.Encode()
	database, err := db.Open(context.Background(), parsed.String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })
	return database
}
func fixture(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("../../contracts/kpi/examples", name+".yaml"))
	if err != nil {
		t.Fatal(err)
	}
	return b
}
func mutate(t *testing.T, b []byte, fn func(map[string]any)) []byte {
	t.Helper()
	var doc map[string]any
	if err := yaml.Unmarshal(b, &doc); err != nil {
		t.Fatal(err)
	}
	fn(doc)
	out, err := yaml.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return out
}
func importSources(t *testing.T, r *Registry, sources ...[]byte) {
	t.Helper()
	if _, err := r.Import(context.Background(), sources, false); err != nil {
		t.Fatal(err)
	}
}
func snap(t *testing.T, r *Registry) Snapshot {
	t.Helper()
	s, err := r.Snapshot(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return s
}
func assertHead(t *testing.T, r *Registry, generation int64) {
	t.Helper()
	if got := snap(t, r); got.Generation != generation {
		t.Fatalf("generation changed: %d != %d", got.Generation, generation)
	}
}
func TestPostgresRegistryLifecycle(t *testing.T) {
	database := testDB(t)
	r := New(database)
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	v1 := fixture(t, "e01")
	v2 := mutate(t, v1, func(d map[string]any) {
		d["version"] = 2
		d["formula"] = "toKWh(sumEnergy(pv) * 2.0)"
		d["testVectors"].([]any)[0].(map[string]any)["expected"].(map[string]any)["value"] = 1.0
	})
	if _, err := r.Import(ctx, [][]byte{v1}, true); err != nil {
		t.Fatal(err)
	}
	entries, err := r.List(ctx)
	if err != nil || len(entries) != 0 {
		t.Fatalf("dry run wrote data: %v %v", entries, err)
	}
	importSources(t, r, v1, v2)
	importSources(t, r, v1)
	changed := append(append([]byte{}, v1...), byte('\n'))
	if _, err = r.Import(ctx, [][]byte{changed}, false); err == nil {
		t.Fatal("overwrote immutable version")
	}
	bad := mutate(t, v2, func(d map[string]any) {
		d["version"] = 3
		d["testVectors"].([]any)[0].(map[string]any)["expected"].(map[string]any)["value"] = 99
	})
	if _, err = r.Import(ctx, [][]byte{bad}, false); err == nil {
		t.Fatal("import accepted false vector")
	}
	initial := snap(t, r)
	if _, err = r.Activate(ctx, "E01", 1); err != nil {
		t.Fatal(err)
	}
	old := snap(t, r)
	if old.Manifest["E01"].Version != 1 || old.Generation == initial.Generation {
		t.Fatal(old)
	}
	if _, err = r.Rollback(ctx, "E01"); err == nil {
		t.Fatal("rollback without predecessor")
	}
	assertHead(t, r, old.Generation)
	if _, err = r.Activate(ctx, "E01", 2); err != nil {
		t.Fatal(err)
	}
	active := snap(t, r)
	if active.Manifest["E01"].Version != 2 || old.Manifest["E01"].Version != 1 {
		t.Fatal("snapshot was not pinned")
	}
	rollback, err := r.Rollback(ctx, "E01")
	if err != nil || rollback.RollbackTarget != old.Generation {
		t.Fatalf("rollback: %+v %v", rollback, err)
	}
	restored := snap(t, r)
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	end := start.Add(time.Hour)
	value := 500.0
	bundle := kpi.Bundle{"pv": {{Start: start, End: end, Value: &value, Status: "complete"}}}
	ec := kpi.EvalContext{Start: start, End: end, Timezone: "Europe/Berlin", DataAsOf: end}
	for _, tc := range []struct {
		snapshot Snapshot
		want     float64
	}{{old, 0.5}, {active, 1.0}, {restored, 0.5}} {
		got, err := tc.snapshot.Catalog.Evaluate(ctx, kpi.Key("E01", tc.snapshot.Manifest["E01"].Version), bundle, ec)
		if err != nil || got.Value != tc.want || got.Status != "complete" {
			t.Fatalf("formula replacement without rebuild: %+v %v", got, err)
		}
	}
	if restored.Manifest["E01"].Version != 1 || restored.Generation <= active.Generation {
		t.Fatal("not restored atomically")
	}
	// A corrupt/manual SQL import still cannot pass activation's compile/vector gate.
	loader, err := kpi.NewLoader()
	if err != nil {
		t.Fatal(err)
	}
	info, err := loader.Inspect(ctx, bad)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = database.ExecContext(ctx, "INSERT INTO kpi_definition(id,version,hash,yaml,status) VALUES ($1,$2,$3,$4,'imported')", info.ID, info.Version, info.Hash, string(bad)); err != nil {
		t.Fatal(err)
	}
	if _, err = r.Activate(ctx, "E01", 3); err == nil {
		t.Fatal("activation accepted false vector")
	}
	assertHead(t, r, restored.Generation)
	disabled := mutate(t, fixture(t, "b05"), func(d map[string]any) { d["status"] = "disabled" })
	importSources(t, r, disabled, fixture(t, "e09"))
	if _, err = r.Activate(ctx, "B05", 1); err == nil {
		t.Fatal("activated disabled definition")
	}
	if _, err = r.Activate(ctx, "E09", 1); err == nil {
		t.Fatal("activated without reviewed evidence")
	}
	assertHead(t, r, restored.Generation)
	for _, query := range []string{
		"UPDATE kpi_definition SET yaml=yaml || E'\\n' WHERE id='E01' AND version=1",
		"UPDATE kpi_definition SET hash=repeat('0',64) WHERE id='E01' AND version=1",
		"DELETE FROM kpi_definition WHERE id='E01' AND version=3",
		"UPDATE kpi_definition SET status='imported' WHERE id='B05'",
		"UPDATE kpi_generation SET subject='changed'",
		"DELETE FROM kpi_manifest",
		"INSERT INTO kpi_manifest(generation,id,version,hash) SELECT r.generation,d.id,d.version,d.hash FROM kpi_registry r CROSS JOIN kpi_definition d WHERE d.id='B05' AND d.version=1",
	} {
		if _, err = database.ExecContext(ctx, query); err == nil {
			t.Errorf("history mutation accepted: %s", query)
		}
	}
}
func dependent(t *testing.T, version int, pin kpi.Info) []byte {
	return mutate(t, fixture(t, "e01"), func(d map[string]any) {
		d["id"] = "A1"
		d["version"] = version
		d["inputs"] = map[string]any{}
		d["formula"] = "kpi_energy"
		d["dependencies"] = []any{map[string]any{"alias": "kpi_energy", "id": pin.ID, "version": pin.Version, "hash": pin.Hash}}
	})
}
func TestPostgresAtomicDependencyRollbackAndReaders(t *testing.T) {
	database := testDB(t)
	r := New(database)
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	v1 := fixture(t, "e01")
	v2 := mutate(t, v1, func(d map[string]any) { d["version"] = 2 })
	infos, err := r.Import(ctx, [][]byte{v1, v2}, false)
	if err != nil {
		t.Fatal(err)
	}
	importSources(t, r, dependent(t, 1, infos[0]), dependent(t, 2, infos[1]))
	if _, err = r.Activate(ctx, "A1", 1); err != nil {
		t.Fatal(err)
	}
	old := snap(t, r)
	if _, err = r.Activate(ctx, "E01", 2); err == nil {
		t.Fatal("accepted mixture of pinned versions")
	}
	assertHead(t, r, old.Generation)
	if _, err = r.Activate(ctx, "A1", 2); err != nil {
		t.Fatal(err)
	}
	importSources(t, r, fixture(t, "b05"))
	if _, err = r.Activate(ctx, "B05", 1); err != nil {
		t.Fatal(err)
	}
	change, err := r.Rollback(ctx, "A1")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(change.Affected, ",") != "A1,B05,E01" || strings.Join(change.Removed, ",") != "B05" || change.RollbackTarget != old.Generation || len(change.Manifest) != 2 || change.Manifest["A1"].Version != 1 || change.Manifest["E01"].Version != 1 {
		t.Fatalf("full manifest not restored: %+v", change)
	}
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			for range 8 {
				s, err := r.Snapshot(ctx)
				if err != nil {
					t.Error(err)
					return
				}
				if s.Manifest["A1"].Version != s.Manifest["E01"].Version {
					t.Error("partial manifest observed")
				}
			}
		})
	}
	for i := range 8 {
		if _, err = r.Activate(ctx, "A1", i%2+1); err != nil {
			t.Fatal(err)
		}
	}
	wg.Wait()
	// Simulate two prepared writers at the same head: exactly one generation wins.
	snapshot := snap(t, r)
	first := Manifest{}
	second := Manifest{}
	for id, info := range snapshot.Manifest {
		first[id] = info
		second[id] = info
	}
	delete(first, "A1")
	delete(second, "A1")
	delete(second, "E01")
	if _, err = r.publish(ctx, snapshot.Generation, 0, "activate", "E01", first); err != nil {
		t.Fatal(err)
	}
	if _, err = r.publish(ctx, snapshot.Generation, 0, "activate", "E01", second); err == nil || !strings.Contains(err.Error(), "generation changed") {
		t.Fatalf("stale write accepted: %v", err)
	}
	if _, err = r.Rollback(ctx, "MISSING"); err == nil || errors.Is(err, context.DeadlineExceeded) {
		t.Fatal("invalid rollback")
	}
}
