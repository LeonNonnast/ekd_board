package budget

import (
	"context"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/LeonNonnast/ekd_board/internal/db"
	"github.com/google/uuid"
)

func TestPrelogin(t *testing.T) {
	ctx := context.Background()
	p, err := NewPrelogin()
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 11, 30, 10, 1, 0, 0, time.UTC)
	p.now = func() time.Time { return now }
	var accepted atomic.Int32
	var wg sync.WaitGroup
	for range 100 {
		wg.Go(func() {
			r, e := p.Reserve(ctx, "synthetic-test-credential")
			if e != nil {
				t.Error(e)
			}
			if r.OK {
				accepted.Add(1)
			}
		})
	}
	wg.Wait()
	if accepted.Load() != 50 {
		t.Fatalf("accepted %d, want 50", accepted.Load())
	}
	r, _ := p.Reserve(ctx, "synthetic-test-credential")
	if r.OK || !r.WaitUntil.Equal(bucket(now).Add(time.Hour)) {
		t.Fatalf("51st: %+v", r)
	}
	other, _ := NewPrelogin()
	if p.fingerprint("synthetic") == other.fingerprint("synthetic") {
		t.Fatal("fingerprint must be process-secret bound")
	}
	p.capacity = 1
	r, _ = p.Reserve(ctx, "another-synthetic")
	if r.OK {
		t.Fatal("full table accepted a new key")
	}
	now = now.Add(time.Hour)
	r, _ = p.Reserve(ctx, "another-synthetic")
	if !r.OK || len(p.entries) != 1 {
		t.Fatal("TTL did not release capacity")
	}
}
func TestReservationStatus(t *testing.T) {
	now := time.Now()
	s := (Reservation{WaitUntil: now.Add(1100 * time.Millisecond)}).Status(now)
	if !s.Throttled || s.RetryAfterSeconds != 2 {
		t.Fatal(s)
	}
}
func TestPostgresBudget(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("run make postgres-test")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	database, err := db.Open(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = database.Close() }()
	now := bucket(time.Now().Add(24 * time.Hour)).Add(time.Minute)
	s := New(database)
	s.now = func() time.Time { return now }
	reserve := func(account string, p Priority) Reservation {
		t.Helper()
		r, e := s.Reserve(ctx, account, p)
		if e != nil {
			t.Fatal(e)
		}
		return r
	}
	var createdAccounts []string
	defer func() {
		for _, id := range createdAccounts {
			_, _ = database.ExecContext(context.Background(), "DELETE FROM account WHERE id=$1", id)
		}
	}()
	newAccount := func() string {
		t.Helper()
		id := uuid.NewString()
		if _, e := database.ExecContext(ctx, "INSERT INTO account(id) VALUES($1)", id); e != nil {
			t.Fatal(e)
		}
		createdAccounts = append(createdAccounts, id)
		return id
	}
	t.Run("parallel exact bound and restart", func(t *testing.T) {
		account := newAccount()
		var accepted atomic.Int32
		var wg sync.WaitGroup
		for range 100 {
			wg.Go(func() {
				r, e := s.Reserve(ctx, account, Login)
				if e != nil {
					t.Error(e)
				}
				if r.OK {
					accepted.Add(1)
				}
			})
		}
		wg.Wait()
		if accepted.Load() != 50 {
			t.Fatalf("accepted %d", accepted.Load())
		}
		restarted := New(database)
		restarted.now = s.now
		r, e := restarted.Reserve(ctx, account, Login)
		if e != nil || r.OK || !r.WaitUntil.Equal(bucket(now).Add(time.Hour)) {
			t.Fatalf("restart: %+v %v", r, e)
		}
		status, e := restarted.Status(ctx, account)
		if e != nil || !status.Throttled || status.RetryAfterSeconds != 3540 {
			t.Fatalf("status: %+v %v", status, e)
		}
	})
	t.Run("priority capacity", func(t *testing.T) {
		account := newAccount()
		for range 44 {
			if !reserve(account, Backfill).OK {
				t.Fatal("early backfill refusal")
			}
		}
		if reserve(account, Backfill).OK {
			t.Fatal("backfill consumed interactive reserve")
		}
		for _, p := range []Priority{History, History, Live, Live, Login, Login} {
			if !reserve(account, p).OK {
				t.Fatalf("priority %d denied", p)
			}
		}
		if reserve(account, Login).OK {
			t.Fatal("51st accepted")
		}
	})
	t.Run("four buckets exact boundary", func(t *testing.T) {
		account := newAccount()
		saved := now
		defer func() { now = saved }()
		initial := bucket(now)
		if e := s.Charge(ctx, []string{account}, map[time.Time]int64{initial.Add(-3 * Bucket): 20, initial.Add(-2 * Bucket): 10, initial.Add(-Bucket): 10, initial: 10}); e != nil {
			t.Fatal(e)
		}
		r := reserve(account, Login)
		if r.OK || !r.WaitUntil.Equal(initial.Add(Bucket)) {
			t.Fatal(r)
		}
		now = initial.Add(Bucket)
		if !reserve(account, Login).OK {
			t.Fatal("oldest bucket did not expire")
		}
	})
	t.Run("429 persisted pause and single recovery probe", func(t *testing.T) {
		account := newAccount()
		saved := now
		defer func() { now = saved }()
		until, e := s.Block429(ctx, account, time.Time{})
		if e != nil {
			t.Fatal(e)
		}
		boundary := bucket(now).Add(Bucket)
		if until.Before(boundary.Add(time.Second)) || until.After(boundary.Add(15*time.Second)) {
			t.Fatal(until)
		}
		if reserve(account, Login).OK {
			t.Fatal("429 ignored")
		}
		later := until.Add(time.Hour)
		until, e = s.Block429(ctx, account, later)
		if e != nil || !until.Equal(later) {
			t.Fatalf("Retry-After: %v %v", until, e)
		}
		restarted := New(database)
		restarted.now = s.now
		status, e := restarted.Status(ctx, account)
		if e != nil || !status.Throttled {
			t.Fatal(status, e)
		}
		now = until
		var accepted atomic.Int32
		var wg sync.WaitGroup
		var probe Reservation
		var mu sync.Mutex
		for range 20 {
			wg.Go(func() {
				r, e := restarted.Reserve(ctx, account, Login)
				if e != nil {
					t.Error(e)
				}
				if r.OK {
					accepted.Add(1)
					mu.Lock()
					probe = r
					mu.Unlock()
				}
			})
		}
		wg.Wait()
		if accepted.Load() != 1 || !probe.Probe {
			t.Fatal("recovery did not serialize", accepted.Load(), probe)
		}
		if _, e = s.Block429(ctx, account, time.Time{}); e != nil {
			t.Fatal(e)
		}
		if e = s.Complete(ctx, account, probe); e != nil {
			t.Fatal(e)
		}
		if reserve(account, Login).OK {
			t.Fatal("old completion cleared newer 429")
		}
	})
	t.Run("prelogin reconciliation over limit exactly once", func(t *testing.T) {
		account := newAccount()
		p, _ := NewPrelogin()
		p.now = s.now
		for _, key := range []string{"synthetic-a", "synthetic-b"} {
			for range 30 {
				if r, e := p.Reserve(ctx, key); e != nil || !r.OK {
					t.Fatal(r, e)
				}
			}
		}
		for _, key := range []string{"synthetic-a", "synthetic-b", "synthetic-a"} {
			if e := p.Reconcile(ctx, key, []string{account}, s); e != nil {
				t.Fatal(e)
			}
		}
		var used int
		if e := database.QueryRowContext(ctx, "SELECT sum(used) FROM provider_budget WHERE account_id=$1", account).Scan(&used); e != nil {
			t.Fatal(e)
		}
		if used != 60 || reserve(account, Login).OK {
			t.Fatalf("charged %d, want uncapped 60", used)
		}
	})
	t.Run("fresh database guard", func(t *testing.T) {
		s := New(database)
		var recovery time.Time
		if e := database.QueryRowContext(ctx, "SELECT recovery_until FROM provider_budget_guard WHERE singleton").Scan(&recovery); e != nil {
			t.Fatal(e)
		}
		s.now = func() time.Time { return recovery.Add(-time.Minute) }
		r, e := s.Reserve(ctx, newAccount(), Login)
		if e != nil || r.OK {
			t.Fatalf("empty counters allowed immediate I/O: %+v %v", r, e)
		}
	})
}

func TestPauseWriteFailureIsFailClosed(t *testing.T) {
	s := New(nil)
	s.pauseWriteFailed.Store(true)
	if r, err := s.Reserve(context.Background(), uuid.NewString(), Login); err == nil || r.OK {
		t.Fatal("failed pause persistence permitted further I/O")
	}
}

func TestPrelogin429Pause(t *testing.T) {
	p, err := NewPrelogin()
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	p.now = func() time.Time { return now }
	r, err := p.Reserve(t.Context(), "synthetic-pause")
	if err != nil || !r.OK {
		t.Fatal(err)
	}
	until, err := p.Block429("synthetic-pause", now.Add(time.Hour/2))
	if err != nil || until.Before(now.Add(time.Hour/2)) {
		t.Fatal(until, err)
	}
	r, err = p.Reserve(t.Context(), "synthetic-pause")
	if err != nil || r.OK || !r.WaitUntil.Equal(until) {
		t.Fatal(r, err)
	}
	now = until
	r, err = p.Reserve(t.Context(), "synthetic-pause")
	if err != nil || !r.OK {
		t.Fatal("pause did not expire", r, err)
	}
}
