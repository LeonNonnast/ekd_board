package syncer

import (
	"context"
	"database/sql"
	"io"
	"log/slog"

	"github.com/google/uuid"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverdatabasesql"
)

// DeleteAccountJobs cancels through River's transactional API (including its
// cross-process notification), then erases payload references. The caller also
// removes consent in this transaction; every worker commit is fenced on it.
func DeleteAccountJobs(ctx context.Context, tx *sql.Tx, account uuid.UUID) error {
	rows, err := tx.QueryContext(ctx, `SELECT j.id FROM river_job j WHERE
 (j.kind='sync_backfill' AND j.args->>'monthId' IN (SELECT id::text FROM sync_month WHERE account_id=$1)) OR
 (j.kind='sync_increment' AND j.args->>'installationId' IN (SELECT id::text FROM installation WHERE account_id=$1)) ORDER BY j.id FOR UPDATE`, account)
	if err != nil {
		return err
	}
	var ids []int64
	for rows.Next() {
		var id int64
		if err = rows.Scan(&id); err != nil {
			break
		}
		ids = append(ids, id)
	}
	scanErr := rows.Err()
	_ = rows.Close()
	if err != nil {
		return err
	}
	if scanErr != nil {
		return scanErr
	}
	client, err := river.NewClient(riverdatabasesql.New(nil), &river.Config{Logger: slog.New(slog.NewTextHandler(io.Discard, nil))})
	if err != nil {
		return err
	}
	for _, id := range ids {
		if _, err = client.JobCancelTx(ctx, tx, id); err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, `DELETE FROM river_job WHERE id=$1`, id); err != nil {
			return err
		}
	}
	return nil
}
