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

func TestMonthlyDailyResultsReuseOneSOCReadAcrossDST(t *testing.T) {
	snap := catalog(t)
	for _, date := range []string{"2026-03-01", "2026-10-01"} {
		q := provider.Query{Kind: provider.Work, Scope: provider.Common, Period: provider.Month, LocalDate: date, Resolution: "60m"}
		from, to, err := provider.Bounds(q)
		if err != nil {
			t.Fatal(err)
		}
		calls := 0
		inputs := snap.Catalog.Inputs("B05@1")
		for ch, input := range snap.Catalog.Inputs("B04@1") {
			inputs[ch] = input
		}
		// Populate exact synthetic intervals to verify local-day slicing and null gaps.
		source := ReadFunc(func(_ context.Context, got provider.Query) (provider.Data, error) {
			calls++
			if got.Scope != provider.SOC || got.Period != provider.Month {
				t.Fatal(got)
			}
			series := provider.Series{Channel: provider.BatterySOC, Unit: provider.Percent}
			value := 50.0
			for start := from; start.Before(to); start = start.Add(15 * time.Minute) {
				series.Samples = append(series.Samples, provider.Sample{From: start, To: start.Add(15 * time.Minute), Value: &value, Quality: provider.Complete})
			}
			return provider.Data{FetchedAt: to, Series: []provider.Series{series}}, nil
		})
		data, err := Read(t.Context(), source, q, inputs)
		if err != nil {
			t.Fatal(err)
		}
		ec := Context(data, from, to)
		days, err := DailyResults(t.Context(), snap, []string{"B05"}, data, ec)
		if err != nil || calls != 1 || len(days) != 31 {
			t.Fatal(err, calls, len(days))
		}
		foundDST := false
		for _, day := range days {
			result := day.Results[0].Result
			if result.Quality != "complete" || result.Value == nil {
				t.Fatal(day)
			}
			seconds := result.Coverage.RequestedSeconds
			if seconds == 23*3600 || seconds == 25*3600 {
				foundDST = true
			}
		}
		if !foundDST {
			t.Fatal("DST day missing")
		}
		// Even a fully padded provider month must not turn a running day into
		// a complete day or expose future readings.
		running := ec
		running.End = from.Add(12 * time.Hour)
		runningDays, runningErr := DailyResults(t.Context(), snap, []string{"B05"}, data, running)
		if runningErr != nil || len(runningDays) != 1 || runningDays[0].Results[0].Result.Value != nil || runningDays[0].Results[0].Result.Quality != "unavailable" {
			t.Fatal(runningErr, runningDays)
		}
		// An absent final interval makes the last day unavailable, not zero or full.
		data[0].Series[0].Samples = data[0].Series[0].Samples[:len(data[0].Series[0].Samples)-8]
		days, err = DailyResults(t.Context(), snap, []string{"B05"}, data, ec)
		if err != nil || days[30].Results[0].Result.Value != nil {
			t.Fatal(err, days[30])
		}
	}
}

func TestNightOverrideChangesEnergyWithoutLosingDefinitionDefaults(t *testing.T) {
	snap := catalog(t)
	from, to, err := provider.Bounds(provider.Query{Period: provider.Day, LocalDate: "2026-01-01"})
	if err != nil {
		t.Fatal(err)
	}
	value := 1000.0
	series := provider.Series{Channel: provider.TotalLoad, Unit: provider.WattHour}
	for start := from; start.Before(to); start = start.Add(time.Hour) {
		series.Samples = append(series.Samples, provider.Sample{From: start, To: start.Add(time.Hour), Value: &value, Quality: provider.Complete})
	}
	data := []provider.Data{{FetchedAt: to, Series: []provider.Series{series}}}
	ec := Context(data, from, to)
	baseline, err := Evaluate(t.Context(), snap, []string{"E08"}, data, ec)
	if err != nil || baseline.Results[0].Result.Value != float64(8) {
		t.Fatal(err, baseline)
	}
	ec.Thresholds = &kpi.Thresholds{NightStart: "21:00", NightEnd: "06:00"}
	ec.ConfigurationVersion = "synthetic-night-override-v1"
	changed, err := Evaluate(t.Context(), snap, []string{"E08"}, data, ec)
	if err != nil || changed.Results[0].Result.Value != float64(9) || changed.Results[0].Result.Quality != "complete" {
		t.Fatal(err, changed)
	}
}
