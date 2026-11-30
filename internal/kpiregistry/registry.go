// Package kpiregistry is the PostgreSQL adapter for immutable KPI definitions and
// atomic activation generations. It has no HTTP interface or private energy data.
package kpiregistry

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"

	"github.com/LeonNonnast/ekd_board/internal/kpi"
)

type Registry struct{ db *sql.DB }

func New(db *sql.DB) *Registry { return &Registry{db: db} }

type queryer interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
	QueryRowContext(context.Context, string, ...any) *sql.Row
}
type Manifest map[string]kpi.Info
type Snapshot struct {
	Generation int64        `json:"generation"`
	Manifest   Manifest     `json:"manifest"`
	Catalog    *kpi.Catalog `json:"-"`
}
type Change struct {
	Affected       []string `json:"affected"`
	Removed        []string `json:"removed"`
	Generation     int64    `json:"generation"`
	Previous       int64    `json:"previous"`
	RollbackTarget int64    `json:"rollbackTarget,omitempty"`
	Manifest       Manifest `json:"manifest"`
}
type Entry struct {
	kpi.Info
	Generation int64 `json:"generation"`
}

func head(ctx context.Context, q queryer) (int64, error) {
	var n int64
	err := q.QueryRowContext(ctx, "SELECT generation FROM kpi_registry WHERE singleton").Scan(&n)
	return n, err
}
func readManifest(ctx context.Context, q queryer, generation int64) (Manifest, error) {
	rows, err := q.QueryContext(ctx, "SELECT id,version,hash FROM kpi_manifest WHERE generation=$1 ORDER BY id", generation)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	result := Manifest{}
	for rows.Next() {
		var i kpi.Info
		if err = rows.Scan(&i.ID, &i.Version, &i.Hash); err != nil {
			return nil, err
		}
		i.Status = "candidate"
		result[i.ID] = i
	}
	return result, rows.Err()
}
func rootsOf(m Manifest) []kpi.Info {
	roots := make([]kpi.Info, 0, len(m))
	for _, i := range m {
		roots = append(roots, i)
	}
	sort.Slice(roots, func(i, j int) bool {
		if roots[i].ID == roots[j].ID {
			return roots[i].Version < roots[j].Version
		}
		return roots[i].ID < roots[j].ID
	})
	return roots
}

// load resolves only the requested immutable definitions and their exact pins.
// Registry history is not loaded wholesale; old versions do not consume bundle limits.
func load(ctx context.Context, q queryer, extra map[string][]byte, roots []kpi.Info) (*kpi.Catalog, error) {
	loader, err := kpi.NewLoader()
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	sources := [][]byte{}
	size := 0
	var visit func(string, int, int) error
	visit = func(id string, version, depth int) error {
		if depth > 16 {
			return errors.New("resource_limit: dependency depth exceeds 16")
		}
		key := kpi.Key(id, version)
		if seen[key] {
			return nil
		}
		seen[key] = true
		if len(seen) > kpi.MaxDefinitions {
			return errors.New("resource_limit: compilation exceeds 256 definitions")
		}
		source, ok := extra[key]
		if !ok {
			var text string
			if err := q.QueryRowContext(ctx, "SELECT yaml FROM kpi_definition WHERE id=$1 AND version=$2", id, version).Scan(&text); err != nil {
				if errors.Is(err, sql.ErrNoRows) {
					return fmt.Errorf("unknown_reference: %s", key)
				}
				return err
			}
			source = []byte(text)
		}
		size += len(source)
		if size > kpi.MaxImportBytes {
			return errors.New("resource_limit: compilation exceeds 8 MiB")
		}
		meta, err := loader.Inspect(ctx, source)
		if err != nil {
			return err
		}
		if meta.ID != id || meta.Version != version {
			return errors.New("corrupt KPI identity")
		}
		sources = append(sources, source)
		for _, dep := range meta.Dependencies {
			if err = visit(dep.ID, dep.Version, depth+1); err != nil {
				return err
			}
		}
		return nil
	}
	for _, info := range roots {
		if err = visit(info.ID, info.Version, 1); err != nil {
			return nil, err
		}
	}
	return kpi.Compile(ctx, sources)
}
func beginLocked(ctx context.Context, db *sql.DB) (*sql.Tx, error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	// Dedicated row lock serializes all registry mutations across server processes.
	var generation int64
	if err = tx.QueryRowContext(ctx, "SELECT generation FROM kpi_registry WHERE singleton FOR UPDATE").Scan(&generation); err != nil {
		_ = tx.Rollback()
		return nil, err
	}
	return tx, nil
}
func (r *Registry) Import(ctx context.Context, sources [][]byte, dryRun bool) ([]kpi.Info, error) {
	if len(sources) == 0 || len(sources) > kpi.MaxDefinitions {
		return nil, errors.New("import requires 1..256 definitions")
	}
	size := 0
	for _, b := range sources {
		size += len(b)
	}
	if size > kpi.MaxImportBytes {
		return nil, errors.New("resource_limit: import exceeds 8 MiB")
	}
	loader, err := kpi.NewLoader()
	if err != nil {
		return nil, err
	}
	extra := map[string][]byte{}
	infos := []kpi.Info{}
	for _, b := range sources {
		meta, err := loader.Inspect(ctx, b)
		if err != nil {
			return nil, err
		}
		key := kpi.Key(meta.ID, meta.Version)
		if _, ok := extra[key]; ok {
			return nil, errors.New("duplicate ID/version in import")
		}
		extra[key] = bytes.Clone(b)
		infos = append(infos, meta.Info)
	}
	// Compile and run vectors before opening a write transaction.
	if _, err = load(ctx, r.db, extra, infos); err != nil {
		return nil, err
	}
	sort.Slice(infos, func(i, j int) bool {
		if infos[i].ID == infos[j].ID {
			return infos[i].Version < infos[j].Version
		}
		return infos[i].ID < infos[j].ID
	})
	tx, err := beginLocked(ctx, r.db)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	for _, info := range infos {
		var existing string
		err = tx.QueryRowContext(ctx, "SELECT yaml FROM kpi_definition WHERE id=$1 AND version=$2", info.ID, info.Version).Scan(&existing)
		if err == nil {
			if existing != string(extra[kpi.Key(info.ID, info.Version)]) {
				return nil, fmt.Errorf("conflict: immutable %s", kpi.Key(info.ID, info.Version))
			}
			continue
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}
		var highest int
		if err = tx.QueryRowContext(ctx, "SELECT COALESCE(max(version),0) FROM kpi_definition WHERE id=$1", info.ID).Scan(&highest); err != nil {
			return nil, err
		}
		if info.Version <= highest {
			return nil, errors.New("conflict: new definition version must increase")
		}
		status := "imported"
		if info.Status == "disabled" {
			status = "disabled"
		}
		if _, err = tx.ExecContext(ctx, "INSERT INTO kpi_definition(id,version,hash,yaml,status) VALUES ($1,$2,$3,$4,$5)", info.ID, info.Version, info.Hash, string(extra[kpi.Key(info.ID, info.Version)]), status); err != nil {
			return nil, err
		}
	}
	if dryRun {
		return infos, nil
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return infos, nil
}

// Snapshot reads one complete generation under repeatable read. An in-flight caller
// owns its catalog until completion; loading errors never return a mixed fallback.
func (r *Registry) Snapshot(ctx context.Context) (Snapshot, error) {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return Snapshot{}, err
	}
	defer func() { _ = tx.Rollback() }()
	generation, err := head(ctx, tx)
	if err != nil {
		return Snapshot{}, err
	}
	manifest, err := readManifest(ctx, tx, generation)
	if err != nil {
		return Snapshot{}, err
	}
	c, err := load(ctx, tx, nil, rootsOf(manifest))
	if err != nil {
		return Snapshot{}, err
	}
	if err = c.ValidateManifest(manifest); err != nil {
		return Snapshot{}, err
	}
	if err = tx.Commit(); err != nil {
		return Snapshot{}, err
	}
	return Snapshot{generation, manifest, c}, nil
}
func (r *Registry) Activate(ctx context.Context, id string, version int) (Change, error) {
	generation, err := head(ctx, r.db)
	if err != nil {
		return Change{}, err
	}
	manifest, err := readManifest(ctx, r.db, generation)
	if err != nil {
		return Change{}, err
	}
	roots := append(rootsOf(manifest), kpi.Info{ID: id, Version: version})
	c, err := load(ctx, r.db, nil, roots)
	if err != nil {
		return Change{}, err
	}
	closure, err := c.Manifest(kpi.Key(id, version))
	if err != nil {
		return Change{}, err
	}
	for id, info := range closure {
		manifest[id] = info
	}
	if err = c.ValidateManifest(manifest); err != nil {
		return Change{}, err
	}
	return r.publish(ctx, generation, 0, "activate", id, manifest)
}
func (r *Registry) Rollback(ctx context.Context, id string) (Change, error) {
	generation, err := head(ctx, r.db)
	if err != nil {
		return Change{}, err
	}
	current, err := readManifest(ctx, r.db, generation)
	if err != nil {
		return Change{}, err
	}
	active, ok := current[id]
	if !ok {
		return Change{}, errors.New("no active definition for rollback")
	}
	target := generation
	for {
		var previous sql.NullInt64
		if err = r.db.QueryRowContext(ctx, "SELECT previous_generation FROM kpi_generation WHERE generation=$1", target).Scan(&previous); err != nil {
			return Change{}, err
		}
		if !previous.Valid {
			return Change{}, errors.New("no valid predecessor generation")
		}
		target = previous.Int64
		manifest, err := readManifest(ctx, r.db, target)
		if err != nil {
			return Change{}, err
		}
		prior, exists := manifest[id]
		if !exists {
			return Change{}, errors.New("no previous active version")
		}
		if prior.Version == active.Version && prior.Hash == active.Hash {
			continue
		}
		c, err := load(ctx, r.db, nil, rootsOf(manifest))
		if err != nil {
			return Change{}, err
		}
		if err = c.ValidateManifest(manifest); err != nil {
			return Change{}, err
		}
		return r.publish(ctx, generation, target, "rollback", id, manifest)
	}
}
func (r *Registry) publish(ctx context.Context, expected, target int64, operation, id string, manifest Manifest) (Change, error) {
	tx, err := beginLocked(ctx, r.db)
	if err != nil {
		return Change{}, err
	}
	defer func() { _ = tx.Rollback() }()
	previous, err := head(ctx, tx)
	if err != nil {
		return Change{}, err
	}
	if previous != expected {
		return Change{}, errors.New("conflict: registry generation changed; retry with a fresh manifest")
	}
	old, err := readManifest(ctx, tx, previous)
	if err != nil {
		return Change{}, err
	}
	if manifestsEqual(old, manifest) {
		return Change{Generation: previous, Previous: previous, Manifest: manifest, Affected: []string{}, Removed: []string{}}, nil
	}
	var generation int64
	var rollbackTarget any
	if target != 0 {
		rollbackTarget = target
	}
	if err = tx.QueryRowContext(ctx, "INSERT INTO kpi_generation(previous_generation,rollback_target,operation,subject) VALUES ($1,$2,$3,$4) RETURNING generation", previous, rollbackTarget, operation, id).Scan(&generation); err != nil {
		return Change{}, err
	}
	if _, err = tx.ExecContext(ctx, "UPDATE kpi_definition SET status='inactive' WHERE status='active'"); err != nil {
		return Change{}, err
	}
	for _, i := range rootsOf(manifest) {
		if _, err = tx.ExecContext(ctx, "INSERT INTO kpi_manifest(generation,id,version,hash) VALUES ($1,$2,$3,$4)", generation, i.ID, i.Version, i.Hash); err != nil {
			return Change{}, err
		}
		result, err := tx.ExecContext(ctx, "UPDATE kpi_definition SET status='active',activated_at=CURRENT_TIMESTAMP WHERE id=$1 AND version=$2 AND hash=$3 AND status<>'disabled'", i.ID, i.Version, i.Hash)
		if err != nil {
			return Change{}, err
		}
		n, err := result.RowsAffected()
		if err != nil {
			return Change{}, err
		}
		if n != 1 {
			return Change{}, errors.New("definition cannot be activated")
		}
	}
	if _, err = tx.ExecContext(ctx, "UPDATE kpi_registry SET generation=$1 WHERE singleton", generation); err != nil {
		return Change{}, err
	}
	if err = tx.Commit(); err != nil {
		return Change{}, err
	}
	affected, removed := []string{}, []string{}
	for key, prior := range old {
		next, exists := manifest[key]
		if !exists {
			affected = append(affected, key)
			removed = append(removed, key)
		} else if prior.Version != next.Version || prior.Hash != next.Hash {
			affected = append(affected, key)
		}
	}
	for key := range manifest {
		if _, exists := old[key]; !exists {
			affected = append(affected, key)
		}
	}
	sort.Strings(affected)
	sort.Strings(removed)
	return Change{Generation: generation, Previous: previous, RollbackTarget: target, Manifest: manifest, Affected: affected, Removed: removed}, nil
}
func manifestsEqual(a, b Manifest) bool {
	if len(a) != len(b) {
		return false
	}
	for id, x := range a {
		y, ok := b[id]
		if !ok || x.Version != y.Version || x.Hash != y.Hash {
			return false
		}
	}
	return true
}
func (r *Registry) List(ctx context.Context) ([]Entry, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT d.id,d.version,d.hash,d.status,r.generation FROM kpi_definition d CROSS JOIN kpi_registry r ORDER BY d.id,d.version")
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	entries := []Entry{}
	for rows.Next() {
		var entry Entry
		if err = rows.Scan(&entry.ID, &entry.Version, &entry.Hash, &entry.Status, &entry.Generation); err != nil {
			return nil, err
		}
		entries = append(entries, entry)
	}
	return entries, rows.Err()
}
