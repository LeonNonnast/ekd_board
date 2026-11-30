// Package live coordinates demand-driven, authorized instantaneous observations.
package live

import (
	"math"
	"slices"
	"time"

	"github.com/LeonNonnast/ekd_board/internal/provider"
)

type Reading struct {
	Channel provider.Channel `json:"channel"`
	Value   *float64         `json:"value"`
	Unit    provider.Unit    `json:"unit"`
	Quality provider.Quality `json:"quality"`
	Derived bool             `json:"derived"`
}
type Edge struct {
	Source string  `json:"source"`
	Sink   string  `json:"sink"`
	Watts  float64 `json:"watts"`
}

// Category selects a localized sentence template, without frontend arithmetic.
type Category string

const (
	Unavailable         Category = "unavailable"
	NoSolar             Category = "no_solar"
	Idle                Category = "idle"
	Supplying           Category = "supplying"
	CoversAll           Category = "covers_all"
	CoversAllAndCharges Category = "covers_all_and_charges"
	Exporting           Category = "exporting"
	GridSupply          Category = "grid_supply"
	BatterySupply       Category = "battery_supply"
)

type Flow struct {
	Moment   string   `json:"moment,omitempty"`
	Category Category `json:"category"`
	Edges    []Edge   `json:"edges"`
}
type Snapshot struct {
	InstallationID    string             `json:"installationId"`
	Timezone          string             `json:"timezone"`
	Readings          []Reading          `json:"readings"`
	FetchedAt         *time.Time         `json:"fetchedAt"`
	AvailableChannels []provider.Channel `json:"availableChannels"`
	Flow              Flow               `json:"flow"`
}

func snapshot(id string, d provider.Data) Snapshot {
	out := Snapshot{InstallationID: id, Timezone: "Europe/Berlin", Readings: []Reading{}, AvailableChannels: []provider.Channel{}, Flow: Flow{Category: Unavailable, Edges: []Edge{}}}
	if !d.FetchedAt.IsZero() {
		t := d.FetchedAt.UTC()
		out.FetchedAt = &t
	}
	// Always include the primary power channels: omission never becomes a zero.
	for _, ch := range []provider.Channel{provider.PV, provider.House, provider.GridImport, provider.GridExport, provider.BatteryCharge, provider.BatteryDischarge, provider.Wallbox, provider.HeatPump, provider.HeatingRod, provider.BatterySOC} {
		unit := provider.Watt
		if ch == provider.BatterySOC {
			unit = provider.Percent
		}
		r := Reading{Channel: ch, Unit: unit, Quality: provider.UnavailableQuality}
		for _, s := range d.Series {
			if s.Channel != ch || s.Unit != unit {
				continue
			}
			if len(s.Samples) != 1 {
				break
			}
			v := s.Samples[0]
			r.Derived = v.Derived
			r.Quality = v.Quality
			if provider.ValueQuality(v.Value, unit) == provider.Invalid {
				r.Quality = provider.Invalid
			}
			if v.Quality != provider.Invalid && v.Quality != provider.UnavailableQuality && provider.ValueQuality(v.Value, unit) == provider.Complete {
				n := *v.Value
				r.Value = &n
			} else if r.Quality != provider.Invalid {
				r.Quality = provider.UnavailableQuality
			}
			break
		}
		if r.Value != nil || slices.Contains(d.AvailableChannels, ch) {
			out.AvailableChannels = append(out.AvailableChannels, ch)
		}
		out.Readings = append(out.Readings, r)
	}
	out.Flow = Decompose(out.Readings)
	out.Flow.Moment = gridMoment(out.Readings)
	return out
}

// Decompose emits only uniquely determined attribution, never a priority-based
// guess. House is not added to device loads: provider device inclusion is unknown.
// A missing battery is unknown, not evidence that the installation has none.
func Decompose(readings []Reading) Flow {
	out := Flow{Category: Unavailable, Edges: []Edge{}}
	values := map[provider.Channel]float64{}
	for _, r := range readings {
		if r.Value != nil && r.Quality == provider.Complete && provider.ValueQuality(r.Value, provider.Watt) == provider.Complete && (!r.Derived || *r.Value == 0) {
			values[r.Channel] = *r.Value
		}
	}
	if pv, ok := values[provider.PV]; ok && pv == 0 {
		out.Category = NoSolar
	}
	channels := []provider.Channel{provider.PV, provider.GridImport, provider.BatteryDischarge, provider.House, provider.GridExport, provider.BatteryCharge}
	for _, c := range channels {
		if _, ok := values[c]; !ok {
			return out
		}
	}
	// Device inclusion is unproven. Only reported zero device loads permit a
	// whole-system attribution against housePower.
	for _, c := range []provider.Channel{provider.Wallbox, provider.HeatPump, provider.HeatingRod} {
		if v, ok := values[c]; !ok || v != 0 {
			return out
		}
	}
	sources := []string{"solar", "grid", "battery"}
	sinks := []string{"house", "grid", "battery"}
	var left, right float64
	ns, nt := 0, 0
	for i, c := range channels {
		if i < 3 {
			left += values[c]
			if values[c] > 0 {
				ns++
			}
		} else {
			right += values[c]
			if values[c] > 0 {
				nt++
			}
		}
	}
	if math.Abs(left-right) > math.Max(1, 0.01*math.Max(left, right)) || (ns > 1 && nt > 1) {
		return out
	}
	out.Category = Idle
	for i := 0; i < 3; i++ {
		for j := 3; j < 6; j++ {
			if values[channels[i]] == 0 || values[channels[j]] == 0 {
				continue
			}
			if sources[i] == sinks[j-3] {
				return Flow{Category: Unavailable, Edges: []Edge{}}
			}
			out.Edges = append(out.Edges, Edge{sources[i], sinks[j-3], math.Min(values[channels[i]], values[channels[j]])})
		}
	}
	if len(out.Edges) > 0 {
		out.Category = Supplying
	}
	if ns == 1 {
		switch {
		case values[provider.PV] > 0:
			out.Category = CoversAll
			if values[provider.BatteryCharge] > 0 {
				out.Category = CoversAllAndCharges
			} else if values[provider.GridExport] > 0 {
				out.Category = Exporting
			}
		case values[provider.GridImport] > 0:
			out.Category = GridSupply
		case values[provider.BatteryDischarge] > 0:
			out.Category = BatterySupply
		}
	}
	return out
}

// SnapshotFromData maps a synthetic or authorized provider observation without I/O.
func SnapshotFromData(id string, data provider.Data) Snapshot { return snapshot(id, data) }

// gridMoment describes the observed grid direction, without claiming solar origin.
func gridMoment(readings []Reading) string {
	values := map[provider.Channel]float64{}
	for _, r := range readings {
		if (r.Channel == provider.GridImport || r.Channel == provider.GridExport) && r.Value != nil && r.Quality == provider.Complete && !r.Derived && provider.ValueQuality(r.Value, provider.Watt) == provider.Complete {
			values[r.Channel] = *r.Value
		}
	}
	imported, okImport := values[provider.GridImport]
	exported, okExport := values[provider.GridExport]
	if !okImport || !okExport || (imported > 0 && exported > 0) {
		return "unavailable"
	}
	if imported > 0 {
		return "importing"
	}
	if exported > 0 {
		return "exporting"
	}
	return "balanced"
}
