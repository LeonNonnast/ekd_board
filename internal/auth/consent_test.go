package auth

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/LeonNonnast/ekd_board/internal/api/gen"
	"github.com/LeonNonnast/ekd_board/internal/credentials/stored"
	"github.com/LeonNonnast/ekd_board/internal/syncconsent"
	"github.com/google/uuid"
)

func consentCipher(t *testing.T, key byte, version int) *stored.Cipher {
	t.Helper()
	c, e := stored.New(bytes.Repeat([]byte{key}, 32), version)
	if e != nil {
		t.Fatal(e)
	}
	return c
}
func TestSyncRequiresVersionedConsentAndRevocation(t *testing.T) {
	h := setup(t)
	h.s.ConfigureStoredCredentials(consentCipher(t, 5, 1))
	owner := mustCookie(t, h.login(testKey("first"), nil, false))
	other := mustCookie(t, h.login(testKey("other"), nil, false))
	isolated := mustCookie(t, h.login(testKey("second"), nil, false))
	get := h.request("GET", "/v1/sync-consent", "", owner)
	mustStatus(t, get, 200, "")
	var offered gen.SyncConsent
	if err := json.Unmarshal(get.Body.Bytes(), &offered); err != nil {
		t.Fatal(err)
	}
	if offered.Enabled || offered.Generation != 0 || offered.Terms.RetentionDays != nil || offered.Terms.FrequencySeconds != 3600 {
		t.Fatal("invalid offer")
	}
	for _, body := range []string{`{}`, `{"enabled":null}`, `{"enabled":true}`, `{"enabled":true,"terms":{}}`, `{"enabled":false,"apiKey":"forbidden"}`} {
		code := 400
		if strings.Contains(body, `"enabled":true`) {
			code = 409
		}
		mustStatus(t, h.request("PUT", "/v1/sync-consent", body, owner), code, "")
	}
	grant, _ := json.Marshal(gen.ConsentChange{Enabled: true, Terms: &offered.Terms})
	mustStatus(t, h.request("PUT", "/v1/sync-consent", string(grant), owner), 200, "")
	mustStatus(t, h.request("PUT", "/v1/sync-consent", string(grant), owner), 200, "")
	for _, method := range []string{"GET", "PUT"} {
		mustStatus(t, h.request(method, "/v1/sync-consent", string(grant), isolated), 403, "continuity_required")
	}
	foreign := h.request("GET", "/v1/sync-consent", "", other)
	if strings.Contains(foreign.Body.String(), offered.Terms.InstallationIds[0].String()) {
		t.Fatal("cross tenant terms leak")
	}
	mustStatus(t, h.request("PUT", "/v1/sync-consent", string(grant), other), 409, "invalid_request")
	var account uuid.UUID
	var hash string
	var evidence []byte
	var e stored.Envelope
	err := h.db.QueryRowContext(t.Context(), `SELECT account_id,text_hash,terms FROM sync_consent WHERE revoked_at IS NULL`).Scan(&account, &hash, &evidence)
	if err != nil {
		t.Fatal(err)
	}
	_, expected, _ := syncconsent.Evidence(offered.Terms)
	if hash != expected {
		t.Fatal("text hash mismatch")
	}
	if err = h.db.QueryRowContext(t.Context(), `SELECT ciphertext,nonce,key_version FROM stored_credential WHERE account_id=$1`, account).Scan(&e.Ciphertext, &e.Nonce, &e.KeyVersion); err != nil {
		t.Fatal(err)
	}
	plain, err := h.s.stored.Open(account, e)
	if err != nil || string(plain) != testKey("first") {
		t.Fatal("credential unavailable")
	}
	clear(plain)
	if bytes.Contains(e.Ciphertext, []byte(testKey("first"))) {
		t.Fatal("plaintext persisted")
	}
	// Logout removes only the browser credential. Consent, generation and stored
	// credential survive and can still authorize a background transaction.
	mustStatus(t, h.request("POST", "/v1/auth/logout", "", owner), 204, "")
	tx, err := h.db.BeginTx(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if err = syncconsent.Fence(t.Context(), tx, account, 1); err != nil {
		t.Fatal(err)
	}
	_ = tx.Rollback()
	var count int
	if err = h.db.QueryRowContext(t.Context(), `SELECT count(*) FROM stored_credential WHERE account_id=$1`, account).Scan(&count); err != nil || count != 1 {
		t.Fatal("logout revoked sync", err)
	}
	owner = mustCookie(t, h.login(testKey("first"), nil, false))
	insertReadings(t, h, account, offered.Terms.InstallationIds[0], 1)
	mustStatus(t, h.request("PUT", "/v1/sync-consent", `{"enabled":false}`, owner), 200, "")
	for _, table := range []string{"stored_credential", "energy_interval", "measurement", "sync_state"} {
		if err = h.db.QueryRowContext(t.Context(), "SELECT count(*) FROM "+table+" WHERE account_id=$1", account).Scan(&count); err != nil || count != 0 {
			t.Fatal("revocation retained "+table, err)
		}
	}
	if strings.Contains(h.logs.String(), testKey("first")) {
		t.Fatal("key in logs")
	}
	// A new grant uses a new generation; revocation cannot be undone by stale work.
	mustStatus(t, h.request("PUT", "/v1/sync-consent", string(grant), owner), 200, "")
	insertReadings(t, h, account, offered.Terms.InstallationIds[0], 3)
	mustStatus(t, h.request("PUT", "/v1/sync-consent", `{"enabled":false,"deleteMeasurements":false}`, owner), 200, "")
	if err = h.db.QueryRowContext(t.Context(), `SELECT count(*) FROM measurement WHERE account_id=$1`, account).Scan(&count); err != nil || count != 1 {
		t.Fatal("explicit retention ignored", err)
	}
	if _, err = h.db.ExecContext(t.Context(), `UPDATE sync_consent SET deletion_due_at=now()-interval '1 minute' WHERE account_id=$1`, account); err != nil {
		t.Fatal(err)
	}
	if err = syncconsent.PurgeDue(t.Context(), h.db); err != nil {
		t.Fatal(err)
	}
	if err = h.db.QueryRowContext(t.Context(), `SELECT count(*) FROM measurement WHERE account_id=$1`, account).Scan(&count); err != nil || count != 0 {
		t.Fatal("due purge failed", err)
	}
}
func insertReadings(t *testing.T, h *harness, account, installation uuid.UUID, generation int64) {
	t.Helper()
	for _, query := range []string{
		`INSERT INTO energy_interval(account_id,installation_id,channel,start_utc,end_utc,energy_wh,quality,source_ref,fetched_at,consent_generation) VALUES($1,$2,'pv',now()-interval '1 hour',now(),500,'complete','synthetic',now(),$3)`,
		`INSERT INTO measurement(account_id,installation_id,channel,timestamp_utc,value,unit,quality,source_ref,fetched_at,consent_generation) VALUES($1,$2,'battery_soc',now(),50,'%','complete','synthetic',now(),$3)`,
		`INSERT INTO sync_state(account_id,installation_id,stream,generation) VALUES($1,$2,'energy',$3)`} {
		if _, err := h.db.ExecContext(t.Context(), query, account, installation, generation); err != nil {
			t.Fatal(err)
		}
	}
}
func TestConsentRevocationFencesRunningCommit(t *testing.T) {
	h := setup(t)
	h.s.ConfigureStoredCredentials(consentCipher(t, 5, 1))
	owner := mustCookie(t, h.login(testKey("first"), nil, false))
	var offered gen.SyncConsent
	get := h.request("GET", "/v1/sync-consent", "", owner)
	if err := json.Unmarshal(get.Body.Bytes(), &offered); err != nil {
		t.Fatal(err)
	}
	grant, _ := json.Marshal(gen.ConsentChange{Enabled: true, Terms: &offered.Terms})
	mustStatus(t, h.request("PUT", "/v1/sync-consent", string(grant), owner), 200, "")
	var account uuid.UUID
	if err := h.db.QueryRowContext(t.Context(), `SELECT account_id FROM sync_consent`).Scan(&account); err != nil {
		t.Fatal(err)
	}
	// The worker transaction starts before revocation, with work already fetched.
	worker, err := h.db.BeginTx(t.Context(), &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = worker.Rollback() }()
	revoke, err := h.db.BeginTx(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = revoke.Rollback() }()
	if _, err = revoke.ExecContext(t.Context(), `UPDATE sync_consent SET generation=generation+1,revoked_at=now() WHERE account_id=$1`, account); err != nil {
		t.Fatal(err)
	}
	if _, err = revoke.ExecContext(t.Context(), `DELETE FROM stored_credential WHERE account_id=$1`, account); err != nil {
		t.Fatal(err)
	}
	started := make(chan struct{})
	done := make(chan error, 1)
	go func() { close(started); done <- syncconsent.Fence(t.Context(), worker, account, 1) }()
	<-started
	select {
	case early := <-done:
		t.Fatal("fence bypassed revocation lock", early)
	case <-time.After(30 * time.Millisecond):
	}
	if err = revoke.Commit(); err != nil {
		t.Fatal(err)
	}
	if err = <-done; !errors.Is(err, syncconsent.ErrRevoked) {
		t.Fatal("stale commit allowed", err)
	}
	_ = worker.Rollback()
	// DB triggers reject an adapter which forgets the application-level fence.
	_, err = h.db.ExecContext(t.Context(), `INSERT INTO measurement(account_id,installation_id,channel,timestamp_utc,value,unit,quality,source_ref,fetched_at,consent_generation) VALUES($1,$2,'battery_soc',now(),50,'%','complete','synthetic',now(),1)`, account, offered.Terms.InstallationIds[0])
	if err == nil {
		t.Fatal("database accepted revoked data")
	}
}
func TestMasterRotationAtomicAndVersionFenced(t *testing.T) {
	h := setup(t)
	old := consentCipher(t, 5, 1)
	next := consentCipher(t, 6, 2)
	h.s.ConfigureStoredCredentials(old)
	owner := mustCookie(t, h.login(testKey("first"), nil, false))
	var offered gen.SyncConsent
	if err := json.Unmarshal(h.request("GET", "/v1/sync-consent", "", owner).Body.Bytes(), &offered); err != nil {
		t.Fatal(err)
	}
	grant, _ := json.Marshal(gen.ConsentChange{Enabled: true, Terms: &offered.Terms})
	mustStatus(t, h.request("PUT", "/v1/sync-consent", string(grant), owner), 200, "")
	if err := stored.Rotate(t.Context(), h.db, consentCipher(t, 9, 1), next); err == nil {
		t.Fatal("wrong master rotated")
	}
	if err := stored.Rotate(t.Context(), h.db, old, next); err != nil {
		t.Fatal(err)
	}
	var id uuid.UUID
	var e stored.Envelope
	if err := h.db.QueryRowContext(t.Context(), `SELECT account_id,ciphertext,nonce,key_version FROM stored_credential`).Scan(&id, &e.Ciphertext, &e.Nonce, &e.KeyVersion); err != nil {
		t.Fatal(err)
	}
	plain, err := next.Open(id, e)
	if err != nil || string(plain) != testKey("first") {
		t.Fatal("rotation lost credential")
	}
	clear(plain)
	tx, err := h.db.BeginTx(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	if err = old.Put(t.Context(), tx, id, []byte("synthetic")); err == nil {
		t.Fatal("old process wrote after rotation")
	}
}

func TestConsentReducedScopeAndUnavailableMaster(t *testing.T) {
	h := setup(t)
	owner := mustCookie(t, h.login(testKey("both"), nil, false))
	var offered gen.SyncConsent
	if err := json.Unmarshal(h.request("GET", "/v1/sync-consent", "", owner).Body.Bytes(), &offered); err != nil {
		t.Fatal(err)
	}
	grant, _ := json.Marshal(gen.ConsentChange{Enabled: true, Terms: &offered.Terms})
	mustStatus(t, h.request("PUT", "/v1/sync-consent", string(grant), owner), 503, "provider_unavailable")
	h.s.ConfigureStoredCredentials(consentCipher(t, 5, 1))
	mustStatus(t, h.request("PUT", "/v1/sync-consent", string(grant), owner), 200, "")
	// The same known key later proves only one of the account's installations.
	h.scopes[testKey("both")] = []string{a}
	owner = mustCookie(t, h.login(testKey("both"), nil, false))
	mustStatus(t, h.request("GET", "/v1/sync-consent", "", owner), 403, "scope_revoked")
	mustStatus(t, h.request("PUT", "/v1/sync-consent", `{"enabled":false}`, owner), 403, "scope_revoked")
	var n int
	if err := h.db.QueryRowContext(t.Context(), `SELECT count(*) FROM stored_credential`).Scan(&n); err != nil || n != 1 {
		t.Fatal("reduced scope mutated account consent", err)
	}
}

func TestConfirmedKeyChangeReplacesSyncCredential(t *testing.T) {
	h := setup(t)
	h.s.ConfigureStoredCredentials(consentCipher(t, 5, 1))
	owner := mustCookie(t, h.login(testKey("first"), nil, false))
	var offered gen.SyncConsent
	if err := json.Unmarshal(h.request("GET", "/v1/sync-consent", "", owner).Body.Bytes(), &offered); err != nil {
		t.Fatal(err)
	}
	grant, _ := json.Marshal(gen.ConsentChange{Enabled: true, Terms: &offered.Terms})
	mustStatus(t, h.request("PUT", "/v1/sync-consent", string(grant), owner), 200, "")
	// A new unconfirmed login cannot replace stored credentials or read status.
	isolated := mustCookie(t, h.login(testKey("second"), nil, false))
	mustStatus(t, h.request("GET", "/v1/sync-status", "", isolated), 403, "continuity_required")
	var before stored.Envelope
	var account uuid.UUID
	if err := h.db.QueryRow(`SELECT account_id,ciphertext,nonce,key_version FROM stored_credential`).Scan(&account, &before.Ciphertext, &before.Nonce, &before.KeyVersion); err != nil {
		t.Fatal(err)
	}
	// The previous authorized browser session explicitly confirms the new key.
	owner = mustCookie(t, h.login(testKey("second"), owner, true))
	var after stored.Envelope
	var generation int64
	if err := h.db.QueryRow(`SELECT k.ciphertext,k.nonce,k.key_version,c.generation FROM stored_credential k JOIN sync_consent c USING(account_id)`).Scan(&after.Ciphertext, &after.Nonce, &after.KeyVersion, &generation); err != nil {
		t.Fatal(err)
	}
	plain, err := h.s.stored.Open(account, after)
	defer clear(plain)
	if err != nil || string(plain) != testKey("second") || generation != 2 || bytes.Equal(before.Nonce, after.Nonce) {
		t.Fatal("sync credential not rotated", err)
	}
	mustStatus(t, h.request("GET", "/v1/sync-status", "", owner), 200, "")
	other := mustCookie(t, h.login(testKey("other"), nil, false))
	status := h.request("GET", "/v1/sync-status", "", other)
	mustStatus(t, status, 200, "")
	if strings.Contains(status.Body.String(), offered.Terms.InstallationIds[0].String()) {
		t.Fatal("status cross tenant leak")
	}
}
