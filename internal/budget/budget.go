// Package budget coordinates every upstream attempt across keys, tabs and workers.
// It stores only account UUIDs, attempt counters and pause timestamps.
package budget

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"math/big"
	"sort"
	"sync/atomic"
	"time"

	budgetsql "github.com/LeonNonnast/ekd_board/internal/budget/gen"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
)

const Bucket = 15 * time.Minute

type Priority uint8

const (
	Login Priority = iota
	Live
	History
	Backfill
)

func (p Priority) limit() int64 {
	switch p {
	case Login:
		return 50
	case Live:
		return 48
	case History:
		return 46
	default:
		return 44
	}
}

type Reservation struct {
	OK        bool
	WaitUntil time.Time
	Probe     bool
	Revision  int64
}

// Status is safe to map to the existing API retryAfterSeconds contract.
type Status struct {
	Throttled         bool  `json:"throttled"`
	RetryAfterSeconds int64 `json:"retryAfterSeconds"`
}

func (r Reservation) Status(now time.Time) Status {
	seconds := int64(math.Ceil(r.WaitUntil.Sub(now).Seconds()))
	if seconds < 0 {
		seconds = 0
	}
	return Status{Throttled: !r.OK, RetryAfterSeconds: seconds}
}

type Store struct {
	db               *sql.DB
	now              func() time.Time
	pauseWriteFailed atomic.Bool
}

func New(db *sql.DB) *Store        { return &Store{db: db, now: time.Now} }
func bucket(t time.Time) time.Time { return t.UTC().Truncate(Bucket) }
func accountID(account string) (uuid.UUID, error) {
	id, err := uuid.Parse(account)
	if err != nil || id == uuid.Nil {
		return uuid.Nil, errors.New("budget: invalid account")
	}
	return id, nil
}
func (s *Store) transaction(ctx context.Context, account string, fn func(*budgetsql.Queries, uuid.UUID) error) error {
	id, err := accountID(account)
	if err != nil {
		return err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("budget begin: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	q := budgetsql.New(tx)
	if err = q.EnsureAccount(ctx, id); err != nil {
		return fmt.Errorf("budget account: %w", err)
	}
	if err = fn(q, id); err != nil {
		return fmt.Errorf("budget transaction: %w", err)
	}
	if err = tx.Commit(); err != nil {
		return fmt.Errorf("budget commit: %w", err)
	}
	return nil
}

// Reserve commits before I/O. A refusal spends nothing; attempts are never refunded.
// Lower priorities leave capacity for interactive work; no request queue or polling
// goroutine is created. Callers reschedule at WaitUntil and reserve again.
func (s *Store) Reserve(ctx context.Context, account string, priority Priority) (Reservation, error) {
	if s.pauseWriteFailed.Load() {
		return Reservation{}, errors.New("budget: pause persistence failed; recovery required")
	}
	if priority > Backfill {
		return Reservation{}, errors.New("budget: invalid priority")
	}
	var r Reservation
	err := s.transaction(ctx, account, func(q *budgetsql.Queries, id uuid.UUID) error {
		state, err := q.LockAccount(ctx, id)
		if err != nil {
			return err
		}
		if s.pauseWriteFailed.Load() {
			return errors.New("budget: pause persistence failed; recovery required")
		}
		// Read the clock after the lock: a waiter may have crossed a bucket boundary.
		now := s.now().UTC()
		start := bucket(now)
		recovery, err := q.RecoveryUntil(ctx)
		if err != nil {
			return err
		}
		wait := recovery
		if state.BlockedUntil.After(wait) {
			wait = state.BlockedUntil
		}
		if state.ProbeUntil.After(wait) {
			wait = state.ProbeUntil
		}
		if wait.After(now) {
			r.WaitUntil = wait
			return nil
		}
		rows, err := q.Buckets(ctx, budgetsql.BucketsParams{AccountID: id, BucketStart: start.Add(-3 * Bucket)})
		if err != nil {
			return err
		}
		var used int64
		for _, row := range rows {
			used += row.Used
		}
		if used >= priority.limit() {
			for _, row := range rows {
				used -= row.Used
				if used < priority.limit() {
					r.WaitUntil = row.BucketStart.Add(4 * Bucket)
					break
				}
			}
			return nil
		}
		if err = q.Prune(ctx, budgetsql.PruneParams{AccountID: id, BucketStart: start.Add(-3 * Bucket)}); err != nil {
			return err
		}
		if err = q.AddUsage(ctx, budgetsql.AddUsageParams{AccountID: id, BucketStart: start, Used: 1}); err != nil {
			return err
		}
		r = Reservation{OK: true, Revision: state.Revision, Probe: state.BlockedUntil.After(time.Unix(0, 0))}
		if r.Probe {
			r.Revision, err = q.StartProbe(ctx, budgetsql.StartProbeParams{AccountID: id, ProbeUntil: now.Add(30 * time.Second)})
			return err
		}
		return nil
	})
	return r, err
}

// Block429 persists the later of the next boundary+jitter and upstream Retry-After.
func (s *Store) Block429(ctx context.Context, account string, retryAt time.Time) (time.Time, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(15))
	if err != nil {
		return time.Time{}, errors.New("budget: jitter unavailable")
	}
	until := bucket(s.now()).Add(Bucket + time.Duration(n.Int64()+1)*time.Second)
	if retryAt.After(until) {
		until = retryAt
	}
	err = s.transaction(ctx, account, func(q *budgetsql.Queries, id uuid.UUID) error {
		if _, err := q.LockAccount(ctx, id); err != nil {
			return err
		}
		var err error
		until, err = q.Block(ctx, budgetsql.BlockParams{AccountID: id, Column2: until})
		return err
	})
	// Account deletion deliberately removes the target of an in-flight 429.
	// Its specific FK rejection is terminal for that account, not a failure
	// to persist a pause for any remaining account. Other errors stay closed.
	var pg *pgconn.PgError
	deleted := errors.As(err, &pg) && pg.Code == "23503" && pg.ConstraintName == "budget_account_fk"
	if err != nil && !deleted {
		s.pauseWriteFailed.Store(true)
	}
	return until, err
}

// Complete releases a successful probe only if no newer 429 superseded it.
func (s *Store) Complete(ctx context.Context, account string, r Reservation) error {
	if !r.Probe {
		return nil
	}
	id, err := accountID(account)
	if err != nil {
		return err
	}
	return budgetsql.New(s.db).CompleteProbe(ctx, budgetsql.CompleteProbeParams{AccountID: id, Revision: r.Revision})
}

// Charge atomically transfers pre-resolution attempts, without capping at 50.
// All affected accounts are locked in UUID order; repeated account IDs are ignored.
func (s *Store) Charge(ctx context.Context, accounts []string, attempts map[time.Time]int64) error {
	ids := make([]uuid.UUID, 0, len(accounts))
	seen := map[uuid.UUID]bool{}
	for _, account := range accounts {
		id, err := accountID(account)
		if err != nil {
			return err
		}
		if !seen[id] {
			ids = append(ids, id)
			seen[id] = true
		}
	}
	if len(ids) == 0 {
		return errors.New("budget: missing accounts")
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i].String() < ids[j].String() })
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	q := budgetsql.New(tx)
	for _, id := range ids {
		if err = q.EnsureAccount(ctx, id); err != nil {
			return err
		}
		if _, err = q.LockAccount(ctx, id); err != nil {
			return err
		}
		for start, count := range attempts {
			if count < 0 || !start.Equal(bucket(start)) {
				return errors.New("budget: invalid charge")
			}
			if err = q.AddUsage(ctx, budgetsql.AddUsageParams{AccountID: id, BucketStart: start, Used: count}); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}

// Status reports a persisted upstream pause or exhausted account budget without
// consuming an attempt. The account must come from an authorized server session.
func (s *Store) Status(ctx context.Context, account string) (Status, error) {
	r := Reservation{OK: true}
	err := s.transaction(ctx, account, func(q *budgetsql.Queries, id uuid.UUID) error {
		state, err := q.LockAccount(ctx, id)
		if err != nil {
			return err
		}
		if s.pauseWriteFailed.Load() {
			return errors.New("budget: pause persistence failed; recovery required")
		}
		now := s.now()
		until, err := q.RecoveryUntil(ctx)
		if err != nil {
			return err
		}
		if state.BlockedUntil.After(until) {
			until = state.BlockedUntil
		}
		if state.ProbeUntil.After(until) {
			until = state.ProbeUntil
		}
		if until.After(now) {
			r = Reservation{WaitUntil: until}
			return nil
		}
		rows, err := q.Buckets(ctx, budgetsql.BucketsParams{AccountID: id, BucketStart: bucket(now).Add(-3 * Bucket)})
		if err != nil {
			return err
		}
		var used int64
		for _, row := range rows {
			used += row.Used
		}
		if used >= 50 {
			for _, row := range rows {
				used -= row.Used
				if used < 50 {
					r = Reservation{WaitUntil: row.BucketStart.Add(4 * Bucket)}
					break
				}
			}
		}
		return nil
	})
	return r.Status(s.now()), err
}
