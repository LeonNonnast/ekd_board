// Package sim supplies deterministic synthetic data. It never contacts EKD.
package sim

import (
	"context"
	"crypto/sha256"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/LeonNonnast/ekd_board/internal/provider"
)

type Profile string

const (
	PVOnly     Profile = "nur_pv"
	PVBattery  Profile = "pv_batterie"
	AllDevices Profile = "pv_batterie_wallbox_waermepumpe"
	Multiple   Profile = "mehrere_anlagen"
	Gap        Profile = "luecke_am_tag"
	Night      Profile = "nacht"
)

type Config struct {
	Profile Profile
	Seed    int64
	Now     time.Time           // Required fixed clock, so tests never depend on wall time.
	Failure provider.ErrorClass // Applied to every operation; empty means success.
	Delay   time.Duration       // e.g. 4s or 16s; obeys context cancellation.
}
type Simulator struct{ config Config }

var _ provider.Provider = (*Simulator)(nil)

func New(c Config) (*Simulator, error) {
	switch c.Profile {
	case PVOnly, PVBattery, AllDevices, Multiple, Gap, Night:
	default:
		return nil, &provider.Error{Class: provider.BadRequest}
	}
	switch c.Failure {
	case "", provider.KeyInvalid, provider.Unauthorized, provider.Forbidden, provider.NotFound, provider.RateLimited, provider.Unavailable, provider.NotImplemented, provider.BadRequest:
	default:
		return nil, &provider.Error{Class: provider.BadRequest}
	}
	if c.Now.IsZero() || c.Delay < 0 {
		return nil, &provider.Error{Class: provider.BadRequest}
	}
	return &Simulator{config: c}, nil
}
func (s *Simulator) check(ctx context.Context, id string) error {
	timer := time.NewTimer(s.config.Delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return &provider.Error{Class: provider.Unavailable, Canceled: ctx.Err() == context.Canceled, Deadline: ctx.Err() == context.DeadlineExceeded}
	case <-timer.C:
	}
	if err := ctx.Err(); err != nil {
		return &provider.Error{Class: provider.Unavailable, Canceled: err == context.Canceled, Deadline: err == context.DeadlineExceeded}
	}
	if s.config.Failure != "" {
		e := &provider.Error{Class: s.config.Failure}
		switch e.Class {
		case provider.KeyInvalid, provider.Unauthorized:
			e.Status = 401
		case provider.Forbidden:
			e.Status = 403
		case provider.NotFound:
			e.Status = 404
		case provider.RateLimited:
			e.Status = 429
			e.RetryAt = s.config.Now.Truncate(15 * time.Minute).Add(15*time.Minute + time.Second)
		case provider.Unavailable:
			e.Status = 503
		case provider.NotImplemented:
			e.Status = 501
		case provider.BadRequest:
			e.Status = 400
		}
		return e
	}
	if id != "" {
		found := false
		for _, i := range s.installations() {
			if i.ID == id {
				found = true
			}
		}
		if !found {
			return &provider.Error{Class: provider.NotFound, Status: 404}
		}
	}
	return nil
}
func (s *Simulator) installations() []provider.Installation {
	items := []provider.Installation{{ID: "00000000-0000-4000-8000-000000000001"}}
	if s.config.Profile == Multiple {
		items = append(items, provider.Installation{ID: "00000000-0000-4000-8000-000000000002"})
	}
	return items
}
func (s *Simulator) meta(identity string, cond provider.Conditional) provider.Meta {
	hash := sha256.Sum256([]byte(fmt.Sprintf("%v/%d/%s", s.config, s.config.Seed, identity)))
	tag := fmt.Sprintf("\"%x\"", hash[:16])
	return provider.Meta{ETag: tag, NotModified: cond.ETag == tag, FetchedAt: s.config.Now.UTC()}
}
func (s *Simulator) ListInstallations(ctx context.Context, c provider.Conditional) (provider.Installations, error) {
	if err := s.check(ctx, ""); err != nil {
		return provider.Installations{}, err
	}
	out := provider.Installations{Meta: s.meta("installations", c)}
	if !out.NotModified {
		out.Items = s.installations()
	}
	return out, nil
}
func (s *Simulator) KeyInfo(ctx context.Context, c provider.Conditional) (provider.KeyInformation, error) {
	if err := s.check(ctx, ""); err != nil {
		return provider.KeyInformation{}, err
	}
	out := provider.KeyInformation{Meta: s.meta("key", c)}
	if !out.NotModified {
		v := s.config.Now.AddDate(0, 6, 0).UTC()
		out.ValidUntil = &v
	}
	return out, nil
}
func (s *Simulator) channels(scope provider.Scope) []provider.Channel {
	if scope == provider.SOC {
		if s.config.Profile == PVOnly {
			return nil
		}
		return []provider.Channel{provider.BatterySOC}
	}
	if scope == provider.Consumption {
		out := []provider.Channel{provider.House}
		if s.config.Profile == AllDevices {
			out = append(out, provider.Wallbox, provider.HeatPump)
		}
		return out
	}
	out := []provider.Channel{provider.PV, provider.TotalLoad, provider.GridImport, provider.GridExport}
	if s.config.Profile != PVOnly {
		out = append(out, provider.BatteryCharge, provider.BatteryDischarge)
	}
	return out
}
func (s *Simulator) values(t time.Time, id string) map[provider.Channel]float64 {
	// UTC inputs select a deterministic local solar curve, not a random sequence.
	loc, _ := time.LoadLocation("Europe/Berlin")
	local := t.In(loc)
	hour := float64(local.Hour()) + float64(local.Minute())/60
	seed := uint64(s.config.Seed) % 301
	if strings.HasSuffix(id, "2") {
		seed += 100
	}
	pv := math.Max(0, math.Sin((hour-6)*math.Pi/12)) * float64(3000+seed)
	if s.config.Profile == Night {
		pv = 0
	}
	house := float64(400 + seed)
	wallbox, heat := 0.0, 0.0
	if s.config.Profile == AllDevices {
		heat = 500
		if hour >= 18 && hour < 20 {
			wallbox = 2000
		}
	}
	load := house + wallbox + heat
	charge, discharge := 0.0, 0.0
	if s.config.Profile != PVOnly {
		if pv > load {
			charge = math.Min(pv-load, 600)
		} else {
			discharge = math.Min(load-pv, 200)
		}
	}
	balance := pv + discharge - load - charge
	return map[provider.Channel]float64{provider.PV: pv, provider.House: house, provider.Wallbox: wallbox, provider.HeatPump: heat, provider.TotalLoad: load, provider.GridImport: math.Max(-balance, 0), provider.GridExport: math.Max(balance, 0), provider.BatteryCharge: charge, provider.BatteryDischarge: discharge, provider.BatterySOC: 50}
}
func (s *Simulator) Now(ctx context.Context, id string, c provider.Conditional) (provider.Data, error) {
	if id == "" {
		return provider.Data{}, &provider.Error{Class: provider.BadRequest}
	}
	if err := s.check(ctx, id); err != nil {
		return provider.Data{}, err
	}
	d := provider.Data{Meta: s.meta("now/"+id, c), Instant: true}
	if d.NotModified {
		return d, nil
	}
	channels := s.channels(provider.Common)
	channels = append(channels, s.channels(provider.Consumption)...)
	channels = append(channels, s.channels(provider.SOC)...)
	values := s.values(s.config.Now, id)
	for _, ch := range channels {
		unit := provider.Watt
		if ch == provider.BatterySOC {
			unit = provider.Percent
		}
		v := values[ch]
		d.Series = append(d.Series, provider.Series{Channel: ch, Unit: unit, Quality: provider.Complete, Samples: []provider.Sample{{Value: &v, Quality: provider.Complete}}})
	}
	return d, nil
}
func (s *Simulator) History(ctx context.Context, id string, q provider.Query, c provider.Conditional) (provider.Data, error) {
	if id == "" {
		return provider.Data{}, &provider.Error{Class: provider.BadRequest}
	}
	if err := provider.Validate(q); err != nil {
		return provider.Data{}, err
	}
	if err := s.check(ctx, id); err != nil {
		return provider.Data{}, err
	}
	return s.history(ctx, id, q, c)
}
func (s *Simulator) history(ctx context.Context, id string, q provider.Query, c provider.Conditional) (provider.Data, error) {
	d := provider.Data{Meta: s.meta(fmt.Sprintf("history/%s/%v", id, q), c)}
	if d.NotModified {
		return d, nil
	}
	from, to, _ := provider.Bounds(q)
	step := 15 * time.Minute
	if q.Resolution == "60m" {
		step = time.Hour
	}
	if q.Scope == provider.Consumption {
		step = 10 * time.Minute
		if q.Kind == provider.Work {
			step = 4 * time.Hour
		}
	}
	channels := s.channels(q.Scope)
	for _, ch := range channels {
		unit := provider.Watt
		if q.Kind == provider.Work {
			unit = provider.WattHour
		}
		if ch == provider.BatterySOC {
			unit = provider.Percent
		}
		series := provider.Series{Channel: ch, Unit: unit}
		for start := from; start.Before(to); start = start.Add(step) {
			if err := ctx.Err(); err != nil {
				return provider.Data{}, &provider.Error{Class: provider.Unavailable, Canceled: err == context.Canceled, Deadline: err == context.DeadlineExceeded}
			}
			end := start.Add(step)
			if end.After(to) {
				end = to
			}
			v := s.values(start, id)[ch]
			if unit == provider.WattHour {
				// Aggregate the same synthetic 15-minute energy intervals for
				// every work resolution, including consumption's native 4h buckets.
				v = 0
				for tick := start; tick.Before(end); tick = tick.Add(15 * time.Minute) {
					next := tick.Add(15 * time.Minute)
					if next.After(end) {
						next = end
					}
					v += s.values(tick, id)[ch] * next.Sub(tick).Hours()
				}
			}
			sample := provider.Sample{From: start, To: end, Value: &v, Quality: provider.Complete}
			// A fixed elapsed-time gap survives both DST transitions.
			if s.config.Profile == Gap && start.Before(from.Add(11*time.Hour)) && end.After(from.Add(10*time.Hour)) {
				sample.Value = nil
				sample.Quality = provider.UnavailableQuality
			}
			series.Samples = append(series.Samples, sample)
		}
		series.Quality = provider.Summarize(series.Samples, from, to)
		d.Series = append(d.Series, series)
	}
	if q.Scope == provider.Consumption {
		d.AvailableChannels = append([]provider.Channel(nil), channels...)
	}
	provider.CheckBalance(&d)
	return d, nil
}
func (s *Simulator) Totals(ctx context.Context, id string, q provider.Query, c provider.Conditional) (provider.Data, error) {
	if id == "" {
		return provider.Data{}, &provider.Error{Class: provider.BadRequest}
	}
	if q.Scope != provider.Common || q.Kind != provider.Work {
		return provider.Data{}, &provider.Error{Class: provider.BadRequest}
	}
	if err := provider.Validate(q); err != nil {
		return provider.Data{}, err
	}
	if err := s.check(ctx, id); err != nil {
		return provider.Data{}, err
	}
	d, err := s.history(ctx, id, q, provider.Conditional{})
	if err != nil {
		return provider.Data{}, err
	}
	d.Meta = s.meta(fmt.Sprintf("totals/%s/%v", id, q), c)
	if d.NotModified {
		d.Series = nil
		return d, nil
	}
	from, to, _ := provider.Bounds(q)
	for i := range d.Series {
		ss := &d.Series[i]
		sum := 0.0
		valid := false
		for _, sample := range ss.Samples {
			if sample.Value != nil {
				sum += *sample.Value
				valid = true
			}
		}
		var v *float64
		if valid {
			v = &sum
		}
		ss.Unit = provider.WattHour
		ss.Samples = []provider.Sample{{From: from, To: to, Value: v, Quality: ss.Quality}}
	}
	return d, nil
}
