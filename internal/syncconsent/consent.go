// Package syncconsent defines versioned terms and the transactional import fence.
package syncconsent

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"slices"

	"github.com/LeonNonnast/ekd_board/internal/api/gen"
	"github.com/google/uuid"
)

//go:embed i18n/*.json
var translations embed.FS

var ErrRevoked = errors.New("sync consent revoked or changed")

func Terms(language string, installations []uuid.UUID) (gen.ConsentTerms, error) {
	if language != "en" {
		language = "de"
	}
	data, err := translations.ReadFile("i18n/" + language + ".json")
	if err != nil {
		return gen.ConsentTerms{}, err
	}
	var terms gen.ConsentTerms
	if err = json.Unmarshal(data, &terms); err != nil {
		return terms, err
	}
	terms.Version = "1.0"
	terms.FrequencySeconds = 3600
	terms.InstallationIds = append([]uuid.UUID(nil), installations...)
	slices.SortFunc(terms.InstallationIds, func(a, b uuid.UUID) int { return bytes.Compare(a[:], b[:]) })
	terms.Channels = []gen.Channel{"pv", "house", "total_load", "grid_import", "grid_export", "battery_charge", "battery_discharge", "wallbox", "heat_pump", "heating_rod", "battery_soc"}
	return terms, nil
}
func Evidence(terms gen.ConsentTerms) ([]byte, string, error) {
	data, err := json.Marshal(terms)
	if err != nil {
		return nil, "", err
	}
	hash := sha256.Sum256(data)
	return data, hex.EncodeToString(hash[:]), nil
}

// Fence must be called in the SAME transaction as interval/measurement writes
// and the watermark update. The row lock stays held through commit. Revoke
// takes the same lock: either the import commits first, or it is rejected.
// A snapshot or a generation check outside this transaction is insufficient.
func Fence(ctx context.Context, tx *sql.Tx, account uuid.UUID, generation int64) error {
	var current int64
	var revoked sql.NullTime
	err := tx.QueryRowContext(ctx, `SELECT generation,revoked_at FROM sync_consent WHERE account_id=$1 FOR UPDATE`, account).Scan(&current, &revoked)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && (revoked.Valid || generation != current)) {
		return ErrRevoked
	}
	return err
}

// PurgeDue deletes retained readings after revocation. Each account is locked
// against re-consent/imports; no provider work and no credential is needed.
func PurgeDue(ctx context.Context, db *sql.DB) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	rows, err := tx.QueryContext(ctx, `SELECT account_id FROM sync_consent WHERE revoked_at IS NOT NULL AND deletion_due_at<=now() FOR UPDATE SKIP LOCKED`)
	if err != nil {
		return err
	}
	var ids []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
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
	for _, id := range ids {
		if err = DeleteReadings(ctx, tx, id); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// DeleteReadings is used only while holding the account's consent row lock.
func DeleteReadings(ctx context.Context, tx *sql.Tx, account uuid.UUID) error {
	for _, query := range []string{`DELETE FROM energy_interval WHERE account_id=$1`, `DELETE FROM measurement WHERE account_id=$1`, `UPDATE sync_consent SET deletion_due_at=NULL WHERE account_id=$1`} {
		if _, err := tx.ExecContext(ctx, query, account); err != nil {
			return err
		}
	}
	return nil
}
