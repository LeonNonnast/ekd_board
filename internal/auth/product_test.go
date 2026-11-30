package auth

import (
	"encoding/json"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/LeonNonnast/ekd_board/internal/api/gen"
	"github.com/LeonNonnast/ekd_board/internal/provider"
)

func TestDaySeriesNativeIntervals(t *testing.T) {
	for _, date := range []string{"2026-03-29", "2026-10-25", "2026-11-30"} {
		q := provider.Query{Period: provider.Day, LocalDate: date}
		from, to, _ := provider.Bounds(q)
		value := 500.0
		samples := []provider.Sample{}
		for start := from; start.Before(to); start = start.Add(time.Hour) {
			samples = append(samples, provider.Sample{From: start, To: start.Add(time.Hour), Value: &value, Quality: provider.Complete})
		}
		data := provider.Data{Series: []provider.Series{{Channel: provider.PV, Unit: provider.WattHour, Samples: samples}}}
		result := daySeries(data, []string{"pv", "grid_import"}, from, to)
		total := result.Series[0].Total
		if total.Value == nil || *total.Value != float32(500*to.Sub(from).Hours()) || total.Coverage.Ratio != 1 || total.Quality != "complete" {
			t.Fatalf("%s: %+v", date, total)
		}
		if missing := result.Series[1].Total; missing.Value != nil || missing.Quality != "unavailable" {
			t.Fatal(missing)
		}
		// No extrapolation or proportional splitting of an unfinished native bucket.
		partial := daySeries(data, []string{"pv"}, from, from.Add(90*time.Minute)).Series[0].Total
		if partial.Value == nil || *partial.Value != 500 || partial.Quality != "partial" || partial.Coverage.ValidSeconds != 3600 {
			t.Fatal(partial)
		}
		samples[0].Value = nil
		samples[0].Quality = provider.UnavailableQuality
		gap := daySeries(data, []string{"pv"}, from, to).Series[0].Total
		if gap.Quality != "partial" || gap.Coverage.ValidSeconds != float32(to.Sub(from).Seconds()-3600) {
			t.Fatal(gap)
		}
		samples[1].From = from // overlap invalidates the whole aggregate
		invalid := daySeries(data, []string{"pv"}, from, to).Series[0].Total
		if invalid.Quality != "invalid" || invalid.Value != nil || invalid.Coverage.ValidSeconds != 0 {
			t.Fatal(invalid)
		}
	}
}
func TestPreferencesAccountIsolation(t *testing.T) {
	h := setup(t)
	owner := mustCookie(t, h.login(testKey("first"), nil, false))
	other := mustCookie(t, h.login(testKey("other"), nil, false))
	isolated := mustCookie(t, h.login(testKey("second"), nil, false))
	path := "/v1/preferences"
	initial := h.request("GET", path, "", owner)
	if initial.Code != 200 {
		t.Fatal(initial.Body.String())
	}
	var prefs gen.Preferences
	if err := json.Unmarshal(initial.Body.Bytes(), &prefs); err != nil {
		t.Fatal(err)
	}
	yes := true
	prefs.ArrivalDismissed = &yes
	raw, _ := json.Marshal(prefs)
	saved := h.request("PUT", path, string(raw), owner)
	if saved.Code != 200 {
		t.Fatal(saved.Code, saved.Body.String())
	}
	result := h.request("GET", path, "", owner)
	if err := json.Unmarshal(result.Body.Bytes(), &prefs); err != nil || prefs.ArrivalDismissed == nil || !*prefs.ArrivalDismissed {
		t.Fatal(result.Body.String())
	}
	no := false
	prefs.ArrivalDismissed = &no
	stale, _ := json.Marshal(prefs)
	monotonic := h.request("PUT", path, string(stale), owner)
	if err := json.Unmarshal(monotonic.Body.Bytes(), &prefs); err != nil || prefs.ArrivalDismissed == nil || !*prefs.ArrivalDismissed {
		t.Fatal(monotonic.Body.String())
	}
	fresh := h.request("GET", path, "", other)
	if err := json.Unmarshal(fresh.Body.Bytes(), &prefs); err != nil || prefs.ArrivalDismissed == nil || *prefs.ArrivalDismissed {
		t.Fatal(fresh.Body.String())
	}
	mustStatus(t, h.request("GET", path, "", isolated), 403, "continuity_required")
	mustStatus(t, h.request("PUT", path, string(raw), isolated), 403, "continuity_required")
	mustStatus(t, h.request("PUT", path, `{"language":"xx"}`, owner), 400, "invalid_request")
}

func TestDaySeriesRoutesScopeAndIsolatedLive(t *testing.T) {
	h := setup(t)
	owner := mustCookie(t, h.login(testKey("first"), nil, false))
	other := mustCookie(t, h.login(testKey("other"), nil, false))
	isolated := mustCookie(t, h.login(testKey("second"), nil, false))
	var ids []gen.Installation
	if err := json.Unmarshal(h.request("GET", "/v1/installations", "", owner).Body.Bytes(), &ids); err != nil || len(ids) != 1 {
		t.Fatal(err, ids)
	}
	loc, _ := time.LoadLocation("Europe/Berlin")
	date := time.Now().In(loc).AddDate(0, 0, -1).Format("2006-01-02")
	path := "/v1/installations/" + ids[0].Id.String() + "/series?period=day&date=" + url.QueryEscape(date) + "&channels=pv,total_load,grid_import,grid_export"
	result := h.request("GET", path, "", owner)
	if result.Code != 200 || result.Header().Get("Cache-Control") != "no-store" {
		t.Fatal(result.Code, result.Body.String())
	}
	var data gen.Series
	if err := json.Unmarshal(result.Body.Bytes(), &data); err != nil || len(data.Series) != 4 || data.Series[0].Total == nil || data.Series[0].Total.Value == nil || data.Series[0].Total.Quality != "complete" {
		t.Fatal(err, result.Body.String())
	}
	mustStatus(t, h.request("GET", path, "", other), 404, "not_found")
	// The unknown key can retrieve fresh provider readings, without stored settings.
	if live := h.request("GET", path, "", isolated); live.Code != 200 {
		t.Fatal(live.Code, live.Body.String())
	}
	mustStatus(t, h.request("GET", path+",unsupported", "", owner), 400, "invalid_request")
	mustStatus(t, h.request("GET", strings.Replace(path, "period=day", "period=year", 1), "", owner), 400, "invalid_request")
}
