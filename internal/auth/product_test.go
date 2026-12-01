package auth

import (
	"encoding/json"
	"github.com/LeonNonnast/ekd_board/internal/analytics"
	"github.com/LeonNonnast/ekd_board/internal/kpiregistry"
	"net/http/httptest"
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
	// Dismissals are monotone across stale full-document writes from another tab.
	hints := []string{"settings-storage"}
	prefs.DismissedHints = &hints
	raw, _ = json.Marshal(prefs)
	mustStatus(t, h.request("PUT", path, string(raw), owner), 200, "")
	mustStatus(t, h.request("PUT", path, string(stale), owner), 200, "")
	retained := h.request("GET", path, "", owner)
	if !strings.Contains(retained.Body.String(), "settings-storage") {
		t.Fatal(retained.Body.String())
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
	mustStatus(t, h.request("GET", strings.Replace(path, "period=day", "period=decade", 1), "", owner), 400, "invalid_request")
}

func TestKpiRoutesTenantsCacheAndPeriods(t *testing.T) {
	h := setup(t)
	owner := mustCookie(t, h.login(testKey("first"), nil, false))
	other := mustCookie(t, h.login(testKey("other"), nil, false))
	isolated := mustCookie(t, h.login(testKey("second"), nil, false))
	var ids []gen.Installation
	if err := json.Unmarshal(h.request("GET", "/v1/installations", "", owner).Body.Bytes(), &ids); err != nil || len(ids) != 1 {
		t.Fatal(err)
	}
	base := "/v1/installations/" + ids[0].Id.String()
	for _, route := range []string{"/kpis?period=day&date=2026-10-25&ids=E01,E02,E03,E04,E09_NOT_GRID", "/series?period=month&date=2026-10-25&channels=pv,total_load,grid_import"} {
		first := h.request("GET", base+route, "", owner)
		if first.Code != 200 || first.Header().Get("Cache-Control") != "no-store" {
			t.Fatal(first.Code, first.Body.String())
		}
		mustStatus(t, h.request("GET", base+route, "", other), 404, "not_found")
		// Cache access still has its own scope fence.
		mustStatus(t, h.request("GET", base+route, "", other), 404, "not_found")
		if live := h.request("GET", base+route, "", isolated); live.Code != 200 {
			t.Fatal(live.Code, live.Body.String())
		}
	}
	for _, period := range []string{"day", "week", "month", "year"} {
		response := h.request("GET", base+"/series?period="+period+"&date=2025-10-25&channels=pv,grid_import", "", owner)
		if response.Code != 200 {
			t.Fatal(response.Code, response.Body.String())
		}
		var series struct {
			Conclusion struct {
				Key string `json:"key"`
			}
			Series []struct {
				DefinitionHash string `json:"definitionHash"`
			}
		}
		if err := json.Unmarshal(response.Body.Bytes(), &series); err != nil || series.Conclusion.Key != "history.energy" || len(series.Series) != 2 || len(series.Series[0].DefinitionHash) != 64 {
			t.Fatal(err, response.Body.String())
		}
	}
	for _, query := range []string{"ids=unknown", "ids=E01,E01", "ids=", "ids=E01&date=bad"} {
		response := h.request("GET", base+"/kpis?period=day&date=2026-10-25&"+query, "", owner)
		mustStatus(t, response, 400, "invalid_request")
	}
	disabled := h.request("GET", base+"/kpis?period=day&date=2026-10-25&ids=E10,SAVINGS,RETURN", "", owner)
	if disabled.Code != 200 || !strings.Contains(disabled.Body.String(), `"value":null`) {
		t.Fatal(disabled.Code, disabled.Body.String())
	}
}

func TestLocalizedDefinitionsNoFormulas(t *testing.T) {
	h := setup(t)
	owner := mustCookie(t, h.login(testKey("first"), nil, false))
	prefs := `{"language":"en","theme":"system","displayMode":"simple","homeLayout":[]}`
	if w := h.request("PUT", "/v1/preferences", prefs, owner); w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	response := h.request("GET", "/v1/kpis/definitions", "", owner)
	if response.Code != 200 || response.Header().Get("Content-Language") != "en" {
		t.Fatal(response.Code, response.Body.String())
	}
	if strings.Contains(response.Body.String(), `"formula"`) || strings.Contains(response.Body.String(), "sumEnergy(") {
		t.Fatal("formula sent to frontend")
	}
	var definitions []struct {
		ID          string `json:"id"`
		Explanation struct {
			Name string `json:"name"`
		}
		Status string `json:"status"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &definitions); err != nil || len(definitions) != 29 {
		t.Fatal(err)
	}
	disabled := 0
	for _, d := range definitions {
		if d.Explanation.Name == "" {
			t.Fatal(d)
		}
		if d.Status == "disabled" {
			disabled++
		}
	}
	if disabled != 3 {
		t.Fatal(disabled)
	}
}

func TestKpiAPIUsesActivatedRegistrySnapshot(t *testing.T) {
	h := setup(t)
	owner := mustCookie(t, h.login(testKey("first"), nil, false))
	var ids []gen.Installation
	if err := json.Unmarshal(h.request("GET", "/v1/installations", "", owner).Body.Bytes(), &ids); err != nil || len(ids) != 1 {
		t.Fatal(err)
	}
	path := "/v1/installations/" + ids[0].Id.String() + "/kpis?period=day&date=2026-10-25&ids=E01"
	read := func() analytics.Response {
		t.Helper()
		w := h.request("GET", path, "", owner)
		var out analytics.Response
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &out) != nil {
			t.Fatal(w.Code, w.Body.String())
		}
		return out
	}
	before := read()
	raw := h.s.kpis.Source("E01@1")
	raw = []byte(strings.Replace(string(raw), "version: 1", "version: 2", 1))
	raw = []byte(strings.Replace(string(raw), "formula: toKWh(sumEnergy(energy))", "formula: 2.0 * toKWh(sumEnergy(energy))", 1))
	raw = []byte(strings.Replace(string(raw), "value: 0.5", "value: 1.0", 1))
	registry := kpiregistry.New(h.db)
	if _, err := registry.Import(t.Context(), [][]byte{raw}, false); err != nil {
		t.Fatal(err)
	}
	if _, err := registry.Activate(t.Context(), "E01", 2); err != nil {
		t.Fatal(err)
	}
	after := read()
	if len(before.Results) != 1 || len(after.Results) != 1 || before.Results[0].Result.Value == nil || after.Results[0].Result.Value.(float64) != 2*before.Results[0].Result.Value.(float64) || after.Results[0].DefinitionVersion != "2" || after.Results[0].DefinitionHash == before.Results[0].DefinitionHash {
		t.Fatal(before, after)
	}
	mustStatus(t, h.request("POST", "/v1/auth/logout", "", owner), 204, "")
	mustStatus(t, h.request("GET", path, "", owner), 401, "session_expired")
}

func TestDefinitionLanguageWeights(t *testing.T) {
	for header, want := range map[string]string{"": "de", "en-GB,en;q=0.8,de;q=0.9": "en", "en;q=0.2,de-DE;q=0.9": "de", "en;q=0,de": "de", "fr,en;q=0.8": "en", "en;q=invalid": "de"} {
		request := httptest.NewRequest("GET", "https://energy.example.test/v1/kpis/definitions", nil)
		request.Header.Set("Accept-Language", header)
		got, err := (&Service{}).definitionLanguage(request)
		if err != nil || got != want {
			t.Fatal(header, got, err)
		}
	}
}
