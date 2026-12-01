// Package syncer imports consented native history. Queue arguments contain only
// database references; provider credentials and readings never enter River.
package syncer

import (
	"context"
	"database/sql"
	"errors"
	"io"
	"log/slog"
	"time"

	"github.com/LeonNonnast/ekd_board/internal/budget"
	"github.com/LeonNonnast/ekd_board/internal/credentials/stored"
	"github.com/LeonNonnast/ekd_board/internal/provider"
	"github.com/LeonNonnast/ekd_board/internal/syncconsent"
	"github.com/google/uuid"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverdatabasesql"
	"github.com/riverqueue/river/rivertype"
)

type Backfill struct {
	MonthID uuid.UUID `json:"monthId"`
}

func (Backfill) Kind() string { return "sync_backfill" }

type Increment struct {
	InstallationID uuid.UUID `json:"installationId"`
}

func (Increment) Kind() string { return "sync_increment" }

type dispatch struct{}

func (dispatch) Kind() string { return "sync_dispatch" }

type Service struct {
	db      *sql.DB
	cipher  *stored.Cipher
	factory func(string) provider.Provider
	budget  *budget.Store
	client  *river.Client[*sql.Tx]
	now     func() time.Time
}

func New(db *sql.DB, cipher *stored.Cipher, factory func(string) provider.Provider) (*Service, error) {
	if cipher == nil || factory == nil {
		return nil, errors.New("sync: missing credentials configuration")
	}
	s := &Service{db: db, cipher: cipher, factory: factory, budget: budget.New(db), now: time.Now}
	workers := river.NewWorkers()
	river.AddWorker(workers, &backfillWorker{s: s})
	river.AddWorker(workers, &incrementWorker{s: s})
	river.AddWorker(workers, &dispatchWorker{s: s})
	// River defaults can log job arguments and database errors. A discard logger
	// prevents private queue/database metadata from entering application logs.
	c, err := river.NewClient(riverdatabasesql.New(db), &river.Config{
		Workers: workers, PollOnly: true, Queues: map[string]river.QueueConfig{river.QueueDefault: {MaxWorkers: 2}},
		JobTimeout: 60 * time.Second, Logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
		PeriodicJobs: []*river.PeriodicJob{river.NewPeriodicJob(river.PeriodicInterval(time.Minute), func() (river.JobArgs, *river.InsertOpts) { return dispatch{}, nil }, &river.PeriodicJobOpts{RunOnStart: true})},
	})
	s.client = c
	return s, err
}
func (s *Service) Start(ctx context.Context) error { return s.client.Start(ctx) }
func (s *Service) Stop(ctx context.Context) error  { return s.client.StopAndCancel(ctx) }

type backfillWorker struct {
	river.WorkerDefaults[Backfill]
	s *Service
}

func (w *backfillWorker) Work(ctx context.Context, j *river.Job[Backfill]) error {
	return w.s.process(ctx, j.Args.MonthID, true)
}

type incrementWorker struct {
	river.WorkerDefaults[Increment]
	s *Service
}

func (w *incrementWorker) Work(ctx context.Context, j *river.Job[Increment]) error {
	return w.s.process(ctx, j.Args.InstallationID, false)
}

type dispatchWorker struct {
	river.WorkerDefaults[dispatch]
	s *Service
}

func (w *dispatchWorker) Work(ctx context.Context, _ *river.Job[dispatch]) error {
	return w.s.Schedule(ctx)
}

// Schedule repairs missed enqueue operations after a crash. Newest unfinished
// month wins; recurring increments have queue priority over historical imports.
func (s *Service) Schedule(ctx context.Context) error {
	rows, err := s.db.QueryContext(ctx, `SELECT c.account_id,c.generation,i.id FROM sync_consent c JOIN stored_credential k USING(account_id) JOIN installation i USING(account_id) WHERE c.revoked_at IS NULL AND c.terms->'installationIds' @> to_jsonb(i.id::text) ORDER BY c.account_id,i.id`)
	if err != nil {
		return err
	}
	type ref struct {
		account, installation uuid.UUID
		generation            int64
	}
	refs := []ref{}
	for rows.Next() {
		var r ref
		if err = rows.Scan(&r.account, &r.generation, &r.installation); err != nil {
			break
		}
		refs = append(refs, r)
	}
	scanErr := rows.Err()
	_ = rows.Close()
	if err != nil {
		return err
	}
	if scanErr != nil {
		return scanErr
	}
	loc, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		return err
	}
	now := s.now().In(loc)
	month := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, loc)
	for _, r := range refs {
		tx, e := s.db.BeginTx(ctx, nil)
		if e != nil {
			return e
		}
		e = func() error {
			defer func() { _ = tx.Rollback() }()
			if e := syncconsent.Fence(ctx, tx, r.account, r.generation); e != nil {
				return e
			}
			if _, e := tx.ExecContext(ctx, `INSERT INTO sync_state(account_id,installation_id,stream,generation) VALUES($1,$2,'history',$3) ON CONFLICT DO NOTHING`, r.account, r.installation, r.generation); e != nil {
				return e
			}
			// Twelve previous calendar months plus the current month. Provider nulls
			// remain null: this horizon is no claim of provider retention.
			for n := 0; n <= 12; n++ {
				start := month.AddDate(0, -n, 0).Format("2006-01-02")
				if _, e := tx.ExecContext(ctx, `INSERT INTO sync_month(id,account_id,installation_id,generation,month_start,next_day) VALUES($1,$2,$3,$4,$5,$5) ON CONFLICT DO NOTHING`, uuid.New(), r.account, r.installation, r.generation, start); e != nil {
					return e
				}
			}
			var due, increment bool
			if e := tx.QueryRowContext(ctx, `SELECT paused_reason IS NULL AND next_attempt_at<=now(),increment_due_at<=now() FROM sync_state WHERE account_id=$1 AND installation_id=$2 AND stream='history' AND generation=$3`, r.account, r.installation, r.generation).Scan(&due, &increment); e != nil {
				return e
			}
			if due {
				opts := &river.InsertOpts{Priority: 3, MaxAttempts: 4, UniqueOpts: river.UniqueOpts{ByArgs: true, ByState: []rivertype.JobState{rivertype.JobStateAvailable, rivertype.JobStatePending, rivertype.JobStateRunning, rivertype.JobStateRetryable, rivertype.JobStateScheduled}}}
				if increment {
					if _, e := s.client.InsertTx(ctx, tx, Increment{r.installation}, opts); e != nil {
						return e
					}
				}
				var id uuid.UUID
				e := tx.QueryRowContext(ctx, `SELECT id FROM sync_month WHERE account_id=$1 AND installation_id=$2 AND generation=$3 AND completed_at IS NULL AND next_day<$4::date ORDER BY month_start DESC LIMIT 1`, r.account, r.installation, r.generation, now.Format("2006-01-02")).Scan(&id)
				if e != nil && !errors.Is(e, sql.ErrNoRows) {
					return e
				}
				if e == nil {
					opts.Priority = 4
					if _, e = s.client.InsertTx(ctx, tx, Backfill{id}, opts); e != nil {
						return e
					}
				}
			}
			return tx.Commit()
		}()
		if e != nil && !errors.Is(e, syncconsent.ErrRevoked) {
			return e
		}
	}
	return syncconsent.PurgeDue(ctx, s.db)
}

type run struct {
	account, installation, external, owner uuid.UUID
	generation                             int64
	requests                               int
	day                                    time.Time
	month                                  uuid.UUID
}

var errLease = errors.New("sync: lease unavailable")

func (s *Service) acquire(ctx context.Context, id uuid.UUID, backfill bool) (run, error) {
	r := run{owner: uuid.New()}
	query := `SELECT i.account_id,i.id,i.external_uuid,c.generation FROM installation i JOIN sync_consent c USING(account_id) WHERE i.id=$1 AND c.revoked_at IS NULL`
	if backfill {
		query = `SELECT m.account_id,m.installation_id,i.external_uuid,m.generation FROM sync_month m JOIN installation i ON i.id=m.installation_id AND i.account_id=m.account_id JOIN sync_consent c ON c.account_id=m.account_id AND c.generation=m.generation WHERE m.id=$1 AND c.revoked_at IS NULL AND m.completed_at IS NULL`
		r.month = id
	}
	if err := s.db.QueryRowContext(ctx, query, id).Scan(&r.account, &r.installation, &r.external, &r.generation); err != nil {
		return r, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return r, err
	}
	defer func() { _ = tx.Rollback() }()
	if err = syncconsent.Fence(ctx, tx, r.account, r.generation); err != nil {
		return r, err
	}
	result, err := tx.ExecContext(ctx, `UPDATE sync_state SET lease_owner=$4,lease_until=now()+interval '75 seconds' WHERE account_id=$1 AND installation_id=$2 AND generation=$3 AND stream='history' AND paused_reason IS NULL AND next_attempt_at<=now() AND (lease_until IS NULL OR lease_until<now())`, r.account, r.installation, r.generation, r.owner)
	if err != nil {
		return r, err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return r, err
	}
	if n != 1 {
		return r, errLease
	}
	loc, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		return r, err
	}
	now := s.now().In(loc)
	r.day = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	if backfill {
		var date string
		if err = tx.QueryRowContext(ctx, `SELECT next_day::text FROM sync_month WHERE id=$1 AND account_id=$2 AND generation=$3`, id, r.account, r.generation).Scan(&date); err != nil {
			return r, err
		}
		r.day, err = time.ParseInLocation("2006-01-02", date, loc)
		if err != nil {
			return r, err
		}
		if !r.day.Before(time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)) {
			return r, sql.ErrNoRows
		}
	}
	return r, tx.Commit()
}
func (s *Service) release(r run) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	// Keep the same consent -> state lock order as revoke and commit.
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return
	}
	defer func() { _ = tx.Rollback() }()
	if syncconsent.Fence(ctx, tx, r.account, r.generation) != nil {
		return
	}
	_, err = tx.ExecContext(ctx, `UPDATE sync_state SET lease_owner=NULL,lease_until=NULL WHERE account_id=$1 AND installation_id=$2 AND generation=$3 AND lease_owner=$4 AND EXISTS(SELECT 1 FROM sync_consent c WHERE c.account_id=$1 AND c.generation=$3 AND c.revoked_at IS NULL)`, r.account, r.installation, r.generation, r.owner)
	if err == nil {
		_ = tx.Commit()
	}
}
func (s *Service) authorized(ctx context.Context, r run) error {
	var ok bool
	err := s.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM sync_consent c JOIN sync_state st USING(account_id) WHERE c.account_id=$1 AND c.generation=$3 AND c.revoked_at IS NULL AND c.terms->'installationIds' @> to_jsonb($2::uuid::text) AND st.installation_id=$2 AND st.stream='history' AND st.generation=$3 AND st.lease_owner=$4 AND st.lease_until>now() AND st.paused_reason IS NULL)`, r.account, r.installation, r.generation, r.owner).Scan(&ok)
	if err != nil {
		return err
	}
	if !ok {
		return syncconsent.ErrRevoked
	}
	return nil
}
func (s *Service) call(ctx context.Context, r *run, fn func() error) error {
	if err := s.authorized(ctx, *r); err != nil {
		return err
	}
	reservation, err := s.budget.Reserve(ctx, r.account.String(), budget.Backfill)
	if err != nil {
		return err
	}
	if !reservation.OK {
		return &provider.Error{Class: provider.RateLimited, RetryAt: reservation.WaitUntil}
	}
	r.requests++
	err = fn()
	var pe *provider.Error
	if errors.As(err, &pe) && pe.Class == provider.RateLimited {
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
		defer cancel()
		until, e := s.budget.Block429(cleanup, r.account.String(), pe.RetryAt)
		if e != nil {
			return e
		}
		return &provider.Error{Class: provider.RateLimited, RetryAt: until}
	}
	if err != nil {
		return err
	}
	return s.budget.Complete(ctx, r.account.String(), reservation)
}
func (s *Service) process(ctx context.Context, id uuid.UUID, backfill bool) error {
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	r, err := s.acquire(ctx, id, backfill)
	if errors.Is(err, sql.ErrNoRows) || errors.Is(err, syncconsent.ErrRevoked) {
		return nil
	}
	if errors.Is(err, errLease) {
		return river.JobSnooze(time.Minute)
	}
	if err != nil {
		return errors.New("sync: acquisition failed")
	}
	defer s.release(r)
	// Poll-only River clients do not listen for cancellation notifications.
	// While a job is active, a bounded DB check also cancels provider I/O after
	// deletion/revocation in another process. Commit fencing remains mandatory.
	monitored := r
	stopped := make(chan struct{})
	go func() {
		defer close(stopped)
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				check, done := context.WithTimeout(ctx, 2*time.Second)
				err := s.authorized(check, monitored)
				done()
				if err != nil {
					cancel()
					return
				}
			}
		}
	}()
	defer func() { cancel(); <-stopped }()

	var envelope stored.Envelope
	err = s.db.QueryRowContext(ctx, `SELECT ciphertext,nonce,key_version FROM stored_credential WHERE account_id=$1`, r.account).Scan(&envelope.Ciphertext, &envelope.Nonce, &envelope.KeyVersion)
	if err != nil {
		return s.handle(ctx, r, stored.ErrUnavailable)
	}
	key, err := s.cipher.Open(r.account, envelope)
	if err != nil {
		return s.handle(ctx, r, err)
	}
	defer clear(key)
	p := s.factory(string(key))
	var scope provider.Installations
	err = s.call(ctx, &r, func() error { var e error; scope, e = p.ListInstallations(ctx, provider.Conditional{}); return e })
	if err != nil {
		return s.handle(ctx, r, err)
	}
	found := false
	for _, i := range scope.Items {
		if i.ID == r.external.String() {
			found = true
		}
	}
	if !found || scope.NotModified {
		return s.handle(ctx, r, &provider.Error{Class: provider.NotFound})
	}
	// NOW provides device evidence. A null device value is never absence evidence.
	var inventory provider.Data
	err = s.call(ctx, &r, func() error {
		var e error
		inventory, e = p.Now(ctx, r.external.String(), provider.Conditional{})
		return e
	})
	if err != nil {
		return s.handle(ctx, r, err)
	}
	scopes := []provider.Scope{provider.Common}
	devices, battery := false, false
	for _, ch := range inventory.AvailableChannels {
		if ch == provider.Wallbox || ch == provider.HeatPump || ch == provider.HeatingRod {
			devices = true
		}
		if ch == provider.BatterySOC {
			battery = true
		}
	}
	for _, series := range inventory.Series {
		for _, v := range series.Samples {
			if v.Value != nil && v.Quality == provider.Complete {
				switch series.Channel {
				case provider.BatterySOC:
					battery = true
				case provider.Wallbox, provider.HeatPump, provider.HeatingRod:
					devices = true
				}
			}
		}
	}
	if devices {
		scopes = append(scopes, provider.Consumption)
	}
	if battery {
		scopes = append(scopes, provider.SOC)
	}
	data := []provider.Data{}
	// Full local day overlaps the advertised two hours, including midnight. The
	// previous day is refreshed by increment too, closing yesterday's buckets.
	days := []time.Time{r.day}
	if !backfill {
		days = []time.Time{r.day.AddDate(0, 0, -1), r.day}
	}
	for _, day := range days {
		for _, scope := range scopes {
			q := provider.Query{Kind: provider.Work, Scope: scope, Period: provider.Day, LocalDate: day.Format("2006-01-02"), Resolution: "60m"}
			if scope == provider.SOC {
				q.Resolution = "15m"
			}
			var d provider.Data
			err = s.call(ctx, &r, func() error {
				var e error
				d, e = p.History(ctx, r.external.String(), q, provider.Conditional{})
				return e
			})
			if err != nil {
				return s.handle(ctx, r, err)
			}
			if d.NotModified {
				return s.handle(ctx, r, &provider.Error{Class: provider.Unavailable})
			}
			data = append(data, d)
		}
	}
	if err = s.commit(ctx, r, data, backfill); err != nil {
		if errors.Is(err, syncconsent.ErrRevoked) {
			return nil
		}
		return errors.New("sync: commit failed")
	}
	if backfill {
		return river.JobSnooze(time.Second)
	}
	return nil
}
func (s *Service) handle(ctx context.Context, r run, err error) error {
	if errors.Is(err, syncconsent.ErrRevoked) {
		return nil
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	reason := ""
	until := time.Time{}
	var pe *provider.Error
	if errors.As(err, &pe) {
		switch pe.Class {
		case provider.KeyInvalid, provider.Unauthorized, provider.Forbidden:
			reason = "key_invalid"
		case provider.NotFound:
			reason = "scope_revoked"
		case provider.RateLimited:
			until = pe.RetryAt
		case provider.BadRequest, provider.NotImplemented:
			reason = "provider_unavailable"
		}
	}
	if errors.Is(err, stored.ErrUnavailable) {
		reason = "key_invalid"
	}
	tx, e := s.db.BeginTx(ctx, nil)
	if e != nil {
		return errors.New("sync: status failed")
	}
	defer func() { _ = tx.Rollback() }()
	if e = syncconsent.Fence(ctx, tx, r.account, r.generation); e != nil {
		if errors.Is(e, syncconsent.ErrRevoked) {
			return nil
		}
		return errors.New("sync: status fence failed")
	}
	if until.IsZero() {
		var failures int
		if e = tx.QueryRowContext(ctx, `SELECT failure_count FROM sync_state WHERE account_id=$1 AND installation_id=$2 AND generation=$3 AND stream='history'`, r.account, r.installation, r.generation).Scan(&failures); e != nil {
			return errors.New("sync: retry state failed")
		}
		until = s.now().Add(min(time.Hour, time.Minute*time.Duration(1<<min(failures, 6))))
	}
	// Invalid credentials pause every installation using that credential.
	_, e = tx.ExecContext(ctx, `UPDATE sync_state SET paused_reason=NULLIF($4,''),next_attempt_at=$5,failure_count=LEAST(failure_count+1,30) WHERE account_id=$1 AND generation=$3 AND stream='history' AND (installation_id=$2 OR $4='key_invalid')`, r.account, r.installation, r.generation, reason, until)
	if e != nil {
		return errors.New("sync: status failed")
	}
	if e = tx.Commit(); e != nil {
		return errors.New("sync: status commit failed")
	}
	if reason != "" {
		return nil
	}
	return river.JobSnooze(max(time.Second, time.Until(until)))
}
