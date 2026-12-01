package syncer

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"net/url"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/LeonNonnast/ekd_board/internal/budget"
	"github.com/LeonNonnast/ekd_board/internal/credentials/stored"
	"github.com/LeonNonnast/ekd_board/internal/db"
	"github.com/LeonNonnast/ekd_board/internal/provider"
	"github.com/LeonNonnast/ekd_board/internal/provider/sim"
	"github.com/LeonNonnast/ekd_board/internal/syncconsent"
	"github.com/google/uuid"
	"github.com/riverqueue/river"
)

type fixture struct {
	s                                      *Service
	db                                     *sql.DB
	account, installation, external, month uuid.UUID
}

func setup(t *testing.T) *fixture {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("requires make postgres-test")
	}
	ctx := context.Background()
	admin, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	schema := "sync_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	if _, err = admin.ExecContext(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	u, err := url.Parse(dsn)
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	q.Set("search_path", schema)
	u.RawQuery = q.Encode()
	database, err := db.Open(ctx, u.String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = database.Close()
		_, e := admin.ExecContext(ctx, "DROP SCHEMA "+schema+" CASCADE")
		if e != nil {
			t.Error(e)
		}
		_ = admin.Close()
	})
	cipher, err := stored.New(bytes.Repeat([]byte{9}, 32), 1)
	if err != nil {
		t.Fatal(err)
	}
	simulator, err := sim.New(sim.Config{Profile: sim.AllDevices, Seed: 5, Now: time.Now()})
	if err != nil {
		t.Fatal(err)
	}
	s, err := New(database, cipher, func(string) provider.Provider { return simulator })
	if err != nil {
		t.Fatal(err)
	}
	f := &fixture{s: s, db: database, account: uuid.New(), installation: uuid.New(), external: uuid.MustParse("00000000-0000-4000-8000-000000000001"), month: uuid.New()}
	f.exec(t, `UPDATE provider_budget_guard SET recovery_until=now()-interval '1 hour'`)
	f.exec(t, `INSERT INTO account(id)VALUES($1)`, f.account)
	f.exec(t, `INSERT INTO provider_installation(provider,external_uuid,account_id) VALUES('ekd',$1,$2)`, f.external, f.account)
	f.exec(t, `INSERT INTO installation(id,account_id,external_uuid)VALUES($1,$2,$3)`, f.installation, f.account, f.external)
	terms, err := syncconsent.Terms("en", []uuid.UUID{f.installation})
	if err != nil {
		t.Fatal(err)
	}
	data, hash, err := syncconsent.Evidence(terms)
	if err != nil {
		t.Fatal(err)
	}
	f.exec(t, `INSERT INTO sync_consent(account_id,version,text_hash,terms,granted_at,generation)VALUES($1,'1.0',$2,$3,now(),1)`, f.account, hash, string(data))
	tx, err := database.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err = cipher.Put(ctx, tx, f.account, []byte("synthetic-test-key")); err != nil {
		t.Fatal(err)
	}
	if err = tx.Commit(); err != nil {
		t.Fatal(err)
	}
	f.exec(t, `INSERT INTO sync_state(account_id,installation_id,stream,generation)VALUES($1,$2,'history',1)`, f.account, f.installation)
	f.exec(t, `INSERT INTO sync_month(id,account_id,installation_id,generation,month_start,next_day)VALUES($1,$2,$3,1,'2026-03-01','2026-03-29')`, f.month, f.account, f.installation)
	return f
}
func (f *fixture) exec(t *testing.T, q string, args ...any) {
	t.Helper()
	if _, err := f.db.ExecContext(context.Background(), q, args...); err != nil {
		t.Fatal(err)
	}
}
func (f *fixture) count(t *testing.T, q string, args ...any) int {
	t.Helper()
	var n int
	if err := f.db.QueryRowContext(context.Background(), q, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}
func checkWork(t *testing.T, err error) {
	t.Helper()
	var snooze *river.JobSnoozeError
	if err != nil && !errors.As(err, &snooze) {
		t.Fatal(err)
	}
}
func (f *fixture) resetBudget(t *testing.T) { f.exec(t, `DELETE FROM provider_budget`) }

func TestImportIdempotentDSTAndAtomicRollback(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	checkWork(t, f.s.process(ctx, f.month, true))
	n := f.count(t, `SELECT count(*) FROM energy_interval`)
	if n == 0 {
		var reason sql.NullString
		var next time.Time
		_ = f.db.QueryRow(`SELECT paused_reason,next_attempt_at FROM sync_state`).Scan(&reason, &next)
		t.Fatalf("no readings: reason=%v next=%v now=%v", reason, next, time.Now())
	}
	var duration float64
	if err := f.db.QueryRowContext(ctx, `SELECT sum(extract(epoch FROM(end_utc-start_utc)))/3600 FROM energy_interval WHERE channel='pv'`).Scan(&duration); err != nil {
		t.Fatal(err)
	}
	if duration != 23 {
		t.Fatalf("DST day %v hours", duration)
	}
	f.exec(t, `UPDATE sync_month SET next_day='2026-03-29' WHERE id=$1`, f.month)
	checkWork(t, f.s.process(ctx, f.month, true))
	if got := f.count(t, `SELECT count(*) FROM energy_interval`); got != n {
		t.Fatalf("duplicates: %d != %d", got, n)
	}
	var watermark time.Time
	if err := f.db.QueryRow(`SELECT watermark FROM sync_state`).Scan(&watermark); err != nil {
		t.Fatal(err)
	}
	// A failure after interval INSERTs but before watermark must roll back both.
	f.exec(t, `CREATE FUNCTION fail_import() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'synthetic crash'; END $$`)
	f.exec(t, `CREATE TRIGGER fail_watermark BEFORE UPDATE OF watermark ON sync_state FOR EACH ROW EXECUTE FUNCTION fail_import()`)
	err := f.s.process(ctx, f.month, true)
	if err == nil {
		t.Fatal("expected crash")
	}
	if got := f.count(t, `SELECT count(*) FROM energy_interval`); got != n {
		t.Fatal("partial data committed")
	}
	if got := f.count(t, `SELECT count(*) FROM sync_month WHERE id=$1 AND next_day='2026-03-30'`, f.month); got != 1 {
		t.Fatal("cursor moved on crash")
	}
	var after time.Time
	if err := f.db.QueryRow(`SELECT watermark FROM sync_state`).Scan(&after); err != nil || !after.Equal(watermark) {
		t.Fatal("watermark changed on crash", err)
	}
}
func TestLeaseConcurrentWorkersAndExpiry(t *testing.T) {
	f := setup(t)
	other, err := New(f.db, f.s.cipher, f.s.factory)
	if err != nil {
		t.Fatal(err)
	}
	var winners atomic.Int32
	var wg sync.WaitGroup
	start := make(chan struct{})
	for _, s := range []*Service{f.s, other} {
		wg.Go(func() {
			<-start
			r, e := s.acquire(context.Background(), f.month, true)
			if e == nil {
				winners.Add(1)
				_ = r
			} else if !errors.Is(e, errLease) {
				t.Error(e)
			}
		})
	}
	close(start)
	wg.Wait()
	if winners.Load() != 1 {
		t.Fatal("multiple active leases")
	}
	f.exec(t, `UPDATE sync_state SET lease_until=now()-interval '1 second'`)
	r, err := other.acquire(context.Background(), f.month, true)
	if err != nil {
		t.Fatal("crash recovery", err)
	}
	other.release(r)
}

type hookedProvider struct {
	provider.Provider
	history func(context.Context, string, provider.Query, provider.Conditional) (provider.Data, error)
}

func (p hookedProvider) History(ctx context.Context, id string, q provider.Query, c provider.Conditional) (provider.Data, error) {
	return p.history(ctx, id, q, c)
}
func TestRevokeDuringIOFencesCommit(t *testing.T) {
	f := setup(t)
	base := f.s.factory("")
	var once sync.Once
	f.s.factory = func(string) provider.Provider {
		return hookedProvider{Provider: base, history: func(ctx context.Context, id string, q provider.Query, c provider.Conditional) (provider.Data, error) {
			d, e := base.History(ctx, id, q, c)
			once.Do(func() {
				f.exec(t, `UPDATE sync_consent SET revoked_at=now(),generation=generation+1`)
				f.exec(t, `DELETE FROM stored_credential`)
				f.exec(t, `DELETE FROM sync_state`)
			})
			return d, e
		}}
	}
	checkWork(t, f.s.process(context.Background(), f.month, true))
	if f.count(t, `SELECT count(*) FROM energy_interval`)+f.count(t, `SELECT count(*) FROM measurement`) != 0 {
		t.Fatal("revoked import committed")
	}
	if f.count(t, `SELECT count(*) FROM sync_month WHERE next_day='2026-03-29'`) != 1 {
		t.Fatal("watermark changed")
	}
}
func TestProviderFailuresPauseAndThrottle(t *testing.T) {
	for _, failure := range []provider.ErrorClass{provider.Unauthorized, provider.Forbidden, provider.NotFound, provider.RateLimited} {
		t.Run(string(failure), func(t *testing.T) {
			f := setup(t)
			p, err := sim.New(sim.Config{Profile: sim.PVBattery, Seed: 5, Now: time.Now(), Failure: failure})
			if err != nil {
				t.Fatal(err)
			}
			f.s.factory = func(string) provider.Provider { return p }
			checkWork(t, f.s.process(context.Background(), f.month, true))
			var reason sql.NullString
			var next time.Time
			if err = f.db.QueryRow(`SELECT paused_reason,next_attempt_at FROM sync_state`).Scan(&reason, &next); err != nil {
				t.Fatal(err)
			}
			if failure == provider.RateLimited {
				if reason.Valid || !next.After(time.Now()) {
					t.Fatal("429 not deferred")
				}
			} else if !reason.Valid {
				t.Fatal("not paused")
			}
			before := f.count(t, `SELECT COALESCE(sum(used),0) FROM provider_budget`)
			checkWork(t, f.s.process(context.Background(), f.month, true))
			after := f.count(t, `SELECT COALESCE(sum(used),0) FROM provider_budget`)
			if before != after {
				t.Fatal("retry storm")
			}
		})
	}
}
func TestBudgetLeavesLiveCapacity(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	// Background attempts share the same persisted account window as Live.
	for n := 0; n < 44; n++ {
		r, e := f.s.budget.Reserve(ctx, f.account.String(), budget.Backfill)
		if e != nil || !r.OK {
			t.Fatal(n, e)
		}
	}
	checkWork(t, f.s.process(ctx, f.month, true))
	for n := 0; n < 4; n++ {
		r, e := f.s.budget.Reserve(ctx, f.account.String(), budget.Live)
		if e != nil || !r.OK {
			t.Fatal("live starved", n, e)
		}
	}
	for n := 0; n < 2; n++ {
		r, e := f.s.budget.Reserve(ctx, f.account.String(), budget.Login)
		if e != nil || !r.OK {
			t.Fatal(n, e)
		}
	}
	for _, priority := range []budget.Priority{budget.Backfill, budget.History, budget.Live, budget.Login} {
		r, e := f.s.budget.Reserve(ctx, f.account.String(), priority)
		if e != nil || r.OK {
			t.Fatal("budget exceeded", priority, e)
		}
	}
	if got := f.count(t, `SELECT sum(used) FROM provider_budget`); got != 50 {
		t.Fatal(got)
	}
}
func TestSchedulerQueueUniquenessAndShutdown(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	if err := f.s.Schedule(ctx); err != nil {
		t.Fatal(err)
	}
	if err := f.s.Schedule(ctx); err != nil {
		t.Fatal(err)
	}
	if f.count(t, `SELECT count(*) FROM river_job WHERE kind='sync_increment'`) != 1 {
		t.Fatal("duplicate increment")
	}
	if f.count(t, `SELECT count(*) FROM river_job WHERE kind='sync_backfill'`) != 1 {
		t.Fatal("duplicate backfill")
	}
	if f.count(t, `SELECT count(*) FROM river_job WHERE args::text LIKE '%synthetic-test-key%'`) != 0 {
		t.Fatal("secret payload")
	}
	var selected string
	if err := f.db.QueryRow(`SELECT m.month_start::text FROM river_job j JOIN sync_month m ON m.id=(j.args->>'monthId')::uuid WHERE j.kind='sync_backfill'`).Scan(&selected); err != nil {
		t.Fatal(err)
	}
	// Only closed days are backfilled: on the first, the newest eligible
	// month is the previous month.
	local := time.Now().In(mustLocation(t)).AddDate(0, 0, -1)
	if selected != local.Format("2006-01")+"-01" {
		t.Fatal("not newest month", selected)
	}
	// Completed increments must not suppress the next hourly job.
	f.exec(t, `UPDATE river_job SET state='completed',finalized_at=now() WHERE kind='sync_increment'`)
	if err := f.s.Schedule(ctx); err != nil {
		t.Fatal(err)
	}
	if f.count(t, `SELECT count(*) FROM river_job WHERE kind='sync_increment'`) != 2 {
		t.Fatal("increment lost after completion")
	}
	start := time.Now()
	if err := f.s.Start(ctx); err != nil {
		t.Fatal(err)
	}
	shutdown, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	if err := f.s.Stop(shutdown); err != nil {
		t.Fatal(err)
	}
	if time.Since(start) >= 10*time.Second {
		t.Fatal("shutdown exceeded budget")
	}
}
func mustLocation(t *testing.T) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		t.Fatal(err)
	}
	return loc
}

func TestStoredReadLiveSplitConsentAndTenant(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	checkWork(t, f.s.process(ctx, f.month, true))
	calls := 0
	live := func(context.Context, provider.Query) (provider.Data, error) { calls++; return provider.Data{}, nil }
	q := provider.Query{Kind: provider.Work, Scope: provider.Common, Period: provider.Day, LocalDate: "2026-03-29", Resolution: "60m"}
	data, err := Read(ctx, f.db, f.account, f.installation, q, time.Now(), live)
	if err != nil || len(data.Series) == 0 || calls != 0 {
		t.Fatal("stored history", err, calls)
	}
	if data.FetchedAt.IsZero() {
		t.Fatal("missing data timestamp")
	}
	foreign, err := Read(ctx, f.db, uuid.New(), f.installation, q, time.Now(), live)
	if err != nil || len(foreign.Series) != 0 || calls != 1 {
		t.Fatal("foreign data leaked", err)
	}
	// A mixed current month reads only today's LIVE day, not the entire month.
	var period provider.Period
	var date string
	mixed := func(_ context.Context, q provider.Query) (provider.Data, error) {
		period = q.Period
		date = q.LocalDate
		return provider.Data{}, nil
	}
	now := time.Now()
	q.Period = provider.Month
	q.LocalDate = now.In(mustLocation(t)).Format("2006-01-02")
	if _, err = Read(ctx, f.db, f.account, f.installation, q, now, mixed); err != nil {
		t.Fatal(err)
	}
	if period != provider.Day || date != q.LocalDate {
		t.Fatal("live month fanout", period, date)
	}
	f.exec(t, `UPDATE sync_consent SET revoked_at=now(),generation=generation+1`)
	q.Period = provider.Day
	q.LocalDate = "2026-03-29"
	data, err = Read(ctx, f.db, f.account, f.installation, q, now, live)
	if err != nil || len(data.Series) != 0 || calls != 2 {
		t.Fatal("disabled sync leaked history", err)
	}
}

func TestStatusScopeAndMonthCompletion(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	if err := f.s.Schedule(ctx); err != nil {
		t.Fatal(err)
	}
	status, err := Status(ctx, f.db, f.account, map[uuid.UUID]uuid.UUID{f.installation: f.external})
	if err != nil || len(status.Installations) != 1 || status.Installations[0].MonthsPending < 12 {
		t.Fatal("missing progress", status, err)
	}
	hidden, err := Status(ctx, f.db, f.account, map[uuid.UUID]uuid.UUID{})
	if err != nil || len(hidden.Installations) != 0 {
		t.Fatal("scope leak", err)
	}
	checkWork(t, f.s.process(ctx, f.month, true))
	f.exec(t, `UPDATE sync_month SET next_day='2026-03-31' WHERE id=$1`, f.month)
	checkWork(t, f.s.process(ctx, f.month, true))
	if f.count(t, `SELECT count(*) FROM sync_month WHERE id=$1 AND next_day='2026-04-01' AND completed_at IS NOT NULL`, f.month) != 1 {
		t.Fatal("month not completed")
	}
}

func TestShutdownCancelsActiveProviderIO(t *testing.T) {
	f := setup(t)
	base := f.s.factory("")
	entered := make(chan struct{})
	var once sync.Once
	f.s.factory = func(string) provider.Provider {
		return hookedProvider{Provider: base, history: func(ctx context.Context, _ string, _ provider.Query, _ provider.Conditional) (provider.Data, error) {
			once.Do(func() { close(entered) })
			<-ctx.Done()
			return provider.Data{}, ctx.Err()
		}}
	}
	ctx := context.Background()
	if err := f.s.Schedule(ctx); err != nil {
		t.Fatal(err)
	}
	if err := f.s.Start(ctx); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		stop, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = f.s.Stop(stop)
	})
	select {
	case <-entered:
	case <-time.After(5 * time.Second):
		t.Fatal("worker did not start")
	}
	start := time.Now()
	stop, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	if err := f.s.Stop(stop); err != nil {
		t.Fatal(err)
	}
	if time.Since(start) >= 10*time.Second {
		t.Fatal("shutdown too slow")
	}
	if f.count(t, `SELECT count(*) FROM energy_interval`) != 0 {
		t.Fatal("canceled data committed")
	}
	if f.count(t, `SELECT count(*) FROM sync_state WHERE watermark IS NOT NULL`) != 0 {
		t.Fatal("canceled watermark")
	}
}

func TestIncrementReplacesDaysAndMissingChannels(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	checkWork(t, f.s.process(ctx, f.installation, false))
	before := f.count(t, `SELECT count(*) FROM energy_interval`)
	if before == 0 {
		t.Fatal("no increment")
	}
	f.exec(t, `UPDATE sync_state SET increment_due_at=now()-interval '1 hour'`)
	checkWork(t, f.s.process(ctx, f.installation, false))
	if f.count(t, `SELECT count(*) FROM energy_interval`) != before {
		t.Fatal("duplicate increment")
	}
	// An empty successful native response replaces old readings with a gap.
	base := f.s.factory("")
	f.s.factory = func(string) provider.Provider {
		return hookedProvider{Provider: base, history: func(context.Context, string, provider.Query, provider.Conditional) (provider.Data, error) {
			return provider.Data{Meta: provider.Meta{FetchedAt: time.Now()}}, nil
		}}
	}
	checkWork(t, f.s.process(ctx, f.installation, false))
	if f.count(t, `SELECT count(*) FROM energy_interval`)+f.count(t, `SELECT count(*) FROM measurement`) != 0 {
		t.Fatal("stale readings retained")
	}
}

func TestDSTWholeMonths(t *testing.T) {
	for _, month := range []struct {
		start, end string
		hours      int
	}{{"2026-03-01", "2026-04-01", 743}, {"2026-10-01", "2026-11-01", 745}} {
		t.Run(month.start, func(t *testing.T) {
			f := setup(t)
			f.exec(t, `UPDATE sync_month SET month_start=$2,next_day=$2 WHERE id=$1`, f.month, month.start)
			for n := 0; n < 31; n++ {
				// Advance a synthetic request window between days, without modifying the
				// real limiter or using any provider key. Every import still reserves.
				f.resetBudget(t)
				checkWork(t, f.s.process(context.Background(), f.month, true))
			}
			var hours float64
			if err := f.db.QueryRow(`SELECT sum(extract(epoch FROM(end_utc-start_utc)))/3600 FROM energy_interval WHERE channel='pv'`).Scan(&hours); err != nil {
				t.Fatal(err)
			}
			if hours != float64(month.hours) {
				t.Fatalf("got %v hours, want %d", hours, month.hours)
			}
			if f.count(t, `SELECT count(*) FROM sync_month WHERE completed_at IS NOT NULL AND next_day=$1`, month.end) != 1 {
				t.Fatal("month incomplete")
			}
		})
	}
}

func TestNoOptionalHistoryWithoutDeviceEvidence(t *testing.T) {
	f := setup(t)
	base, err := sim.New(sim.Config{Profile: sim.PVOnly, Seed: 5, Now: time.Now()})
	if err != nil {
		t.Fatal(err)
	}
	calls := 0
	f.s.factory = func(string) provider.Provider {
		return hookedProvider{Provider: base, history: func(ctx context.Context, id string, q provider.Query, c provider.Conditional) (provider.Data, error) {
			calls++
			if q.Scope != provider.Common || q.Resolution != "60m" || q.Period != provider.Day {
				t.Fatal("unexpected endpoint", q)
			}
			return base.History(ctx, id, q, c)
		}}
	}
	checkWork(t, f.s.process(context.Background(), f.month, true))
	if calls != 1 || f.count(t, `SELECT sum(used) FROM provider_budget`) != 3 {
		t.Fatal("unexpected request count", calls)
	}
}

func TestEstimateUsesObservedThroughputAndPause(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	checkWork(t, f.s.process(ctx, f.month, true))
	f.exec(t, `UPDATE sync_state SET started_at=now()-interval '4 hours'`)
	status, err := Status(ctx, f.db, f.account, map[uuid.UUID]uuid.UUID{f.installation: f.external})
	if err != nil {
		t.Fatal(err)
	}
	estimate := status.Installations[0].EstimatedRemainingSeconds
	if estimate == nil || *estimate < 2*4*3600 {
		t.Fatal("estimate ignores observed throughput", estimate)
	}
	f.exec(t, `UPDATE sync_state SET paused_reason='key_invalid'`)
	status, err = Status(ctx, f.db, f.account, map[uuid.UUID]uuid.UUID{f.installation: f.external})
	if err != nil || status.EstimatedRemainingSeconds != nil || status.Installations[0].EstimatedRemainingSeconds != nil {
		t.Fatal("paused completion promise", err)
	}
}

func TestExpiredLeaseCannotCommit(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	old, err := f.s.acquire(ctx, f.month, true)
	if err != nil {
		t.Fatal(err)
	}
	f.exec(t, `UPDATE sync_state SET lease_until=now()-interval '1 second'`)
	next, err := f.s.acquire(ctx, f.month, true)
	if err != nil {
		t.Fatal(err)
	}
	defer f.s.release(next)
	if err = f.s.commit(ctx, old, nil, true); !errors.Is(err, syncconsent.ErrRevoked) {
		t.Fatal("old owner committed", err)
	}
	if f.count(t, `SELECT count(*) FROM sync_state WHERE watermark IS NOT NULL`) != 0 {
		t.Fatal("stale watermark")
	}
	f.s.release(old)
	if err = f.s.authorized(ctx, next); err != nil {
		t.Fatal("old release removed new lease", err)
	}
}

func TestAccountDeletionCancelsActiveProviderIOInPollOnlyWorker(t *testing.T) {
	f := setup(t)
	base := f.s.factory("")
	entered, stopped := make(chan struct{}), make(chan struct{})
	var once sync.Once
	f.s.factory = func(string) provider.Provider {
		return hookedProvider{Provider: base, history: func(ctx context.Context, _ string, _ provider.Query, _ provider.Conditional) (provider.Data, error) {
			once.Do(func() { close(entered) })
			<-ctx.Done()
			close(stopped)
			return provider.Data{}, ctx.Err()
		}}
	}
	if err := f.s.Schedule(t.Context()); err != nil {
		t.Fatal(err)
	}
	if err := f.s.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = f.s.Stop(ctx)
	})
	select {
	case <-entered:
	case <-time.After(5 * time.Second):
		t.Fatal("provider did not start")
	}
	tx, err := f.db.BeginTx(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err = tx.ExecContext(t.Context(), `SELECT generation FROM sync_consent WHERE account_id=$1 FOR UPDATE`, f.account); err != nil {
		t.Fatal(err)
	}
	if err = DeleteAccountJobs(t.Context(), tx, f.account); err != nil {
		t.Fatal(err)
	}
	if _, err = tx.ExecContext(t.Context(), `DELETE FROM account WHERE id=$1`, f.account); err != nil {
		t.Fatal(err)
	}
	if err = tx.Commit(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-stopped:
	case <-time.After(4 * time.Second):
		t.Fatal("account deletion did not cancel active provider I/O")
	}
	if got := f.count(t, `SELECT count(*) FROM energy_interval WHERE account_id=$1`, f.account); got != 0 {
		t.Fatal("late commit", got)
	}
	if got := f.count(t, `SELECT count(*) FROM river_job WHERE kind IN ('sync_increment','sync_backfill')`); got != 0 {
		t.Fatal("job reference retained", got)
	}
}
