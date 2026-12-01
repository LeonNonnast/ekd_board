package syncer

import (
	"context"
	"database/sql"
	"math"
	"time"

	"github.com/LeonNonnast/ekd_board/internal/api/gen"
	"github.com/google/uuid"
)

// Status never broadens the caller's proven installation set. The estimate uses
// observed committed days per elapsed hour, capped by the shared import budget.
// Before any progress, or while paused, no finite completion time is claimed.
func Status(ctx context.Context, db *sql.DB, account uuid.UUID, allowed map[uuid.UUID]uuid.UUID) (gen.SyncStatus, error) {
	out := gen.SyncStatus{State: gen.SyncStatusStateDisabled, Installations: []gen.InstallationSyncStatus{}}
	rows, err := db.QueryContext(ctx, `SELECT i.id,c.revoked_at IS NULL AND c.generation IS NOT NULL,st.paused_reason,st.last_success_at,st.next_attempt_at,st.lease_until,COALESCE(st.completed_requests,0),
 (SELECT count(*) FROM sync_month m WHERE m.account_id=i.account_id AND m.installation_id=i.id AND m.generation=c.generation AND completed_at IS NOT NULL),
 (SELECT count(*) FROM sync_month m WHERE m.account_id=i.account_id AND m.installation_id=i.id AND m.generation=c.generation AND completed_at IS NULL),
 (SELECT COALESCE(sum(GREATEST(0,LEAST((month_start+interval '1 month')::date,(now() AT TIME ZONE 'Europe/Berlin')::date)-next_day)),0) FROM sync_month m WHERE m.account_id=i.account_id AND m.installation_id=i.id AND m.generation=c.generation AND completed_at IS NULL),
 COALESCE(st.imported_days,0),COALESCE(extract(epoch FROM(now()-st.started_at)),0),COALESCE(st.requests_per_day,5)
 FROM installation i LEFT JOIN sync_consent c USING(account_id) LEFT JOIN sync_state st ON st.account_id=i.account_id AND st.installation_id=i.id AND st.stream='history' AND st.generation=c.generation WHERE i.account_id=$1 ORDER BY i.id`, account)
	if err != nil {
		return out, err
	}
	defer func() { _ = rows.Close() }()
	remaining, totalSeconds := 0, 0
	estimable := true
	for rows.Next() {
		var id uuid.UUID
		var enabled bool
		var reason sql.NullString
		var success, next, lease sql.NullTime
		var done, open, days, requests, imported, cost int
		var elapsed float64
		if err = rows.Scan(&id, &enabled, &reason, &success, &next, &lease, &requests, &done, &open, &days, &imported, &elapsed, &cost); err != nil {
			return out, err
		}
		success.Time = success.Time.UTC()
		next.Time = next.Time.UTC()
		if _, ok := allowed[id]; !ok {
			continue
		}
		state := "disabled"
		var pause *gen.InstallationSyncStatusReason
		var estimate *int
		if enabled {
			state = "queued"
			if open == 0 && success.Valid {
				state = "complete"
			}
			if lease.Valid && lease.Time.After(time.Now()) {
				state = "running"
			}
			if reason.Valid {
				state = "paused"
				v := gen.InstallationSyncStatusReason(reason.String)
				pause = &v
			} else if days == 0 && success.Valid {
				seconds := 0
				estimate = &seconds
			} else if imported > 0 {
				seconds := int(math.Ceil(float64(days) * math.Max(elapsed/float64(imported), float64(cost)*3600/44)))
				if next.Valid && next.Time.After(time.Now()) {
					seconds += int(math.Ceil(time.Until(next.Time).Seconds()))
				}
				estimate = &seconds
			}
			remaining += days * cost
			out.CompletedRequests += requests
			// Summing accounts for installations sharing one budget; concurrent imports
			// cannot promise each installation its own 44 requests per hour.
			if estimate == nil {
				estimable = false
			} else {
				totalSeconds += *estimate
			}
			if statusRank(state) > statusRank(string(out.State)) {
				out.State = gen.SyncStatusState(state)
			}
			if pause != nil {
				v := gen.SyncStatusReason(*pause)
				out.Reason = &v
			}
			if success.Valid && (out.LastSuccessAt == nil || success.Time.After(*out.LastSuccessAt)) {
				v := success.Time
				out.LastSuccessAt = &v
			}
			if next.Valid && (out.NextAttemptAt == nil || next.Time.Before(*out.NextAttemptAt)) {
				v := next.Time
				out.NextAttemptAt = &v
			}
		}
		item := gen.InstallationSyncStatus{InstallationId: id, State: gen.InstallationSyncStatusState(state), Reason: pause, MonthsCompleted: done, MonthsPending: open, EstimatedRemainingSeconds: estimate}
		if enabled && success.Valid {
			item.LastSuccessAt = &success.Time
		}
		if enabled && next.Valid {
			item.NextAttemptAt = &next.Time
		}
		out.Installations = append(out.Installations, item)
	}
	if err = rows.Err(); err != nil {
		return out, err
	}
	out.RemainingRequests = &remaining
	if estimable && out.State != gen.SyncStatusStateDisabled {
		out.EstimatedRemainingSeconds = &totalSeconds
	}
	return out, nil
}

func statusRank(state string) int {
	switch state {
	case "paused":
		return 4
	case "running":
		return 3
	case "queued":
		return 2
	case "complete":
		return 1
	default:
		return 0
	}
}
