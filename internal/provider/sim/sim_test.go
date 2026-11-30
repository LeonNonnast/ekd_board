package sim

import (
	"context"
	"errors"
	"math"
	"reflect"
	"testing"
	"time"

	"github.com/LeonNonnast/ekd_board/internal/provider"
)

func newSim(t *testing.T, p Profile) *Simulator {
	t.Helper()
	s, err := New(Config{Profile: p, Seed: 42, Now: time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)})
	if err != nil {
		t.Fatal(err)
	}
	return s
}
func q(date string) provider.Query {
	return provider.Query{Kind: provider.Work, Scope: provider.Common, Period: provider.Day, LocalDate: date, Resolution: "15m"}
}
func TestProfilesDeterministicDST(t *testing.T) {
	for _, p := range []Profile{PVOnly, PVBattery, AllDevices, Multiple, Gap, Night} {
		t.Run(string(p), func(t *testing.T) {
			s := newSim(t, p)
			installations, err := s.ListInstallations(t.Context(), provider.Conditional{})
			if err != nil {
				t.Fatal(err)
			}
			want := 1
			if p == Multiple {
				want = 2
			}
			if len(installations.Items) != want {
				t.Fatal("installation count")
			}
			for _, inst := range installations.Items {
				for _, date := range []string{"2026-03-29", "2026-10-25"} {
					query := q(date)
					a, err := s.History(t.Context(), inst.ID, query, provider.Conditional{})
					if err != nil {
						t.Fatal(err)
					}
					b, err := newSim(t, p).History(t.Context(), inst.ID, query, provider.Conditional{})
					if err != nil || !reflect.DeepEqual(a, b) {
						t.Fatal("nondeterminism")
					}
					hours := 23
					if date == "2026-10-25" {
						hours = 25
					}
					if len(a.Series[0].Samples) != hours*4 {
						t.Fatal("DST bucket count")
					}
					for _, ss := range a.Series {
						wantQuality := provider.Complete
						if p == Gap {
							wantQuality = provider.Partial
						}
						if ss.Quality != wantQuality {
							t.Fatalf("%s quality: %s", ss.Channel, ss.Quality)
						}
						for _, sample := range ss.Samples {
							if sample.From.Location() != time.UTC || sample.To.Sub(sample.From) != 15*time.Minute {
								t.Fatal("UTC interval")
							}
							if p == Night && ss.Channel == provider.PV && (sample.Value == nil || *sample.Value != 0) {
								t.Fatal("night zero")
							}
						}
					}
					conditional, err := s.History(t.Context(), inst.ID, query, provider.Conditional{ETag: a.ETag})
					if err != nil || !conditional.NotModified || len(conditional.Series) != 0 {
						t.Fatal("conditional response")
					}
				}
				query := q("2026-11-29")
				query.Scope = provider.Consumption
				d, err := s.History(t.Context(), inst.ID, query, provider.Conditional{})
				if err != nil {
					t.Fatal(err)
				}
				wantDevices := []provider.Channel{provider.House}
				if p == AllDevices {
					wantDevices = append(wantDevices, provider.Wallbox, provider.HeatPump)
				}
				if !reflect.DeepEqual(wantDevices, d.AvailableChannels) {
					t.Fatal("capabilities")
				}
				now, err := s.Now(t.Context(), inst.ID, provider.Conditional{})
				if err != nil || !now.Instant {
					t.Fatal("now")
				}
				totals, err := s.Totals(t.Context(), inst.ID, q("2026-11-29"), provider.Conditional{})
				if err != nil {
					t.Fatal(err)
				}
				for _, ss := range totals.Series {
					if len(ss.Samples) != 1 || ss.Unit != provider.WattHour {
						t.Fatal("total unit")
					}
					if p == Gap && ss.Quality != provider.Partial {
						t.Fatal("gap total should be partial")
					}
				}
			}
			if _, err := s.Now(t.Context(), "foreign-installation", provider.Conditional{}); err == nil {
				t.Fatal("foreign scope accepted")
			}
		})
	}
}
func TestSeedAndEndpointValidators(t *testing.T) {
	s := newSim(t, PVBattery)
	installations, _ := s.ListInstallations(t.Context(), provider.Conditional{})
	id := installations.Items[0].ID
	a, _ := s.Now(t.Context(), id, provider.Conditional{})
	config := s.config
	config.Seed++
	other, err := New(config)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := other.Now(t.Context(), id, provider.Conditional{})
	if reflect.DeepEqual(a, b) {
		t.Fatal("seed unused")
	}
	metadata, err := s.KeyInfo(t.Context(), provider.Conditional{})
	if err != nil || metadata.ValidUntil == nil {
		t.Fatal("key info")
	}
	repeat, err := s.KeyInfo(t.Context(), provider.Conditional{ETag: metadata.ETag})
	if err != nil || !repeat.NotModified || repeat.ValidUntil != nil {
		t.Fatal("conditional key")
	}
	c, _ := s.ListInstallations(t.Context(), provider.Conditional{ETag: installations.ETag})
	if !c.NotModified || len(c.Items) != 0 {
		t.Fatal("conditional installations")
	}
	for _, query := range []provider.Query{{}, {Kind: provider.Work, Scope: provider.Common, Period: provider.Day, LocalDate: "2026-11-29"}} {
		if _, err := s.History(t.Context(), id, query, provider.Conditional{}); err == nil {
			t.Fatal("invalid query")
		}
	}
}
func TestErrorsAndSlowCancellation(t *testing.T) {
	for _, failure := range []provider.ErrorClass{provider.KeyInvalid, provider.Unauthorized, provider.Forbidden, provider.NotFound, provider.RateLimited, provider.Unavailable, provider.NotImplemented, provider.BadRequest} {
		s := newSim(t, PVOnly)
		s.config.Failure = failure
		calls := []func() error{
			func() error { _, e := s.ListInstallations(t.Context(), provider.Conditional{}); return e },
			func() error { _, e := s.KeyInfo(t.Context(), provider.Conditional{}); return e },
			func() error { _, e := s.Now(t.Context(), "x", provider.Conditional{}); return e },
			func() error { _, e := s.History(t.Context(), "x", q("2026-11-29"), provider.Conditional{}); return e },
			func() error { _, e := s.Totals(t.Context(), "x", q("2026-11-29"), provider.Conditional{}); return e },
		}
		for _, call := range calls {
			var pe *provider.Error
			err := call()
			if !errors.As(err, &pe) || pe.Class != failure || pe.Status == 0 {
				t.Fatalf("%s: %v", failure, err)
			}
		}
	}
	for _, delay := range []time.Duration{3100 * time.Millisecond, 16 * time.Second} {
		s := newSim(t, PVOnly)
		s.config.Delay = delay
		ctx, cancel := context.WithTimeout(t.Context(), 10*time.Millisecond)
		_, err := s.ListInstallations(ctx, provider.Conditional{})
		cancel()
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatal("slow response ignored deadline")
		}
	}
	s := newSim(t, PVOnly)
	s.config.Delay = 3100 * time.Millisecond
	start := time.Now()
	if _, err := s.ListInstallations(t.Context(), provider.Conditional{}); err != nil || time.Since(start) < 3*time.Second {
		t.Fatal("slow profile")
	}
}

func TestNativeConsumptionEnergyAndGap(t *testing.T) {
	for _, profile := range []Profile{AllDevices, Gap} {
		s := newSim(t, profile)
		id := s.installations()[0].ID
		query := q("2026-11-29")
		common, err := s.History(t.Context(), id, query, provider.Conditional{})
		if err != nil {
			t.Fatal(err)
		}
		query.Scope = provider.Consumption
		consumption, err := s.History(t.Context(), id, query, provider.Conditional{})
		if err != nil {
			t.Fatal(err)
		}
		sum := func(series provider.Series) float64 {
			v := 0.0
			for _, sample := range series.Samples {
				if sample.Value != nil {
					v += *sample.Value
				}
			}
			return v
		}
		devices, load := 0.0, 0.0
		for _, series := range consumption.Series {
			devices += sum(series)
			if profile == Gap && series.Quality != provider.Partial {
				t.Fatal("native 4h bucket hid the gap")
			}
		}
		for _, series := range common.Series {
			if series.Channel == provider.TotalLoad {
				load = sum(series)
			}
		}
		if profile == AllDevices && math.Abs(devices-load) > 0.001 {
			t.Fatal("device work does not match total load")
		}
	}
}
