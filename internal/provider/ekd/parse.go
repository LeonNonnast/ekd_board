package ekd

import (
	"bytes"
	"encoding/json"
	"math"
	"time"

	"github.com/LeonNonnast/ekd_board/internal/provider"
)

type mapping struct {
	field   string
	channel provider.Channel
}

func commonMapping() []mapping {
	return []mapping{{"generation", provider.PV}, {"consumption", provider.TotalLoad}, {"batteryFeed", provider.BatteryCharge}, {"batteryDraw", provider.BatteryDischarge}, {"gridFeed", provider.GridExport}, {"gridDraw", provider.GridImport}}
}
func consumptionMapping() []mapping {
	return []mapping{{"house", provider.House}, {"heatPump", provider.HeatPump}, {"heatingRod", provider.HeatingRod}, {"wallbox", provider.Wallbox}}
}
func object(b []byte) (map[string]json.RawMessage, error) {
	var obj map[string]json.RawMessage
	if json.Unmarshal(b, &obj) != nil || obj == nil {
		return nil, parseError()
	}
	return obj, nil
}
func null(b []byte) bool { return bytes.Equal(bytes.TrimSpace(b), []byte("null")) }
func parseNow(b []byte) (provider.Data, error) {
	obj, err := object(b)
	if err != nil {
		return provider.Data{}, err
	}
	d := provider.Data{Instant: true}
	add := func(ch provider.Channel, u provider.Unit, v *float64, derived bool) {
		q := provider.ValueQuality(v, u)
		d.Series = append(d.Series, provider.Series{Channel: ch, Unit: u, Quality: q, Samples: []provider.Sample{{Value: v, Quality: q, Derived: derived}}})
	}
	for _, m := range []mapping{{"pvPower", provider.PV}, {"housePower", provider.House}, {"wallboxPower", provider.Wallbox}, {"heatPumpPower", provider.HeatPump}, {"heatingRodPower", provider.HeatingRod}, {"batterySoc", provider.BatterySOC}, {"gridPower", provider.GridImport}, {"batteryPower", provider.BatteryDischarge}} {
		raw, ok := obj[m.field]
		if !ok {
			continue
		}
		var v *float64
		if json.Unmarshal(raw, &v) != nil {
			return provider.Data{}, parseError()
		}
		unit := provider.Watt
		if m.channel == provider.BatterySOC {
			unit = provider.Percent
		}
		switch m.field {
		case "gridPower", "batteryPower":
			positive, negative := provider.GridImport, provider.GridExport
			derived := m.field == "batteryPower"
			if derived {
				positive, negative = provider.BatteryDischarge, provider.BatteryCharge
				if !BatteryPositiveDischarges {
					positive, negative = negative, positive
				}
			}
			var p, n *float64
			if v != nil {
				pv, nv := math.Max(*v, 0), math.Max(-*v, 0)
				p, n = &pv, &nv
			}
			add(positive, unit, p, derived)
			add(negative, unit, n, derived)
		default:
			if v != nil && (m.channel == provider.House || m.channel == provider.Wallbox || m.channel == provider.HeatPump || m.channel == provider.HeatingRod) {
				value := -*v
				v = &value
			}
			add(m.channel, unit, v, false)
		}
	}
	if len(d.Series) == 0 {
		return provider.Data{}, parseError()
	}
	return d, nil
}

type timeline struct {
	Total    *float64 `json:"total"`
	Timeline []struct {
		From  *time.Time `json:"fromTimestamp"`
		To    *time.Time `json:"toTimestamp"`
		Value *float64   `json:"value"`
	} `json:"timeline"`
}

// ParseHistory accepts the observed timeline form, including SOC. Upstream
// totals are intentionally excluded: power totals have a different unit and
// all-null timelines may misleadingly advertise a zero total.
func ParseHistory(b []byte, q provider.Query) (provider.Data, error) {
	from, to, err := provider.Bounds(q)
	if err != nil {
		return provider.Data{}, err
	}
	if q.Kind != provider.Work && q.Kind != provider.Power {
		return provider.Data{}, &provider.Error{Class: provider.BadRequest}
	}
	obj, err := object(b)
	if err != nil {
		return provider.Data{}, err
	}
	mappings := commonMapping()
	unit := provider.WattHour
	if q.Kind == provider.Power {
		unit = provider.Watt
	}
	switch q.Scope {
	case provider.Common:
	case provider.Consumption:
		mappings = consumptionMapping()
	case provider.SOC:
		mappings = []mapping{{"soc", provider.BatterySOC}}
		unit = provider.Percent
		obj = map[string]json.RawMessage{"soc": b}
	default:
		return provider.Data{}, &provider.Error{Class: provider.BadRequest}
	}
	d := provider.Data{}
	for _, m := range mappings {
		raw, ok := obj[m.field]
		if !ok || null(raw) {
			if q.Scope == provider.Common {
				d.Series = append(d.Series, provider.Series{Channel: m.channel, Unit: unit, Quality: provider.UnavailableQuality})
			}
			continue
		}
		var tl timeline
		fields, e := object(raw)
		if e != nil {
			return provider.Data{}, e
		}
		if _, ok := fields["timeline"]; !ok || null(fields["timeline"]) {
			return provider.Data{}, parseError()
		}
		if json.Unmarshal(raw, &tl) != nil {
			return provider.Data{}, parseError()
		}
		s := provider.Series{Channel: m.channel, Unit: unit}
		for _, entry := range tl.Timeline {
			sample := provider.Sample{Value: entry.Value, Quality: provider.ValueQuality(entry.Value, unit)}
			if entry.From == nil || entry.To == nil {
				sample.Quality = provider.Invalid
			} else {
				sample.From = entry.From.UTC()
				sample.To = entry.To.UTC()
			}
			s.Samples = append(s.Samples, sample)
		}
		s.Quality = provider.Summarize(s.Samples, from, to)
		d.Series = append(d.Series, s)
		if q.Scope == provider.Consumption {
			d.AvailableChannels = append(d.AvailableChannels, m.channel)
		}
	}
	if q.Scope == provider.Common {
		provider.CheckBalance(&d)
	}
	return d, nil
}
func parseTotals(b []byte, q provider.Query) (provider.Data, error) {
	from, to, err := provider.Bounds(q)
	if err != nil {
		return provider.Data{}, err
	}
	obj, err := object(b)
	if err != nil {
		return provider.Data{}, err
	}
	d := provider.Data{}
	for _, m := range commonMapping() {
		var v *float64
		if raw, ok := obj[m.field]; ok {
			if json.Unmarshal(raw, &v) != nil {
				return provider.Data{}, parseError()
			}
		}
		quality := provider.ValueQuality(v, provider.WattHour)
		d.Series = append(d.Series, provider.Series{Channel: m.channel, Unit: provider.WattHour, Quality: quality, Samples: []provider.Sample{{From: from, To: to, Value: v, Quality: quality}}})
	}
	provider.CheckBalance(&d)
	return d, nil
}
