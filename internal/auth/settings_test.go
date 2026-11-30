package auth

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5/pgconn"
	"strings"
	"testing"

	"github.com/LeonNonnast/ekd_board/internal/analytics"
	"github.com/LeonNonnast/ekd_board/internal/api/gen"
)

func TestScaledPrices(t *testing.T) {
	for _, tc := range []struct {
		input  string
		scaled int64
		ok     bool
	}{{"35", 3500, true}, {"35.5", 3550, true}, {"0.35", 35, true}, {"8.20", 820, true}, {"0", 0, true}, {"35,5", 0, false}, {"-1", 0, false}, {"1.123", 0, false}, {"NaN", 0, false}, {"1000001", 0, false}} {
		got, ok := scaledRate(&gen.TariffRate{Value: tc.input, Unit: "ct/kWh"})
		if ok != tc.ok || (ok && got.Int64 != tc.scaled) {
			t.Fatal(tc, got, ok)
		}
		if ok {
			again, valid := scaledRate(wireRate(got))
			if !valid || again != got {
				t.Fatal(got, again)
			}
		}
	}
	unknown, ok := scaledRate(nil)
	if !ok || unknown.Valid {
		t.Fatal(unknown)
	}
}
func TestSettingsTariffsPersistenceScopeAndAtomicity(t *testing.T) {
	h := setup(t)
	owner := mustCookie(t, h.login(testKey("first"), nil, false))
	other := mustCookie(t, h.login(testKey("other"), nil, false))
	isolated := mustCookie(t, h.login(testKey("second"), nil, false))
	var ids []gen.Installation
	if err := json.Unmarshal(h.request("GET", "/v1/installations", "", owner).Body.Bytes(), &ids); err != nil || len(ids) != 1 {
		t.Fatal(err)
	}
	base := "/v1/installations/" + ids[0].Id.String()
	prices := `{"timezone":"Europe/Berlin","tariffs":[{"start":"2000-01-01T00:00:00Z","end":"2026-10-15T00:00:00Z","importRate":{"value":"35.5","unit":"ct/kWh"}},{"start":"2026-10-15T00:00:00Z","end":null,"importRate":{"value":"40","unit":"ct/kWh"},"exportRate":{"value":"8.2","unit":"ct/kWh"}}]}`
	settings := `{"name":"Dachgarten","thresholds":[{"id":"batteryEmptyPercent","value":10,"unit":"%"},{"id":"batteryFullPercent","value":95,"unit":"%"}]}`
	for _, route := range []struct{ suffix, body string }{{"tariffs", prices}, {"settings", settings}} {
		path := base + "/" + route.suffix
		mustStatus(t, h.request("PUT", path, route.body, owner), 200, "")
		before := h.request("GET", path, "", owner)
		if before.Header().Get("Cache-Control") != "no-store" {
			t.Fatal(before.Header())
		}
		for _, method := range []string{"GET", "PUT"} {
			mustStatus(t, h.request(method, path, route.body, other), 404, "not_found")
			mustStatus(t, h.request(method, path, route.body, isolated), 403, "continuity_required")
		}
		if after := h.request("GET", path, "", owner); after.Body.String() != before.Body.String() {
			t.Fatal(after.Body.String())
		}
	}
	before := h.request("GET", base+"/tariffs", "", owner).Body.String()
	overlap := strings.Replace(prices, "2026-10-15T00:00:00Z\",\"end\":null", "2026-10-14T00:00:00Z\",\"end\":null", 1)
	mustStatus(t, h.request("PUT", base+"/tariffs", overlap, owner), 409, "tariff_overlap")
	if after := h.request("GET", base+"/tariffs", "", owner).Body.String(); before != after {
		t.Fatal("overlap changed prices", after)
	}
	// The DB itself rejects an overlapping range independently of the HTTP validator.
	_, err := h.db.ExecContext(t.Context(), `INSERT INTO tariff(account_id,installation_id,valid_from) SELECT account_id,id,'2026-10-20T00:00:00Z'::timestamptz FROM installation WHERE id=$1`, ids[0].Id)
	var pg *pgconn.PgError
	if !errors.As(err, &pg) || pg.Code != "23P01" {
		t.Fatal("missing exclusion constraint", err)
	}
	for _, bad := range []string{strings.Replace(prices, "35.5", "35.555", 1), strings.Replace(prices, "ct/kWh", "EUR", 1), strings.Replace(prices, "2026-10-15T00:00:00Z", "1999-01-01T00:00:00Z", 1)} {
		mustStatus(t, h.request("PUT", base+"/tariffs", bad, owner), 400, "invalid_request")
	}
	for _, bad := range []string{`{"name":"","thresholds":[]}`, `{"name":"X","thresholds":[{"id":"unknown","value":10,"unit":"%"}]}`, `{"name":"X","thresholds":[{"id":"batteryEmptyPercent","value":100,"unit":"%"}]}`} {
		mustStatus(t, h.request("PUT", base+"/settings", bad, owner), 400, "invalid_request")
	}
	prefs := `{"language":"en","theme":"dark","displayMode":"analysis","homeLayout":[{"cardId":"month","visible":false}],"dismissedHints":["settings-storage"],"offerDeclinedUntil":"2027-01-01T00:00:00Z"}`
	mustStatus(t, h.request("PUT", "/v1/preferences", prefs, owner), 200, "")
	mustStatus(t, h.request("POST", "/v1/auth/logout", "", owner), 204, "")
	owner = mustCookie(t, h.login(testKey("first"), nil, false))
	for suffix, want := range map[string]string{"/tariffs": "35.50", "/settings": "Dachgarten"} {
		r := h.request("GET", base+suffix, "", owner)
		if r.Code != 200 || !strings.Contains(r.Body.String(), want) {
			t.Fatal(r.Code, r.Body.String())
		}
	}
	if result := h.request("GET", "/v1/preferences", "", owner); !strings.Contains(result.Body.String(), "settings-storage") || !strings.Contains(result.Body.String(), "analysis") {
		t.Fatal(result.Body.String())
	}
	if names := h.request("GET", "/v1/installations", "", owner); !strings.Contains(names.Body.String(), "Dachgarten") {
		t.Fatal(names.Body.String())
	}
	if names := h.request("GET", "/v1/installations", "", isolated); strings.Contains(names.Body.String(), "Dachgarten") {
		t.Fatal("isolated name leak")
	}
	// Authorized prices feed the engine; unknown key on the same UUID sees no money.
	path := base + "/kpis?period=month&date=2026-10-01&ids=G01,G02"
	for _, tc := range []struct {
		key    string
		priced bool
	}{{"owner", true}, {"isolated", false}} {
		cookie := owner
		if !tc.priced {
			cookie = isolated
		}
		w := h.request("GET", path, "", cookie)
		var out analytics.Response
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &out) != nil {
			t.Fatal(w.Code, w.Body.String())
		}
		if (out.Results[0].Result.Value != nil) != tc.priced {
			t.Fatal(tc.key, fmt.Sprint(out))
		}
		if tc.priced && (out.Money == nil || len(out.Money.Rows) != 3 || len(out.Money.Months) != 1) {
			t.Fatal(out.Money)
		}
	}
	// Verify a same-account session that loses this installation cannot read settings.
	h.scopes[testKey("first")] = []string{b}
	if _, err = h.db.ExecContext(t.Context(), "UPDATE session SET scope_checked_at=now()-interval '16 minutes'"); err != nil {
		t.Fatal(err)
	}
	mustStatus(t, h.request("GET", base+"/settings", "", owner), 403, "scope_revoked")
}

func TestThresholdPairsAndNightValidation(t *testing.T) {
	for _, tc := range []struct {
		raw   string
		valid bool
	}{
		{`{"thresholds":[]}`, true},
		{`{"thresholds":[{"id":"nightStartMinute","unit":"min","value":1320},{"id":"nightEndMinute","unit":"min","value":360}]}`, true},
		{`{"thresholds":[{"id":"nightStartMinute","unit":"min","value":0},{"id":"nightEndMinute","unit":"min","value":60}]}`, true},
		{`{"thresholds":[{"id":"nightStartMinute","unit":"min","value":1440},{"id":"nightEndMinute","unit":"min","value":360}]}`, false},
		{`{"thresholds":[{"id":"nightStartMinute","unit":"min","value":360},{"id":"nightEndMinute","unit":"min","value":360}]}`, false},
		{`{"thresholds":[{"id":"nightStartMinute","unit":"min","value":1.5},{"id":"nightEndMinute","unit":"min","value":360}]}`, false},
		{`{"thresholds":[{"id":"batteryEmptyPercent","unit":"%","value":5}]}`, false},
		{`{"thresholds":[{"id":"nightStartMinute","unit":"min","value":1320}]}`, false},
	} {
		var value gen.Settings
		if err := json.Unmarshal([]byte(tc.raw), &value); err != nil {
			t.Fatal(err)
		}
		thresholds, valid := settingThresholds(value)
		if valid != tc.valid {
			t.Fatal(tc.raw, valid)
		}
		if valid && len(value.Thresholds) > 0 && thresholds.NightStart == "" {
			t.Fatal(thresholds)
		}
	}
}
