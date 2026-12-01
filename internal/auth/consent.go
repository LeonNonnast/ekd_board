package auth

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/LeonNonnast/ekd_board/internal/api/gen"
	authsql "github.com/LeonNonnast/ekd_board/internal/auth/gen"
	"github.com/LeonNonnast/ekd_board/internal/credentials/stored"
	"github.com/LeonNonnast/ekd_board/internal/syncconsent"
	"github.com/google/uuid"
)

// ConfigureStoredCredentials must run before serving requests. No master key
// means grants fail closed; read/revoke remain available.
func (s *Service) ConfigureStoredCredentials(cipher *stored.Cipher) { s.stored = cipher }

func (s *Service) consent(w http.ResponseWriter, r *http.Request) {
	access, _ := FromContext(r.Context())
	if !access.Authorized || !access.AccountID.Valid {
		fail(w, 403, "continuity_required")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	hash, err := hex.DecodeString(access.SessionHash)
	if err != nil {
		fail(w, 401, "session_expired")
		return
	}
	current, key, err := s.loadHash(r.Context(), hash)
	defer clear(key)
	if err != nil {
		respondError(w, err)
		return
	}
	if !current.Authorized || current.AccountID != access.AccountID {
		fail(w, 403, "continuity_required")
		return
	}
	scoped, err := s.installations(r.Context(), current)
	if err != nil {
		respondError(w, err)
		return
	}
	tx, err := s.db.BeginTx(r.Context(), nil)
	if err != nil {
		respondError(w, err)
		return
	}
	defer func() { _ = tx.Rollback() }()
	if err = lockSettingSession(r, authsql.New(tx), access, current); err != nil {
		respondError(w, err)
		return
	}
	// Consent is account-wide. A reduced scope must not read or replace terms
	// covering installations this credential cannot currently prove.
	rows, err := tx.QueryContext(r.Context(), `SELECT id FROM installation WHERE account_id=$1 ORDER BY id`, access.AccountID.UUID)
	if err != nil {
		respondError(w, err)
		return
	}
	var ids []uuid.UUID
	allowed := true
	for rows.Next() {
		var id uuid.UUID
		if err = rows.Scan(&id); err != nil {
			break
		}
		if _, ok := scoped[id]; !ok {
			allowed = false
		}
		ids = append(ids, id)
	}
	scanErr := rows.Err()
	_ = rows.Close()
	if err != nil || scanErr != nil {
		fail(w, 503, "provider_unavailable")
		return
	}
	if !allowed || len(ids) == 0 {
		fail(w, 403, "scope_revoked")
		return
	}
	language, err := s.definitionLanguage(r)
	if err != nil {
		respondError(w, err)
		return
	}
	terms, err := syncconsent.Terms(language, ids)
	if err != nil {
		respondError(w, err)
		return
	}
	// Account row serializes the first grant where no consent row yet exists.
	if _, err = tx.ExecContext(r.Context(), `SELECT id FROM account WHERE id=$1 FOR UPDATE`, access.AccountID.UUID); err != nil {
		respondError(w, err)
		return
	}
	result := gen.SyncConsent{Terms: terms}
	var granted, revoked, due sql.NullTime
	var raw []byte
	err = tx.QueryRowContext(r.Context(), `SELECT generation,granted_at,revoked_at,deletion_due_at,terms FROM sync_consent WHERE account_id=$1 FOR UPDATE`, access.AccountID.UUID).Scan(&result.Generation, &granted, &revoked, &due, &raw)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		respondError(w, err)
		return
	}
	exists := err == nil
	if exists && !revoked.Valid {
		result.Enabled = true
	}
	if r.Method == "PUT" {
		var change struct {
			Enabled            *bool             `json:"enabled"`
			Terms              *gen.ConsentTerms `json:"terms,omitempty"`
			DeleteMeasurements *bool             `json:"deleteMeasurements,omitempty"`
		}
		if !decodeSetting(w, r, &change) || change.Enabled == nil {
			fail(w, 400, "invalid_request")
			return
		}
		if *change.Enabled {
			if s.stored == nil {
				fail(w, 503, "provider_unavailable")
				return
			}
			// Terms may be in either supported language; match all fields, including
			// installation scope and localized disclosures, rather than version alone.
			matched := false
			for _, lang := range []string{"de", "en"} {
				offered, e := syncconsent.Terms(lang, ids)
				if e != nil {
					respondError(w, e)
					return
				}
				expected, _, _ := syncconsent.Evidence(offered)
				actual, _ := json.Marshal(change.Terms)
				if bytes.Equal(expected, actual) {
					terms = offered
					matched = true
				}
			}
			if !matched {
				fail(w, 409, "invalid_request")
				return
			}
			data, digest, e := syncconsent.Evidence(terms)
			if e != nil {
				respondError(w, e)
				return
			}
			// Same accepted terms are idempotent; never replace an active credential
			// with another key implicitly. Key replacement belongs to its own flow.
			if result.Enabled {
				var previous gen.ConsentTerms
				if json.Unmarshal(raw, &previous) != nil {
					fail(w, 503, "provider_unavailable")
					return
				}
				previousData, _, _ := syncconsent.Evidence(previous)
				if !bytes.Equal(previousData, data) {
					fail(w, 409, "invalid_request")
					return
				}
			} else {
				result.Generation++
				granted = sql.NullTime{Time: time.Now().UTC(), Valid: true}
				revoked = sql.NullTime{}
				due = sql.NullTime{}
				_, err = tx.ExecContext(r.Context(), `INSERT INTO sync_consent(account_id,version,text_hash,terms,granted_at,generation) VALUES($1,$2,$3,$4,$5,$6) ON CONFLICT(account_id) DO UPDATE SET version=excluded.version,text_hash=excluded.text_hash,terms=excluded.terms,granted_at=excluded.granted_at,revoked_at=NULL,deletion_due_at=NULL,generation=excluded.generation`, access.AccountID.UUID, terms.Version, digest, string(data), granted.Time, result.Generation)
				if err == nil {
					err = s.stored.Put(r.Context(), tx, access.AccountID.UUID, key)
				}
				if err != nil {
					respondError(w, err)
					return
				}
				raw = data
				result.Enabled = true
			}
		} else if exists {
			if !revoked.Valid {
				result.Generation++
				revoked = sql.NullTime{Time: time.Now().UTC(), Valid: true}
			}
			// Revocation always erases credentials and leases, including when retried.
			for _, query := range []string{`DELETE FROM stored_credential WHERE account_id=$1`, `DELETE FROM sync_state WHERE account_id=$1`, `DELETE FROM sync_month WHERE account_id=$1`} {
				if _, err = tx.ExecContext(r.Context(), query, access.AccountID.UUID); err != nil {
					respondError(w, err)
					return
				}
			}
			if _, err = tx.ExecContext(r.Context(), `UPDATE sync_consent SET revoked_at=$2,generation=$3,deletion_due_at=COALESCE(deletion_due_at,$2::timestamptz+interval '6 days 23 hours') WHERE account_id=$1`, access.AccountID.UUID, revoked.Time, result.Generation); err != nil {
				respondError(w, err)
				return
			}
			if change.DeleteMeasurements == nil || *change.DeleteMeasurements {
				err = syncconsent.DeleteReadings(r.Context(), tx, access.AccountID.UUID)
			}
			if err != nil {
				respondError(w, err)
				return
			}
			result.Enabled = false
		}
		if exists || result.Enabled {
			if _, err = tx.ExecContext(r.Context(), `INSERT INTO sync_consent_event(account_id,generation,version,text_hash,terms,granted_at,revoked_at) SELECT account_id,generation,version,text_hash,terms,granted_at,revoked_at FROM sync_consent WHERE account_id=$1 ON CONFLICT DO NOTHING`, access.AccountID.UUID); err != nil {
				respondError(w, err)
				return
			}
		}
	}
	if exists || result.Enabled {
		if err = tx.QueryRowContext(r.Context(), `SELECT granted_at,revoked_at,deletion_due_at,terms FROM sync_consent WHERE account_id=$1`, access.AccountID.UUID).Scan(&granted, &revoked, &due, &raw); err != nil {
			respondError(w, err)
			return
		}
		var accepted gen.ConsentTerms
		if err = json.Unmarshal(raw, &accepted); err != nil {
			respondError(w, err)
			return
		}
		// Stored terms include UUIDs; require exact current authorization even if
		// installation rows were changed after the grant.
		if result.Enabled {
			for _, id := range accepted.InstallationIds {
				if _, ok := scoped[id]; !ok {
					fail(w, 403, "scope_revoked")
					return
				}
			}
			result.Terms = accepted
		}
	}
	if granted.Valid {
		result.GrantedAt = &granted.Time
	}
	if revoked.Valid {
		result.RevokedAt = &revoked.Time
	}
	if due.Valid {
		result.DeletionDueAt = &due.Time
	}
	if err = tx.Commit(); err != nil {
		respondError(w, err)
		return
	}
	writeJSON(w, result)
}

// replaceSyncCredential runs only after explicit key confirmation and matching
// fresh scopes from both keys. A generation bump fences every old import.
func (s *Service) replaceSyncCredential(ctx context.Context, tx *sql.Tx, account uuid.UUID, key []byte) error {
	var generation int64
	err := tx.QueryRowContext(ctx, `SELECT generation FROM sync_consent WHERE account_id=$1 AND revoked_at IS NULL FOR UPDATE`, account).Scan(&generation)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if s.stored == nil {
		return stored.ErrUnavailable
	}
	if _, err = tx.ExecContext(ctx, `UPDATE sync_consent SET generation=generation+1 WHERE account_id=$1`, account); err != nil {
		return err
	}
	if err = s.stored.Put(ctx, tx, account, key); err != nil {
		return err
	}
	for _, query := range []string{`DELETE FROM sync_state WHERE account_id=$1`, `DELETE FROM sync_month WHERE account_id=$1`} {
		if _, err = tx.ExecContext(ctx, query, account); err != nil {
			return err
		}
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO sync_consent_event(account_id,generation,version,text_hash,terms,granted_at) SELECT account_id,generation,version,text_hash,terms,granted_at FROM sync_consent WHERE account_id=$1`, account)
	return err
}
