package kpi

import (
	seed "github.com/LeonNonnast/ekd_board/kpi"
	"testing"
	"time"
)

func starting(t *testing.T) *Catalog {
	t.Helper()
	sources, err := seed.Sources()
	if err != nil {
		t.Fatal(err)
	}
	c, err := Compile(t.Context(), sources)
	if err != nil {
		t.Fatal(err)
	}
	return c
}
func TestMoneyTariffChangeAndMissingPrices(t *testing.T) {
	c := starting(t)
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	end := start.Add(time.Hour)
	value := 250.0
	bundle := Bundle{"grid_import": {{Start: start, End: start.Add(30 * time.Minute), Value: &value, Status: "complete"}, {Start: start.Add(30 * time.Minute), End: end, Value: &value, Status: "complete"}}}
	ec := EvalContext{Start: start, End: end, DataAsOf: end, Timezone: "Europe/Berlin", Tariffs: map[string][]Tariff{"import": {{start, start.Add(30 * time.Minute), "30"}, {start.Add(30 * time.Minute), end, "40"}}}}
	check := func(value any, status string, coverage float64) {
		t.Helper()
		got, err := c.Evaluate(t.Context(), "G01@1", bundle, ec)
		if err != nil || got.Value != value || got.Status != status || got.Coverage != coverage {
			t.Fatalf("%+v %v", got, err)
		}
	}
	check("0.175000", "complete", 1)
	ec.Tariffs["import"] = ec.Tariffs["import"][:1]
	check(nil, "unavailable", .5)
	omitted, err := c.Evaluate(t.Context(), "G01@1", bundle, ec)
	if err != nil || len(omitted.OmittedIntervals) != 1 || omitted.OmittedIntervals[0].Reason != "missing_price" || !omitted.OmittedIntervals[0].Start.Equal(start.Add(30*time.Minute)) {
		t.Fatal(omitted, err)
	}

	// Explicit lower minimum is not silently selected by the kernel.
	ec.Tariffs["import"] = []Tariff{{start, start.Add(15 * time.Minute), "30"}, {start.Add(15 * time.Minute), end, "40"}}
	check(nil, "unavailable", .5)
	ec.Tariffs["import"] = []Tariff{{start, end, "0.123456"}}
	check("0.000617", "complete", 1)
	ec.Tariffs["import"] = []Tariff{{start, end, "-30"}}
	check("-0.150000", "complete", 1)
	ec.Tariffs["import"] = []Tariff{{start, end, "NaN"}}
	check(nil, "invalid", 1)
	ec.Tariffs["import"] = []Tariff{{start, end, "30"}, {start, end, "40"}}
	check(nil, "invalid", 1)
	ec.Tariffs = nil
	check(nil, "unavailable", 0)
}
func TestNightAndDailyAverageDST(t *testing.T) {
	c := starting(t)
	loc, _ := time.LoadLocation("Europe/Berlin")
	for _, date := range []string{"2026-03-29", "2026-10-25"} {
		at, err := time.ParseInLocation("2006-01-02", date, loc)
		if err != nil {
			t.Fatal(err)
		}
		period, err := LocalPeriod(at, "Europe/Berlin", "day")
		if err != nil {
			t.Fatal(err)
		}
		from, to := period.Start, period.End
		ec := EvalContext{Start: from, End: to, DataAsOf: to, Timezone: "Europe/Berlin"}
		value := 1000.0
		points := []Interval{}
		for start := from; start.Before(to); start = start.Add(time.Hour) {
			points = append(points, Interval{Start: start, End: start.Add(time.Hour), Value: &value, Status: "complete"})
		}
		bundle := Bundle{"total_load": points}
		hours := to.Sub(from).Hours()
		for key, want := range map[string]float64{"E08@1": hours - 16, "E07@1": 1, "E07_DAY@1": hours} {
			got, err := c.Evaluate(t.Context(), key, bundle, ec)
			if err != nil || got.Value != want || got.Status != "complete" || got.Coverage != 1 {
				t.Fatalf("%s %s: %+v %v", date, key, got, err)
			}
		}
		// Missing daytime readings do not invent missing night measurements.
		for i := range points {
			if points[i].Start.In(loc).Hour() == 12 {
				points[i].Value = nil
				points[i].Status = "unavailable"
			}
		}
		got, err := c.Evaluate(t.Context(), "E08@1", bundle, ec)
		if err != nil || got.Status != "complete" || got.Coverage != 1 {
			t.Fatal(got, err)
		}
	}
}

func TestScopedObservationsCannotMixCoverage(t *testing.T) {
	for _, formula := range []string{`toKWh(nightEnergy(energy, "22:00", "06:00")) + toKWh(sumEnergy(energy))`, `toKWh(nightEnergy(energy, "22:00", "06:00") + sumEnergy(energy))`} {
		raw := alter(t, source(t, "e01"), func(d map[string]any) {
			d["formula"] = formula
			d["inputs"] = map[string]any{"energy": map[string]any{"channel": "pv", "kind": "energy", "unit": "Wh"}}
		})
		if _, err := Compile(t.Context(), [][]byte{raw}); err == nil {
			t.Fatal("mixed window coverage accepted")
		}
	}
}

func TestTariffChangeMidMonthExactTotal(t *testing.T) {
	c := starting(t)
	loc, _ := time.LoadLocation("Europe/Berlin")
	start := time.Date(2026, 10, 1, 0, 0, 0, 0, loc).UTC()
	change := time.Date(2026, 10, 15, 0, 0, 0, 0, loc).UTC()
	end := time.Date(2026, 11, 1, 0, 0, 0, 0, loc).UTC()
	value := 1000.0
	points := []Interval{}
	for at := start; at.Before(end); at = at.Add(time.Hour) {
		points = append(points, Interval{Start: at, End: at.Add(time.Hour), Value: &value, Status: "complete"})
	}
	ec := EvalContext{Start: start, End: end, DataAsOf: end, Timezone: "Europe/Berlin", Tariffs: map[string][]Tariff{"import": {{start, change, "35.5"}, {change, end, "40"}}}}
	result, err := c.Evaluate(t.Context(), "G01@1", Bundle{"grid_import": points}, ec)
	// 336 h × 0.355 EUR + 409 h × 0.40 EUR (25-hour DST day).
	if err != nil || result.Value != "282.880000" || result.Status != "complete" {
		t.Fatal(result, err)
	}
}

func TestObservedWindowDSTNullsAndMajority(t *testing.T) {
	c := starting(t)
	loc, _ := time.LoadLocation("Europe/Berlin")
	for _, date := range []string{"2026-03-25", "2026-10-21"} {
		start, _ := time.ParseInLocation("2006-01-02", date, loc)
		end := start.AddDate(0, 0, 10)
		ec := EvalContext{Start: start.UTC(), End: end.UTC(), DataAsOf: end.UTC(), Timezone: "Europe/Berlin"}
		bundle := Bundle{"grid_export": {}}
		for at := start; at.Before(end); at = at.Add(time.Hour) {
			v := 0.0
			if at.In(loc).Hour() == 12 {
				v = 10
			}
			bundle["grid_export"] = append(bundle["grid_export"], Interval{Start: at.UTC(), End: at.Add(time.Hour).UTC(), Value: &v, Status: "complete"})
		}
		result, err := c.Evaluate(t.Context(), "O01@1", bundle, ec)
		if err != nil || result.Status != "complete" || result.Coverage != 1 {
			t.Fatal(date, result, err)
		}
		value, ok := result.Value.(map[string]float64)
		if !ok || value["min"] != 12 || value["max"] != 13 {
			t.Fatal(result)
		}
		// Unknown never counts as zero or as an observed day.
		for i := range bundle["grid_export"] {
			if bundle["grid_export"][i].Start.In(loc).Hour() == 12 {
				bundle["grid_export"][i].Value = nil
			}
		}
		result, err = c.Evaluate(t.Context(), "O01@1", bundle, ec)
		if err != nil || result.Value != nil || result.Status != "unavailable" {
			t.Fatal(result, err)
		}
	}
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, loc)
	ec := EvalContext{Start: start.UTC(), End: start.AddDate(0, 0, 6).UTC(), DataAsOf: start.AddDate(0, 0, 6).UTC(), Timezone: "Europe/Berlin"}
	bundle := Bundle{"grid_export": {}}
	for at := ec.Start; at.Before(ec.End); at = at.Add(time.Hour) {
		v := 1.0
		bundle["grid_export"] = append(bundle["grid_export"], Interval{Start: at, End: at.Add(time.Hour), Value: &v, Status: "complete"})
	}
	result, err := c.Evaluate(t.Context(), "O01@1", bundle, ec)
	if err != nil || result.Value != nil || result.Status != "unavailable" {
		t.Fatal("six days invent a pattern", result, err)
	}
}

func TestObservedWindowUsesLocalHourInHalfHourZone(t *testing.T) {
	c := starting(t)
	loc, _ := time.LoadLocation("Asia/Kolkata")
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, loc)
	ec := EvalContext{Start: start.UTC(), End: start.AddDate(0, 0, 7).UTC(), DataAsOf: start.AddDate(0, 0, 7).UTC(), Timezone: "Asia/Kolkata"}
	bundle := Bundle{"grid_export": {}}
	for at := ec.Start; at.Before(ec.End); at = at.Add(time.Hour) {
		v := 0.0
		if at.In(loc).Hour() == 12 {
			v = 10
		}
		bundle["grid_export"] = append(bundle["grid_export"], Interval{Start: at, End: at.Add(time.Hour), Value: &v, Status: "complete"})
	}
	result, err := c.Evaluate(t.Context(), "O01@1", bundle, ec)
	if err != nil || result.Status != "complete" || result.Coverage != 1 {
		t.Fatal(result, err)
	}
	value, ok := result.Value.(map[string]float64)
	if !ok || value["min"] != 12 || value["max"] != 13 {
		t.Fatal(result)
	}
}
