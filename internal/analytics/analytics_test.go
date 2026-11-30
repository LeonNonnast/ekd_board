package analytics

import (
	"context"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/LeonNonnast/ekd_board/internal/kpi"
	"github.com/LeonNonnast/ekd_board/internal/provider"
	"github.com/LeonNonnast/ekd_board/internal/provider/ekd"
	"github.com/LeonNonnast/ekd_board/internal/provider/sim"
	seed "github.com/LeonNonnast/ekd_board/kpi"
)

func catalog(t *testing.T) Snapshot {
	t.Helper()
	sources, err := seed.Sources()
	if err != nil {
		t.Fatal(err)
	}
	c, err := kpi.Compile(t.Context(), sources)
	if err != nil {
		t.Fatal(err)
	}
	return Snapshot{c, c.Definitions()}
}
func TestFixtureTotalsWithinTenthWh(t *testing.T) {
	snap := catalog(t)
	path := filepath.Join("..", "..", "tests", "fixtures", "ekd")
	raw, err := os.ReadFile(filepath.Join(path, "history_common_work_day_default.json"))
	if err != nil {
		t.Fatal(err)
	}
	q := provider.Query{Kind: provider.Work, Scope: provider.Common, Period: provider.Day, LocalDate: "2015-11-29", Resolution: "60m"}
	data, err := ekd.ParseHistory(raw, q)
	if err != nil {
		t.Fatal(err)
	}
	from, to, _ := provider.Bounds(q)
	data.FetchedAt = to
	raw, err = os.ReadFile(filepath.Join(path, "total_common_work_day.json"))
	if err != nil {
		t.Fatal(err)
	}
	totals := map[string]float64{}
	if err = json.Unmarshal(raw, &totals); err != nil {
		t.Fatal(err)
	}
	ids := []string{"E01", "E02", "E03", "E04", "B01", "B02"}
	out, err := Evaluate(t.Context(), snap, ids, []provider.Data{data}, Context([]provider.Data{data}, from, to))
	if err != nil {
		t.Fatal(err)
	}
	fields := []string{"generation", "consumption", "gridDraw", "gridFeed", "batteryFeed", "batteryDraw"}
	for i, r := range out.Results {
		v, ok := r.Result.Value.(float64)
		if !ok || r.Result.Quality != "complete" || math.Abs(v*1000-totals[fields[i]]) > .1 {
			t.Fatalf("%s: %+v vs %v", r.ID, r.Result, totals[fields[i]])
		}
	}
	if out.Conclusion.Key != "history.energy" {
		t.Fatal(out.Conclusion)
	}
}
func TestSimulatorPeriodsAndSentenceProvenance(t *testing.T) {
	snap := catalog(t)
	for _, profile := range []sim.Profile{sim.PVOnly, sim.PVBattery, sim.AllDevices, sim.Night, sim.Gap} {
		simulator, err := sim.New(sim.Config{Profile: profile, Seed: 17, Now: time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)})
		if err != nil {
			t.Fatal(err)
		}
		installations, err := simulator.ListInstallations(t.Context(), provider.Conditional{})
		if err != nil {
			t.Fatal(err)
		}
		for _, period := range []provider.Period{provider.Day, provider.Week, provider.Month, provider.Year} {
			q := provider.Query{Kind: provider.Work, Scope: provider.Common, Period: period, LocalDate: "2026-10-25", Resolution: "60m"}
			d, err := simulator.History(t.Context(), installations.Items[0].ID, q, provider.Conditional{})
			if err != nil {
				t.Fatal(err)
			}
			from, to, _ := provider.Bounds(q)
			ec := Context([]provider.Data{d}, from, to)
			out, err := Evaluate(t.Context(), snap, []string{"E01", "E03", "E09_NOT_GRID"}, []provider.Data{d}, ec)
			if err != nil {
				t.Fatal(err)
			}
			// Production cannot assert the missing measurement-boundary evidence.
			if out.Results[2].Result.Value != nil {
				t.Fatal("unconfirmed share escaped")
			}
			if (profile != sim.Gap && out.Conclusion.Key != "history.energy") || (profile == sim.Gap && out.Conclusion.Key != "history.energyPartial" && out.Conclusion.Key != "history.unavailable") {
				t.Fatalf("%s/%s: %+v", profile, period, out)
			}
			for _, value := range out.Conclusion.Values {
				found := false
				for _, r := range out.Results {
					if r.Result.Value == value && (r.Result.Quality == "complete" || r.Result.Quality == "partial") {
						found = true
					}
				}
				if !found {
					t.Fatal("sentence calculated a value")
				}
			}
		}
	}
	// Synthetic, explicitly confirmed boundary, with no frontend complement.
	results := []Result{{ID: "E09_NOT_GRID", Result: Measurement{Value: 80.0, Quality: "complete"}}}
	sentence := Conclusion(results)
	if sentence.Key != "history.notFromGrid" || sentence.Values["percent"] != results[0].Result.Value {
		t.Fatal(sentence)
	}
	results[0].Result.Quality = "partial"
	if Conclusion(results).Key != "history.unavailable" {
		t.Fatal("partial share sentence")
	}
}
func TestReadMinimalEndpointPlan(t *testing.T) {
	seen := []provider.Query{}
	source := ReadFunc(func(_ context.Context, q provider.Query) (provider.Data, error) {
		seen = append(seen, q)
		return provider.Data{}, nil
	})
	inputs := map[string]kpi.Input{"a": {Channel: "pv", Kind: "energy", Unit: "Wh"}, "b": {Channel: "grid_import", Kind: "energy", Unit: "Wh"}}
	if _, err := Read(t.Context(), source, provider.Query{Period: provider.Year}, inputs); err != nil || len(seen) != 1 || seen[0].Scope != provider.Common || seen[0].Kind != provider.Work || seen[0].Period != provider.Year {
		t.Fatal(seen, err)
	}
	inputs["c"] = kpi.Input{Channel: "pv", Kind: "power", Unit: "W"}
	inputs["d"] = kpi.Input{Channel: "wallbox", Kind: "energy", Unit: "Wh"}
	seen = nil
	if _, err := Read(t.Context(), source, provider.Query{}, inputs); err != nil || len(seen) != 3 {
		t.Fatal(seen, err)
	}
}

func TestMoneyBreakdownUsesSameExactEngine(t *testing.T) {
	snap := catalog(t)
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	end := start.Add(time.Hour)
	change := start.Add(30 * time.Minute)
	value := 250.0
	data := []provider.Data{{FetchedAt: end, Series: []provider.Series{{Channel: provider.GridImport, Unit: provider.WattHour, Samples: []provider.Sample{{From: start, To: change, Value: &value, Quality: provider.Complete}, {From: change, To: end, Value: &value, Quality: provider.Complete}}}}}}
	ec := Context(data, start, end)
	ec.Tariffs = map[string][]kpi.Tariff{"import": {{Start: start, End: change, CentsPerKWh: "30"}, {Start: change, End: end, CentsPerKWh: "40"}}}
	details, err := MoneyBreakdown(t.Context(), snap, data, ec)
	if err != nil || len(details.Rows) != 2 || len(details.Months) != 1 {
		t.Fatal(details, err)
	}
	if details.Rows[0].Amount.Result.Value != "0.075000" || details.Rows[1].Amount.Result.Value != "0.100000" || details.Rows[0].Energy.Result.Value != 0.25 || details.Months[0].Results[0].Result.Value != "0.175000" || details.Months[0].Results[1].Result.Value != nil {
		t.Fatal(details)
	}
	ec.Tariffs["import"][0].End = start.Add(15 * time.Minute)
	ec.Tariffs["import"][1].Start = ec.Tariffs["import"][0].End
	details, err = MoneyBreakdown(t.Context(), snap, data, ec)
	if err != nil || details.Rows[0].Amount.Result.Value != nil || details.Months[0].Results[0].Result.Value != nil {
		t.Fatal(details, err)
	}
}
