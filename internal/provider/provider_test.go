package provider

import (
	"testing"
	"time"
)

func TestBoundsDST(t *testing.T) {
	for _, tc := range []struct {
		date  string
		hours float64
	}{{"2026-03-29", 23}, {"2026-10-25", 25}, {"2026-11-30", 24}} {
		a, b, err := Bounds(Query{Period: Day, LocalDate: tc.date})
		if err != nil || b.Sub(a).Hours() != tc.hours || a.Location() != time.UTC {
			t.Fatalf("%s: %v %v %v", tc.date, a, b, err)
		}
	}
	for _, q := range []Query{{Period: Day, LocalDate: "2026-02-30"}, {Period: Day, LocalDate: "2026-11-30T00:00:00Z"}, {Period: "invalid", LocalDate: "2026-11-30"}} {
		if _, _, err := Bounds(q); err == nil {
			t.Fatal("invalid bounds accepted")
		}
	}
}
func TestIntegrationAndQuality(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	v := 1000.0
	s := Sample{From: start, To: start.Add(30 * time.Minute), Value: &v, Quality: Complete}
	kwh, err := IntegrateConstant(s, time.Hour)
	if err != nil || kwh == nil || *kwh != 0.5 {
		t.Fatalf("1000 W * 30 min: %v %v", kwh, err)
	}
	if _, err := IntegrateConstant(s, 15*time.Minute); err == nil {
		t.Fatal("gap accepted")
	}
	s.Value = nil
	if v, err := IntegrateConstant(s, time.Hour); err != nil || v != nil {
		t.Fatal("null converted")
	}
	s.Value = &v
	s.Quality = Complete
	gap := s
	gap.From = s.To.Add(time.Minute)
	gap.To = gap.From.Add(time.Minute)
	if Summarize([]Sample{s, gap}, start, gap.To) != Partial {
		t.Fatal("gap lost")
	}
	if Summarize([]Sample{s, s}, start, s.To) != Invalid {
		t.Fatal("overlap accepted")
	}
}
func FuzzIntervals(f *testing.F) {
	f.Add(int64(0), int64(1800), 1000.0)
	f.Fuzz(func(t *testing.T, from, to int64, v float64) {
		a, b := time.Unix(from%2000000000, 0).UTC(), time.Unix(to%2000000000, 0).UTC()
		s := Sample{From: a, To: b, Value: &v, Quality: ValueQuality(&v, Watt)}
		q := Summarize([]Sample{s}, a, b)
		if !a.Before(b) && q != Invalid {
			t.Fatal("invalid interval")
		}
		result, err := IntegrateConstant(s, time.Hour)
		if err == nil && result != nil && (!a.Before(b) || b.Sub(a) > time.Hour) {
			t.Fatal("integration escaped bounds")
		}
	})
}
