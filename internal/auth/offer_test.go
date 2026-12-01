package auth

import (
	"context"
	"encoding/json"
	"fmt"
	authsql "github.com/LeonNonnast/ekd_board/internal/auth/gen"
	"testing"
	"time"

	"github.com/LeonNonnast/ekd_board/internal/api/gen"
)

func TestOfferCounterAndRefusalSurviveStaleTabs(t *testing.T) {
	h := setup(t)
	owner := mustCookie(t, h.login(testKey("first"), nil, false))
	read := func() gen.Preferences {
		t.Helper()
		r := h.request("GET", "/v1/preferences", "", owner)
		mustStatus(t, r, 200, "")
		var p gen.Preferences
		if err := json.Unmarshal(r.Body.Bytes(), &p); err != nil {
			t.Fatal(err)
		}
		return p
	}
	first := read()
	if first.LoginCount == nil || *first.LoginCount != 1 {
		t.Fatal("first authorized login not counted")
	}
	owner = mustCookie(t, h.login(testKey("first"), nil, false))
	second := read()
	if second.LoginCount == nil || *second.LoginCount != 2 {
		t.Fatal("second authorized login not counted")
	}
	// The browser can request a refusal, but it cannot choose its clock or counter.
	raw := fmt.Sprintf(`{"language":"de","theme":"system","displayMode":"simple","homeLayout":[],"loginCount":900,"offerDeclinedUntil":%q}`, time.Now().AddDate(8, 0, 0).UTC().Format(time.RFC3339))
	mustStatus(t, h.request("PUT", "/v1/preferences", raw, owner), 200, "")
	refused := read()
	if refused.LoginCount == nil || *refused.LoginCount != 2 || refused.OfferDeclinedUntil == nil {
		t.Fatal("counter or refusal lost")
	}
	remaining := time.Until(*refused.OfferDeclinedUntil)
	if remaining < 90*24*time.Hour-time.Minute || remaining > 90*24*time.Hour {
		t.Fatal("refusal is not 90 server days", remaining)
	}
	stale, _ := json.Marshal(first)
	mustStatus(t, h.request("PUT", "/v1/preferences", string(stale), owner), 200, "")
	after := read()
	if after.LoginCount == nil || *after.LoginCount != 2 || after.OfferDeclinedUntil == nil || !after.OfferDeclinedUntil.Equal(*refused.OfferDeclinedUntil) {
		t.Fatal("stale tab reset server state")
	}
	isolated := mustCookie(t, h.login(testKey("second"), nil, false))
	mustStatus(t, h.request("GET", "/v1/preferences", "", isolated), 403, "continuity_required")
	other := mustCookie(t, h.login(testKey("other"), nil, false))
	var foreign gen.Preferences
	if err := json.Unmarshal(h.request("GET", "/v1/preferences", "", other).Body.Bytes(), &foreign); err != nil {
		t.Fatal(err)
	}
	if foreign.OfferDeclinedUntil != nil || foreign.LoginCount == nil || *foreign.LoginCount != 1 {
		t.Fatal("cross-tenant offer state")
	}
}

func TestOfferEstimateIsScopedAndAccountsForBudget(t *testing.T) {
	h := setup(t)
	owner := mustCookie(t, h.login(testKey("first"), nil, false))
	get := func() gen.SyncStatus {
		t.Helper()
		r := h.request("GET", "/v1/sync-status", "", owner)
		mustStatus(t, r, 200, "")
		var s gen.SyncStatus
		if err := json.Unmarshal(r.Body.Bytes(), &s); err != nil {
			t.Fatal(err)
		}
		return s
	}
	first := get()
	if first.State != "disabled" || first.EstimatedRemainingSeconds == nil || *first.EstimatedRemainingSeconds <= 0 {
		t.Fatal("offer has no planning estimate", first)
	}
	isolated := mustCookie(t, h.login(testKey("second"), nil, false))
	mustStatus(t, h.request("GET", "/v1/sync-status", "", isolated), 403, "continuity_required")
	account := accountFor(t, h, owner).AccountID.UUID
	if _, err := h.db.ExecContext(context.Background(), `UPDATE provider_budget_state SET blocked_until=now()+interval '2 hours' WHERE account_id=$1`, account); err != nil {
		t.Fatal(err)
	}
	blocked := get()
	if blocked.EstimatedRemainingSeconds == nil || *blocked.EstimatedRemainingSeconds < *first.EstimatedRemainingSeconds+7100 {
		t.Fatal("planning ignores account pause")
	}
}

// A second process can read preferences before a concurrent login commits.
// SavePreferences must preserve the counter in the row at update time.
func TestStalePreferenceSQLCannotUndoLoginFromAnotherProcess(t *testing.T) {
	h := setup(t)
	owner := mustCookie(t, h.login(testKey("first"), nil, false))
	session := accountFor(t, h, owner)
	q := authsql.New(h.db)
	stale, err := q.GetPreferences(context.Background(), session.AccountID.UUID)
	if err != nil {
		t.Fatal(err)
	}
	owner = mustCookie(t, h.login(testKey("first"), nil, false))
	if err = q.SavePreferences(context.Background(), authsql.SavePreferencesParams{AccountID: session.AccountID.UUID, Value: stale}); err != nil {
		t.Fatal(err)
	}
	var value gen.Preferences
	if err = json.Unmarshal(h.request("GET", "/v1/preferences", "", owner).Body.Bytes(), &value); err != nil || value.LoginCount == nil || *value.LoginCount != 2 {
		t.Fatal("stale process lost login", err)
	}
}
