package auth

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/LeonNonnast/ekd_board/internal/api/gen"
	"github.com/LeonNonnast/ekd_board/internal/syncconsent"
	"github.com/google/uuid"
)

func TestExportAndAccountDeletionAcrossAllTenantTables(t *testing.T) {
	h := setup(t)
	h.s.ConfigureStoredCredentials(consentCipher(t, 5, 1))
	owner := mustCookie(t, h.login(testKey("first"), nil, false))
	parallel := mustCookie(t, h.login(testKey("first"), nil, false))
	other := mustCookie(t, h.login(testKey("other"), nil, false))
	isolated := mustCookie(t, h.login(testKey("second"), nil, false))
	var offered gen.SyncConsent
	if err := json.Unmarshal(h.request("GET", "/v1/sync-consent", "", owner).Body.Bytes(), &offered); err != nil {
		t.Fatal(err)
	}
	grant, _ := json.Marshal(gen.ConsentChange{Enabled: true, Terms: &offered.Terms})
	mustStatus(t, h.request("PUT", "/v1/sync-consent", string(grant), owner), 200, "")
	var account uuid.UUID
	if err := h.db.QueryRow(`SELECT account_id FROM sync_consent`).Scan(&account); err != nil {
		t.Fatal(err)
	}
	installation := offered.Terms.InstallationIds[0]
	insertReadings(t, h, account, installation, 1)
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := h.db.ExecContext(t.Context(), query, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec(`INSERT INTO tariff(account_id,installation_id,valid_from,import_ct_per_kwh)VALUES($1,$2,'2026-01-01',3500)`, account, installation)
	exec(`UPDATE installation_settings SET value='{"name":"=FORMULA()","thresholds":[]}' WHERE account_id=$1`, account)
	month := uuid.New()
	exec(`INSERT INTO sync_month(id,account_id,installation_id,generation,month_start,next_day)VALUES($1,$2,$3,1,'2026-11-01','2026-11-01')`, month, account, installation)
	exec(`INSERT INTO river_job(kind,args,max_attempts,priority,queue,state)VALUES('sync_backfill',jsonb_build_object('monthId',$1::text),25,1,'default','available'),('sync_increment',jsonb_build_object('installationId',$2::text),25,1,'default','running')`, month, installation)
	created := h.request("POST", "/v1/export", "", owner)
	mustStatus(t, created, 202, "")
	var result gen.Export
	if err := json.Unmarshal(created.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	path := "/v1/export/" + result.Id.String()
	mustStatus(t, h.request("GET", path, "", other), 404, "not_found")
	mustStatus(t, h.request("POST", "/v1/export", "", isolated), 403, "continuity_required")
	mustStatus(t, h.request("DELETE", "/v1/account", "", isolated), 403, "continuity_required")
	downloaded := h.request("GET", path, "", owner)
	mustStatus(t, downloaded, 200, "")
	if downloaded.Header().Get("Content-Type") != "application/zip" || downloaded.Header().Get("Cache-Control") != "no-store" {
		t.Fatal(downloaded.Header())
	}
	reader, err := zip.NewReader(bytes.NewReader(downloaded.Body.Bytes()), int64(downloaded.Body.Len()))
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{}
	for _, file := range reader.File {
		r, e := file.Open()
		if e != nil {
			t.Fatal(e)
		}
		data, e := io.ReadAll(r)
		_ = r.Close()
		if e != nil {
			t.Fatal(e)
		}
		files[file.Name] = string(data)
		for _, secret := range []string{testKey("first"), "ciphertext", "nonce", "id_hash", "verifier"} {
			if file.Name != "LIESMICH-README.txt" && strings.Contains(string(data), secret) {
				t.Fatalf("sensitive field in %s", file.Name)
			}
		}
	}
	for name, want := range map[string]string{"machine/energy_intervals.csv": "500", "machine/measurements.csv": "50", "machine/tariffs.csv": "3500", "machine/consent.csv": "granted_at", "de/settings.csv": "Anlagenkennung", "machine/settings.csv": "'=FORMULA()", "LIESMICH-README.txt": "Europe/Berlin", "baseline/E01-1.yaml": "E01"} {
		if !strings.Contains(files[name], want) {
			t.Fatalf("missing %s: %q", name, files[name])
		}
	}
	englishTx, err := h.db.BeginTx(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	english, err := buildAccountArchive(t.Context(), englishTx, account, "en", time.Now(), h.s.kpis)
	_ = englishTx.Rollback()
	if err != nil {
		t.Fatal(err)
	}
	enZip, err := zip.NewReader(bytes.NewReader(english), int64(len(english)))
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range enZip.File {
		if file.Name == "en/tariffs.csv" {
			r, e := file.Open()
			if e != nil {
				t.Fatal(e)
			}
			data, e := io.ReadAll(r)
			_ = r.Close()
			if e != nil || !strings.Contains(string(data), "Import price (0.01 ct/kWh)") {
				t.Fatal("English scaled price unit", e)
			}
		}
	}
	// Inventory every tenant column, fail when a newly added tenant table has no
	// reviewed deletion rule, and count it even if this fixture has no rows there.
	rules := map[string]bool{"provider_installation": true, "installation": true, "credential_verifier": true, "session": true, "preferences": true, "installation_settings": true, "audit_event": true, "provider_budget_state": true, "provider_budget": true, "tariff": true, "sync_consent": true, "stored_credential": true, "energy_interval": true, "measurement": true, "sync_state": true, "sync_consent_event": true, "sync_month": true}
	rows, err := h.db.Query(`WITH RECURSIVE tenant(rel) AS (
 SELECT 'account'::regclass::oid
 UNION SELECT c.conrelid FROM pg_constraint c JOIN tenant t ON c.confrelid=t.rel WHERE c.contype='f'
) SELECT DISTINCT table_name FROM information_schema.columns WHERE table_schema=current_schema() AND column_name='account_id'
UNION SELECT c.relname FROM tenant t JOIN pg_class c ON c.oid=t.rel WHERE c.relname<>'account' ORDER BY 1`)
	if err != nil {
		t.Fatal(err)
	}
	var tables []string
	for rows.Next() {
		var name string
		if err = rows.Scan(&name); err != nil {
			t.Fatal(err)
		}
		if !rules[name] {
			t.Fatalf("new table %s needs a deletion rule", name)
		}
		tables = append(tables, name)
	}
	if err = rows.Err(); err != nil {
		t.Fatal(err)
	}
	_ = rows.Close()
	if len(tables) != len(rules) {
		t.Fatalf("deletion inventory drift %v", tables)
	}
	mustStatus(t, h.request("DELETE", "/v1/account", "", owner), 204, "")
	for _, table := range tables {
		var count int
		if err = h.db.QueryRow(fmt.Sprintf(`SELECT count(*) FROM %q WHERE account_id=$1`, table), account).Scan(&count); err != nil || count != 0 {
			t.Fatalf("%s: %d %v", table, count, err)
		}
	}
	var count int
	if err = h.db.QueryRow(`SELECT count(*) FROM account WHERE id=$1`, account).Scan(&count); err != nil || count != 0 {
		t.Fatal(count, err)
	}
	if err = h.db.QueryRow(`SELECT count(*) FROM river_job WHERE args->>'monthId'=$1 OR args->>'installationId'=$2`, month.String(), installation.String()).Scan(&count); err != nil || count != 0 {
		t.Fatal("jobs", count, err)
	}
	if _, err = h.s.credentials.Get(reference(sessionHash(parallel.Value), uuid.NullUUID{UUID: account, Valid: true})); err == nil {
		t.Fatal("parallel key retained")
	}
	if len(h.s.exports) != 0 {
		t.Fatal("export cache retained")
	}
	mustStatus(t, h.request("GET", "/v1/me", "", owner), 401, "session_expired")
	mustStatus(t, h.request("GET", "/v1/me", "", parallel), 401, "session_expired")
	mustStatus(t, h.request("GET", "/v1/me", "", other), 200, "")
	tx, err := h.db.BeginTx(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if err = syncconsent.Fence(t.Context(), tx, account, 1); err == nil {
		t.Fatal("deleted consent accepted")
	}
	_ = tx.Rollback()
	// Late provider completion cannot recreate the account's budget state.
	if _, err = h.s.budget.Block429(t.Context(), account.String(), time.Time{}); err == nil {
		t.Fatal("late budget write succeeded")
	}
	var remainingAccount uuid.UUID
	if err = h.db.QueryRow(`SELECT account_id FROM session WHERE id_hash=$1`, sessionHash(other.Value)).Scan(&remainingAccount); err != nil {
		t.Fatal(err)
	}
	if _, err = h.s.budget.Status(t.Context(), remainingAccount.String()); err != nil {
		t.Fatal("late deleted-account response blocked another tenant", err)
	}
}

func TestExportExpiryReducedScopeAndCSVLimits(t *testing.T) {
	h := setup(t)
	owner := mustCookie(t, h.login(testKey("first"), nil, false))
	created := h.request("POST", "/v1/export", "", owner)
	mustStatus(t, created, 202, "")
	var out gen.Export
	_ = json.Unmarshal(created.Body.Bytes(), &out)
	item := h.s.exports[out.Id]
	item.expires = time.Now().Add(-time.Second)
	h.s.exports[out.Id] = item
	mustStatus(t, h.request("GET", "/v1/export/"+out.Id.String(), "", owner), 404, "not_found")
	var account uuid.UUID
	if err := h.db.QueryRow(`SELECT account_id FROM session WHERE id_hash=$1`, sessionHash(owner.Value)).Scan(&account); err != nil {
		t.Fatal(err)
	}
	if _, err := h.db.Exec(`INSERT INTO provider_installation(provider,external_uuid,account_id) VALUES('ekd',$1,$2)`, uuid.MustParse(b), account); err != nil {
		t.Fatal(err)
	}
	if _, err := h.db.Exec(`INSERT INTO installation(id,account_id,external_uuid) VALUES($1,$2,$3)`, uuid.New(), account, uuid.MustParse(b)); err != nil {
		t.Fatal(err)
	}
	mustStatus(t, h.request("POST", "/v1/export", "", owner), 403, "scope_revoked")
	mustStatus(t, h.request("DELETE", "/v1/account", "", owner), 403, "scope_revoked")
	var buffer bytes.Buffer
	n := 3
	if _, err := (exportWriter{&buffer, &n}).Write([]byte("four")); err == nil || buffer.Len() != 0 {
		t.Fatal("size limit ignored")
	}
	for _, input := range []string{"=cmd()", " @SUM(1)", "\t+1", "-1"} {
		if !strings.HasPrefix(csvValue(input), "'") {
			t.Fatal("formula unescaped")
		}
	}
}
