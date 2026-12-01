package syncer

import (
	"context"
	"database/sql"
	"errors"
	"sort"
	"time"

	"github.com/LeonNonnast/ekd_board/internal/provider"
	"github.com/LeonNonnast/ekd_board/internal/syncconsent"
	"github.com/google/uuid"
)

func (s *Service) commit(ctx context.Context, r run, data []provider.Data, backfill bool) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err = syncconsent.Fence(ctx, tx, r.account, r.generation); err != nil {
		return err
	}
	var owner uuid.NullUUID
	var expires sql.NullTime
	var paused sql.NullString
	if err = tx.QueryRowContext(ctx, `SELECT lease_owner,lease_until,paused_reason FROM sync_state WHERE account_id=$1 AND installation_id=$2 AND generation=$3 AND stream='history' FOR UPDATE`, r.account, r.installation, r.generation).Scan(&owner, &expires, &paused); err != nil {
		return err
	}
	if !owner.Valid || owner.UUID != r.owner || !expires.Valid || !expires.Time.After(s.now()) || paused.Valid {
		return syncconsent.ErrRevoked
	}
	from := r.day
	if !backfill {
		from = from.AddDate(0, 0, -1)
	}
	end := r.day.AddDate(0, 0, 1)
	// Each successful attempt replaces the fetched local days, including channels
	// that disappeared or became unavailable. Missing is never an old known value.
	for _, query := range []string{
		`DELETE FROM energy_interval WHERE account_id=$1 AND installation_id=$2 AND start_utc<$4 AND end_utc>$3`,
		`DELETE FROM measurement WHERE account_id=$1 AND installation_id=$2 AND timestamp_utc>=$3 AND timestamp_utc<$4`,
	} {
		if _, err = tx.ExecContext(ctx, query, r.account, r.installation, from, end); err != nil {
			return err
		}
	}
	for _, d := range data {
		for _, series := range d.Series {
			if series.Unit != provider.WattHour && series.Unit != provider.Percent {
				return errors.New("sync: invalid unit")
			}
			for _, v := range series.Samples {
				if v.From.Before(from) || !v.From.Before(end) || v.To.After(end) || !v.To.After(v.From) {
					continue
				}
				quality := v.Quality
				value := v.Value
				if series.Quality == provider.Invalid {
					quality = provider.Invalid
				}
				if v.Derived {
					quality = provider.UnavailableQuality
					value = nil
				}
				if provider.ValueQuality(value, series.Unit) == provider.Invalid {
					quality = provider.Invalid
					value = nil
				}
				if value == nil && quality != provider.Invalid {
					quality = provider.UnavailableQuality
				}
				if series.Channel == provider.BatterySOC {
					_, err = tx.ExecContext(ctx, `INSERT INTO measurement(account_id,installation_id,channel,timestamp_utc,value,unit,quality,consent_generation,source_ref,fetched_at,interval_end_utc) VALUES($1,$2,'battery_soc',$3,$4,'%',$5,$6,'ekd:stateOfCharge',$7,$8) ON CONFLICT(account_id,installation_id,channel,timestamp_utc) DO UPDATE SET value=excluded.value,quality=excluded.quality,consent_generation=excluded.consent_generation,fetched_at=excluded.fetched_at,interval_end_utc=excluded.interval_end_utc`, r.account, r.installation, v.From, value, quality, r.generation, d.FetchedAt, v.To)
				} else {
					_, err = tx.ExecContext(ctx, `INSERT INTO energy_interval(account_id,installation_id,channel,start_utc,end_utc,energy_wh,quality,consent_generation,source_ref,fetched_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8,'ekd:work',$9) ON CONFLICT(account_id,installation_id,channel,start_utc,end_utc) DO UPDATE SET energy_wh=excluded.energy_wh,quality=excluded.quality,consent_generation=excluded.consent_generation,fetched_at=excluded.fetched_at`, r.account, r.installation, series.Channel, v.From, v.To, value, quality, r.generation, d.FetchedAt)
				}
				if err != nil {
					return err
				}
			}
		}
	}
	if backfill {
		if _, err = tx.ExecContext(ctx, `UPDATE sync_month SET next_day=$4,completed_at=CASE WHEN $4::date>=month_start+interval '1 month' THEN now() END WHERE id=$1 AND account_id=$2 AND generation=$3`, r.month, r.account, r.generation, end.Format("2006-01-02")); err != nil {
			return err
		}
	}
	_, err = tx.ExecContext(ctx, `UPDATE sync_state SET failure_count=0,completed_requests=completed_requests+$6,last_success_at=now(),watermark=GREATEST(watermark,$4),increment_due_at=CASE WHEN $5 THEN increment_due_at ELSE now()+interval '1 hour' END,imported_days=imported_days+CASE WHEN $5 THEN 1 ELSE 0 END,requests_per_day=CASE WHEN $5 THEN $6 ELSE requests_per_day END WHERE account_id=$1 AND installation_id=$2 AND generation=$3 AND stream='history'`, r.account, r.installation, r.generation, end.UTC(), backfill, r.requests)
	if err != nil {
		return err
	}
	return tx.Commit()
}

// Read requires the caller to validate current session and installation scope.
// Without active consent it uses LIVE; retained data is not used after disabling Sync.
// Work data uses native intervals. Power cannot be reconstructed from energy.
func Read(ctx context.Context, db *sql.DB, account, installation uuid.UUID, q provider.Query, now time.Time, live func(context.Context, provider.Query) (provider.Data, error)) (provider.Data, error) {
	if q.Kind != provider.Work {
		return live(ctx, q)
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return provider.Data{}, err
	}
	defer func() { _ = tx.Rollback() }()
	var generation int64
	err = tx.QueryRowContext(ctx, `SELECT generation FROM sync_consent WHERE account_id=$1 AND revoked_at IS NULL AND terms->'installationIds' @> to_jsonb($2::text) FOR SHARE`, account, installation).Scan(&generation)
	if errors.Is(err, sql.ErrNoRows) {
		_ = tx.Rollback()
		return live(ctx, q)
	}
	if err != nil {
		return provider.Data{}, err
	}
	from, to, err := provider.Bounds(q)
	if err != nil {
		return provider.Data{}, err
	}
	loc, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		return provider.Data{}, err
	}
	local := now.In(loc)
	today := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, loc).UTC()
	if !from.Before(today) {
		_ = tx.Rollback()
		if from.After(today) {
			return provider.Data{}, nil
		}
		q.Period = provider.Day
		q.LocalDate = local.Format("2006-01-02")
		return live(ctx, q)
	}
	dbEnd := minTime(to, today)
	result := provider.Data{}
	byChannel := map[provider.Channel]*provider.Series{}
	query := `SELECT channel,start_utc,end_utc,energy_wh,quality,fetched_at FROM energy_interval WHERE account_id=$1 AND installation_id=$2 AND start_utc >= $3 AND end_utc <= $4 ORDER BY channel,start_utc`
	if q.Scope == provider.SOC {
		query = `SELECT channel,timestamp_utc,COALESCE(interval_end_utc,timestamp_utc),value,quality,fetched_at FROM measurement WHERE account_id=$1 AND installation_id=$2 AND timestamp_utc >= $3 AND timestamp_utc < $4 ORDER BY channel,timestamp_utc`
	}
	rows, err := tx.QueryContext(ctx, query, account, installation, from, dbEnd)
	if err != nil {
		return result, err
	}
	for rows.Next() {
		var ch provider.Channel
		var sample provider.Sample
		var fetched time.Time
		if err = rows.Scan(&ch, &sample.From, &sample.To, &sample.Value, &sample.Quality, &fetched); err != nil {
			break
		}
		sample.From = sample.From.UTC()
		sample.To = sample.To.UTC()
		fetched = fetched.UTC()
		device := ch == provider.Wallbox || ch == provider.HeatPump || ch == provider.HeatingRod
		if (q.Scope == provider.Common && device) || (q.Scope == provider.Consumption && !device) {
			continue
		}
		series := byChannel[ch]
		if series == nil {
			series = &provider.Series{Channel: ch, Unit: provider.WattHour}
			byChannel[ch] = series
		}
		if ch == provider.BatterySOC {
			series.Unit = provider.Percent
			if !sample.To.After(sample.From) || sample.To.After(dbEnd) {
				continue
			}
		}
		series.Samples = append(series.Samples, sample)
		if result.FetchedAt.IsZero() || fetched.Before(result.FetchedAt) {
			result.FetchedAt = fetched
		}
	}
	scanErr := rows.Err()
	_ = rows.Close()
	if err != nil {
		return result, err
	}
	if scanErr != nil {
		return result, scanErr
	}
	if err = tx.Commit(); err != nil {
		return result, err
	}
	if to.After(today) {
		day := q
		day.Period = provider.Day
		day.LocalDate = local.Format("2006-01-02")
		current, e := live(ctx, day)
		if e != nil {
			return result, e
		}
		for _, series := range current.Series {
			target := byChannel[series.Channel]
			if target == nil {
				target = &provider.Series{Channel: series.Channel, Unit: series.Unit}
				byChannel[series.Channel] = target
			}
			target.Samples = append(target.Samples, series.Samples...)
		}
		if result.FetchedAt.IsZero() || current.FetchedAt.Before(result.FetchedAt) {
			result.FetchedAt = current.FetchedAt
		}
	}
	channels := make([]string, 0, len(byChannel))
	for ch := range byChannel {
		channels = append(channels, string(ch))
	}
	sort.Strings(channels)
	for _, ch := range channels {
		series := byChannel[provider.Channel(ch)]
		series.Quality = provider.Summarize(series.Samples, from, to)
		result.Series = append(result.Series, *series)
	}
	return result, nil
}
func minTime(a, b time.Time) time.Time {
	if a.Before(b) {
		return a
	}
	return b
}
