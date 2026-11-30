package kpi

import (
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"go.yaml.in/yaml/v3"
)

func source(t testing.TB, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("../../contracts/kpi/examples", name+".yaml"))
	if err != nil {
		t.Fatal(err)
	}
	return b
}
func alter(t testing.TB, b []byte, fn func(map[string]any)) []byte {
	t.Helper()
	var doc map[string]any
	if err := yaml.Unmarshal(b, &doc); err != nil {
		t.Fatal(err)
	}
	fn(doc)
	out, err := yaml.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return out
}
func compile(t testing.TB, b ...[]byte) *Catalog {
	t.Helper()
	c, err := Compile(context.Background(), b)
	if err != nil {
		t.Fatal(err)
	}
	return c
}
func instant(s string) time.Time { t, _ := time.Parse(time.RFC3339, s); return t }
func evalContext() EvalContext {
	return EvalContext{Start: instant("2026-01-01T00:00:00Z"), End: instant("2026-01-01T01:00:00Z"), Timezone: "Europe/Berlin", DataAsOf: instant("2026-01-01T01:00:00Z")}
}
func point(start, end time.Time, value float64) Interval {
	return Interval{Start: start, End: end, Value: &value, Status: "complete"}
}
func energyBundle() Bundle {
	c := evalContext()
	mid := c.Start.Add(30 * time.Minute)
	return Bundle{"pv": {point(c.Start, mid, 250), point(mid, c.End, 250)}}
}
func evaluate(t testing.TB, c *Catalog, key string, b Bundle, ec EvalContext) KpiResult {
	t.Helper()
	r, err := c.Evaluate(context.Background(), key, b, ec)
	if err != nil {
		t.Fatal(err)
	}
	return r
}
func TestExamplesAndQuality(t *testing.T) {
	c := compile(t, source(t, "e01"), source(t, "e09"), source(t, "b05"))
	ec := evalContext()
	r := evaluate(t, c, "E01@1", energyBundle(), ec)
	if r.Value != 0.5 || r.Coverage != 1 || r.Status != "complete" || r.Hash == "" {
		t.Fatalf("energy: %+v", r)
	}
	b := Bundle{"grid_import": {point(ec.Start, ec.End, 2)}, "total_load": {point(ec.Start, ec.End, 10)}}
	r = evaluate(t, c, "E09@1", b, ec)
	if r.Value != nil || r.Status != "unavailable" || r.Coverage != 1 {
		t.Fatalf("evidence: %+v", r)
	}
	ec.Evidence = map[string]bool{"grid_load_boundary": true}
	r = evaluate(t, c, "E09@1", b, ec)
	if r.Value != 20.0 {
		t.Fatalf("ratio: %+v", r)
	}
	zero := 0.0
	b["total_load"][0].Value = &zero
	r = evaluate(t, c, "E09@1", b, ec)
	if r.Value != nil || r.Status != "unavailable" || r.Coverage != 1 {
		t.Fatalf("denominator: %+v", r)
	}
	b = energyBundle()
	b["pv"][1].Value = nil
	r = evaluate(t, c, "E01@1", b, ec)
	if r.Status != "unavailable" || r.Coverage != 0.5 || r.Value != nil {
		t.Fatalf("null: %+v", r)
	}
	b = energyBundle()
	b["pv"][1].Status = "partial"
	r = evaluate(t, c, "E01@1", b, ec)
	if r.Status != "partial" || r.Value != 0.5 {
		t.Fatalf("partial: %+v", r)
	}
	for _, value := range []float64{math.NaN(), math.Inf(1), -1} {
		b = energyBundle()
		b["pv"][0].Value = &value
		r = evaluate(t, c, "E01@1", b, ec)
		if r.Status != "invalid" || r.Value != nil {
			t.Fatalf("invalid: %+v", r)
		}
	}
	b = energyBundle()
	b["pv"][1].Start = b["pv"][0].Start
	if r = evaluate(t, c, "E01@1", b, ec); r.Status != "invalid" {
		t.Fatal(r)
	}
	b = Bundle{"pv": {point(ec.Start, ec.End, 0)}}
	if r = evaluate(t, c, "E01@1", b, ec); r.Value != 0.0 || r.Status != "complete" {
		t.Fatal(r)
	}
}
func TestCommonWholeIntervals(t *testing.T) {
	b := alter(t, source(t, "e09"), func(d map[string]any) { d["quality"].(map[string]any)["minCoverage"] = 0.5 })
	c := compile(t, b)
	ec := evalContext()
	ec.Evidence = map[string]bool{"grid_load_boundary": true}
	mid := ec.Start.Add(30 * time.Minute)
	quarter := ec.Start.Add(15 * time.Minute)
	bundle := Bundle{"grid_import": {point(ec.Start, mid, 2), point(mid, ec.End, 3)}, "total_load": {point(ec.Start, quarter, 4), point(quarter, mid, 6)}}
	r := evaluate(t, c, "E09@1", bundle, ec)
	if r.Value != 20.0 || r.Coverage != 0.5 || r.Status != "partial" {
		t.Fatalf("common aggregation: %+v", r)
	}
	bundle["total_load"] = []Interval{point(quarter, ec.End, 10)}
	r = evaluate(t, c, "E09@1", bundle, ec)
	if r.Value != nil || r.Coverage != 0 {
		t.Fatalf("must not prorate: %+v", r)
	}
}
func TestSmallGap(t *testing.T) {
	c := compile(t, source(t, "e01"))
	ec := evalContext()
	b := Bundle{"pv": {point(ec.Start, ec.End.Add(-time.Minute), 500)}}
	r := evaluate(t, c, "E01@1", b, ec)
	if r.Value != 0.5 || math.Abs(r.Coverage-59.0/60) > 1e-12 || r.Status != "partial" {
		t.Fatal(r)
	}
}
func TestIntegrationAndDivision(t *testing.T) {
	b := alter(t, source(t, "e01"), func(d map[string]any) {
		in := d["inputs"].(map[string]any)["pv"].(map[string]any)
		in["kind"] = "power"
		in["unit"] = "W"
		in["integration"] = map[string]any{"method": "step_left", "maxGapSeconds": 1800}
		d["formula"] = `toKWh(integrate(pv, "step_left", 1800))`
		v := d["testVectors"].([]any)[0].(map[string]any)
		v["context"].(map[string]any)["end"] = "2026-01-01T00:30:00Z"
		v["inputs"].(map[string]any)["pv"] = []any{map[string]any{"start": "2026-01-01T00:00:00Z", "end": "2026-01-01T00:30:00Z", "value": 1000, "status": "complete"}}
		v["expected"].(map[string]any)["status"] = "partial"
	})
	c := compile(t, b)
	ec := evalContext()
	ec.End = ec.Start.Add(30 * time.Minute)
	r := evaluate(t, c, "E01@1", Bundle{"pv": {point(ec.Start, ec.End, 1000)}}, ec)
	if r.Value != 0.5 || r.Status != "partial" || r.Coverage != 1 {
		t.Fatal(r)
	}
	div := alter(t, source(t, "e01"), func(d map[string]any) {
		d["formula"] = "sumEnergy(pv) / 0.0"
		d["result"].(map[string]any)["unit"] = "Wh"
		e := d["testVectors"].([]any)[0].(map[string]any)["expected"].(map[string]any)
		e["value"] = nil
		e["status"] = "unavailable"
	})
	compile(t, div)
}
func TestRejectDefinitions(t *testing.T) {
	for _, tc := range []struct {
		name, code string
		mutate     func(map[string]any)
	}{
		{"syntax", "compile", func(d map[string]any) { d["formula"] = "sumEnergy(" }},
		{"unit", "unit_mismatch", func(d map[string]any) { d["formula"] = "sumEnergy(pv)" }},
		{"unknown", "unknown_reference", func(d map[string]any) { d["formula"] = "sumEnergy(missing)" }},
		{"macro", "unknown_reference", func(d map[string]any) { d["formula"] = "pv.map(x,x)" }},
		{"method", "compile", func(d map[string]any) { d["formula"] = "pv.size()" }},
		{"vector", "test_vector", func(d map[string]any) {
			d["testVectors"].([]any)[0].(map[string]any)["expected"].(map[string]any)["value"] = 99
		}},
		{"field", "schema", func(d map[string]any) { d["anything"] = true }},
		{"threshold", "threshold", func(d map[string]any) { d["thresholds"].(map[string]any)["nightEnd"] = "22:00" }},
		{"assumption", "unknown_reference", func(d map[string]any) {
			d["testVectors"].([]any)[0].(map[string]any)["confirmedAssumptions"] = []any{"unknown_code"}
		}},
		{"dependency", "unknown_reference", func(d map[string]any) {
			d["dependencies"] = []any{map[string]any{"alias": "kpi_missing", "id": "E99", "version": 1, "hash": strings.Repeat("0", 64)}}
		}},
		{"cycle", "cycle", func(d map[string]any) {
			d["dependencies"] = []any{map[string]any{"alias": "kpi_self", "id": "E01", "version": 1, "hash": strings.Repeat("0", 64)}}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := alter(t, source(t, "e01"), tc.mutate)
			_, err := Compile(context.Background(), [][]byte{b})
			var diag *Diagnostic
			if !errors.As(err, &diag) || diag.Code != tc.code {
				t.Fatalf("want %s, got %v", tc.code, err)
			}
		})
	}
	b := source(t, "e01")
	for _, bad := range [][]byte{append(append([]byte{}, b...), []byte("\nversion: 2\n")...), append(append([]byte{}, b...), []byte("\n---\nx: 1\n")...), []byte("x: &x [*x]"), []byte("x: !!str value"), []byte("x: .nan"), []byte(strings.Repeat("x", MaxDefinitionBytes+1))} {
		if _, err := Compile(context.Background(), [][]byte{bad}); err == nil {
			t.Fatal("accepted bad YAML")
		}
	}
}
func TestResourcesAndConcurrentEvaluation(t *testing.T) {
	c := compile(t, source(t, "e01"))
	ec := evalContext()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := c.Evaluate(ctx, "E01@1", energyBundle(), ec); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if _, err := c.Evaluate(context.Background(), "E01@1", Bundle{"pv": make([]Interval, MaxPointsPerChannel+1)}, ec); !IsResourceLimit(err) {
		t.Fatal(err)
	}
	b := &budget{ctx: context.Background()}
	if !IsResourceLimit(b.charge(MaxWork + 1)) {
		t.Fatal("work not bounded")
	}
	if !IsResourceLimit(b.reserve(MaxWorkingBytes + 1)) {
		t.Fatal("memory not bounded")
	}
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for range 10 {
				r, err := c.Evaluate(context.Background(), "E01@1", energyBundle(), ec)
				if err != nil || r.Value != 0.5 {
					t.Errorf("concurrent evaluation: %+v %v", r, err)
				}
			}
		})
	}
	wg.Wait()
}
func TestCalendarDST(t *testing.T) {
	for _, tc := range []struct {
		at    string
		hours float64
	}{{"2026-03-29T12:00:00Z", 23}, {"2026-10-25T12:00:00Z", 25}} {
		p, err := LocalPeriod(instant(tc.at), "Europe/Berlin", "day")
		if err != nil || p.End.Sub(p.Start).Hours() != tc.hours {
			t.Fatalf("%+v %v", p, err)
		}
	}
	for _, dim := range []string{"hour", "day", "week", "month", "year"} {
		p, err := LocalPeriod(instant("2026-10-25T01:30:00Z"), "Europe/Berlin", dim)
		if err != nil || !p.Start.Before(p.End) {
			t.Fatalf("%s: %v", dim, err)
		}
	}
	a, _ := LocalPeriod(instant("2026-10-25T00:30:00Z"), "Europe/Berlin", "hour")
	b, _ := LocalPeriod(instant("2026-10-25T01:30:00Z"), "Europe/Berlin", "hour")
	if !a.End.Equal(b.Start) {
		t.Fatal("repeated DST hours merged")
	}
}
func FuzzCompile(f *testing.F) {
	f.Add(source(f, "e01"))
	f.Add([]byte("formula: ["))
	f.Add([]byte("x: &x [*x]"))
	f.Fuzz(func(t *testing.T, b []byte) {
		if len(b) > MaxDefinitionBytes+1 {
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		_, _ = Compile(ctx, [][]byte{b})
	})
}
func FuzzEvaluate(f *testing.F) {
	c := compile(f, source(f, "e01"))
	f.Add(250.0, 250.0, int64(1800), false)
	f.Fuzz(func(t *testing.T, a, b float64, seconds int64, missing bool) {
		ec := evalContext()
		mid := ec.Start.Add(time.Duration(seconds%7200) * time.Second)
		bundle := Bundle{"pv": {point(ec.Start, mid, a), point(mid, ec.End, b)}}
		if missing {
			bundle["pv"][0].Value = nil
		}
		r, err := c.Evaluate(context.Background(), "E01@1", bundle, ec)
		if err != nil {
			t.Fatal(err)
		}
		if r.Coverage < 0 || r.Coverage > 1 || !finite(r.Coverage) {
			t.Fatal("bad coverage")
		}
		if v, ok := r.Value.(float64); ok && !finite(v) {
			t.Fatal("nonfinite result escaped")
		}
		if (r.Status == "invalid" || r.Status == "unavailable") && r.Value != nil {
			t.Fatal("invalid value escaped")
		}
	})
}

func TestExpensiveExpressionStopsAtSharedBudget(t *testing.T) {
	b := alter(t, source(t, "e01"), func(d map[string]any) {
		terms := make([]string, 60)
		for i := range terms {
			terms[i] = "sumEnergy(pv)"
		}
		for len(terms) > 1 {
			next := []string{}
			for i := 0; i < len(terms); i += 2 {
				if i+1 < len(terms) {
					next = append(next, "("+terms[i]+" + "+terms[i+1]+")")
				} else {
					next = append(next, terms[i])
				}
			}
			terms = next
		}
		d["formula"] = "toKWh(" + terms[0] + ")"
		d["testVectors"].([]any)[0].(map[string]any)["expected"].(map[string]any)["value"] = 30
	})
	c := compile(t, b)
	ec := evalContext()
	points := make([]Interval, 100000)
	for i := range points {
		start := ec.Start.Add(time.Duration(i) * 36 * time.Millisecond)
		points[i] = point(start, start.Add(36*time.Millisecond), 1)
	}
	_, err := c.Evaluate(context.Background(), "E01@1", Bundle{"pv": points}, ec)
	if !IsResourceLimit(err) {
		t.Fatalf("expensive expression not stopped: %v", err)
	}
}

func TestIntegerZeroAndIntermediateOverflow(t *testing.T) {
	for _, tc := range []struct{ formula, unit, status string }{{"1 / 0", "1", "unavailable"}, {"sumEnergy(pv) * 1.0e308 > sumEnergy(pv) ? toKWh(sumEnergy(pv)) : toKWh(sumEnergy(pv))", "kWh", "invalid"}} {
		b := alter(t, source(t, "e01"), func(d map[string]any) {
			d["formula"] = tc.formula
			d["result"].(map[string]any)["unit"] = tc.unit
			e := d["testVectors"].([]any)[0].(map[string]any)["expected"].(map[string]any)
			e["value"] = nil
			e["status"] = tc.status
		})
		compile(t, b)
	}
}
func TestHalfHourDSTAndLocalWeek(t *testing.T) {
	for _, tc := range []struct {
		at      string
		minutes float64
	}{{"2026-10-03T15:45:00Z", 30}, {"2026-04-04T15:15:00Z", 30}} {
		p, err := LocalPeriod(instant(tc.at), "Australia/Lord_Howe", "hour")
		if err != nil || p.End.Sub(p.Start).Minutes() != tc.minutes {
			t.Fatalf("half hour DST: %+v %v", p, err)
		}
	}
	p, err := LocalPeriod(instant("2026-03-29T12:00:00Z"), "Europe/Berlin", "week")
	if err != nil || p.Start.In(mustLocation(t, "Europe/Berlin")).Weekday() != time.Monday || p.End.Sub(p.Start).Hours() != 167 {
		t.Fatalf("DST week: %+v %v", p, err)
	}
}
func mustLocation(t *testing.T, zone string) *time.Location {
	t.Helper()
	l, err := time.LoadLocation(zone)
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func TestASTAndDAGLimits(t *testing.T) {
	b := alter(t, source(t, "e01"), func(d map[string]any) {
		terms := make([]string, 100)
		for i := range terms {
			terms[i] = "sumEnergy(pv)"
		}
		for len(terms) > 1 {
			next := []string{}
			for i := 0; i < len(terms); i += 2 {
				if i+1 < len(terms) {
					next = append(next, "("+terms[i]+"+"+terms[i+1]+")")
				} else {
					next = append(next, terms[i])
				}
			}
			terms = next
		}
		d["formula"] = "toKWh(" + terms[0] + ")"
	})
	if _, err := Compile(context.Background(), [][]byte{b}); !IsResourceLimit(err) {
		t.Fatalf("AST limit: %v", err)
	}
	loader, err := NewLoader()
	if err != nil {
		t.Fatal(err)
	}
	sources := [][]byte{source(t, "e01")}
	for i := 1; i < 17; i++ {
		prior, err := loader.Inspect(context.Background(), sources[len(sources)-1])
		if err != nil {
			t.Fatal(err)
		}
		next := alter(t, source(t, "e01"), func(d map[string]any) {
			d["id"] = fmt.Sprintf("D%02d", i)
			d["inputs"] = map[string]any{}
			d["formula"] = "kpi_prior"
			d["dependencies"] = []any{map[string]any{"alias": "kpi_prior", "id": prior.ID, "version": prior.Version, "hash": prior.Hash}}
		})
		sources = append(sources, next)
	}
	if _, err := Compile(context.Background(), sources); !IsResourceLimit(err) {
		t.Fatalf("DAG depth limit: %v", err)
	}
}
