package live

import (
	"github.com/LeonNonnast/ekd_board/internal/provider"
	"testing"
)

func readings(pv, house, gi, ge, bc, bd float64) []Reading {
	values := []float64{pv, house, gi, ge, bc, bd, 0, 0, 0}
	channels := []provider.Channel{provider.PV, provider.House, provider.GridImport, provider.GridExport, provider.BatteryCharge, provider.BatteryDischarge, provider.Wallbox, provider.HeatPump, provider.HeatingRod}
	out := []Reading{}
	for i, ch := range channels {
		v := values[i]
		out = append(out, Reading{Channel: ch, Value: &v, Quality: provider.Complete, Unit: provider.Watt})
	}
	return out
}
func TestLiveFlowDecomposition(t *testing.T) {
	for _, tc := range []struct {
		name     string
		r        []Reading
		category Category
		edges    int
	}{
		{"night", readings(0, 200, 200, 0, 0, 0), "grid_supply", 1},
		{"export", readings(1000, 200, 0, 800, 0, 0), "exporting", 2},
		{"charge", readings(1000, 200, 0, 0, 800, 0), "covers_all_and_charges", 2},
		{"battery", readings(0, 200, 0, 0, 0, 200), "battery_supply", 1},
		{"ambiguous", readings(1000, 800, 300, 0, 500, 0), "unavailable", 0},
		{"unbalanced", readings(1000, 200, 0, 0, 0, 0), "unavailable", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := Decompose(tc.r)
			if got.Category != tc.category || len(got.Edges) != tc.edges {
				t.Fatalf("%+v", got)
			}
		})
	}
	r := readings(1000, 200, 0, 0, 800, 0)
	r[4].Derived = true
	if Decompose(r).Category != "unavailable" {
		t.Fatal("unconfirmed battery direction used")
	}
	for _, idx := range []int{0, 1, 4, 5, 7} {
		r := readings(0, 200, 200, 0, 0, 0)
		r[idx].Value = nil
		r[idx].Quality = provider.UnavailableQuality
		expected := Unavailable
		if idx != 0 {
			expected = NoSolar
		}
		if got := Decompose(r); got.Category != expected || len(got.Edges) != 0 {
			t.Fatalf("missing channel %d produced an allocation: %+v", idx, got)
		}
	}
	// A real zero is preserved; an absent battery remains null in the payload.
	zero := 0.0
	d := provider.Data{Series: []provider.Series{{Channel: provider.PV, Unit: provider.Watt, Samples: []provider.Sample{{Value: &zero, Quality: provider.Complete}}}}}
	v := snapshot("id", d)
	if v.Readings[0].Value == nil || *v.Readings[0].Value != 0 || v.Readings[4].Value != nil {
		t.Fatalf("%+v", v)
	}
}

func TestGridMomentRequiresBothMeasuredDirections(t *testing.T) {
	for _, tc := range []struct {
		imported, exported float64
		want               string
	}{{0, 800, "exporting"}, {300, 0, "importing"}, {0, 0, "balanced"}, {20, 30, "unavailable"}} {
		r := readings(1000, 200, tc.imported, tc.exported, 0, 0)
		if got := gridMoment(r); got != tc.want {
			t.Fatal(got, tc.want)
		}
		for _, idx := range []int{2, 3} {
			copyR := append([]Reading{}, r...)
			copyR[idx].Value = nil
			if gridMoment(copyR) != "unavailable" {
				t.Fatal("missing direction used")
			}
			copyR = append([]Reading{}, r...)
			copyR[idx].Quality = provider.Partial
			if gridMoment(copyR) != "unavailable" {
				t.Fatal("partial direction used")
			}
		}
	}
}
