// Package provider defines read-only, provider-independent energy data contracts.
// Instances are bound to one credential/scope. Callers must authorize every use;
// installation identifiers and conditional validators are never authorization.
package provider

import (
	"context"
	"math"
	"time"
)

type Channel string

const (
	PV               Channel = "pv"
	House            Channel = "house"
	TotalLoad        Channel = "total_load"
	GridImport       Channel = "grid_import"
	GridExport       Channel = "grid_export"
	BatteryCharge    Channel = "battery_charge"
	BatteryDischarge Channel = "battery_discharge"
	Wallbox          Channel = "wallbox"
	HeatPump         Channel = "heat_pump"
	HeatingRod       Channel = "heating_rod"
	BatterySOC       Channel = "battery_soc"
)

type Quality string

const (
	Complete           Quality = "complete"
	Partial            Quality = "partial"
	UnavailableQuality Quality = "unavailable"
	Invalid            Quality = "invalid"
)

type Unit string

const (
	Watt     Unit = "W"
	WattHour Unit = "Wh"
	Percent  Unit = "%"
)

type Kind string

const (
	Work  Kind = "work"
	Power Kind = "power"
)

type Scope string

const (
	Common      Scope = "common"
	Consumption Scope = "consumption"
	SOC         Scope = "soc"
)

type Period string

const (
	Day   Period = "day"
	Week  Period = "week"
	Month Period = "month"
	Year  Period = "year"
)

type Query struct {
	Kind       Kind
	Scope      Scope
	Period     Period
	LocalDate  string // YYYY-MM-DD, Europe/Berlin; never the caller's machine timezone.
	Resolution string // explicit 15m or 60m; consumption preserves native resolution.
}
type Conditional struct{ ETag string }
type Meta struct {
	ETag        string
	NotModified bool      // No data: caller needs an authorized cached response.
	FetchedAt   time.Time // Observation time, never a provider measurement timestamp.
}
type Installation struct{ ID string }
type Installations struct {
	Meta
	Items []Installation
}
type KeyInformation struct {
	Meta
	ValidUntil *time.Time
}
type Sample struct {
	From, To time.Time // UTC [From,To); zero for instantaneous data with unknown measurement time.
	Value    *float64
	Quality  Quality
	Derived  bool // Interpretation relies on an unconfirmed assumption.
}
type Series struct {
	Channel Channel
	Unit    Unit
	Samples []Sample
	Quality Quality
}
type Data struct {
	Meta
	Series []Series
	// AvailableChannels is evidence from non-null consumption objects, not an
	// inventory inferred from a null momentary value. Absence means unreported.
	AvailableChannels []Channel
	Instant           bool
}
type Provider interface {
	ListInstallations(context.Context, Conditional) (Installations, error)
	KeyInfo(context.Context, Conditional) (KeyInformation, error)
	Now(context.Context, string, Conditional) (Data, error)
	History(context.Context, string, Query, Conditional) (Data, error)
	Totals(context.Context, string, Query, Conditional) (Data, error)
}

type ErrorClass string

const (
	KeyInvalid     ErrorClass = "key_invalid"
	Unauthorized   ErrorClass = "unauthorized"
	Forbidden      ErrorClass = "forbidden"
	NotFound       ErrorClass = "not_found"
	RateLimited    ErrorClass = "rate_limited"
	Unavailable    ErrorClass = "unavailable"
	NotImplemented ErrorClass = "not_implemented"
	BadRequest     ErrorClass = "bad_request"
)

// Error deliberately contains no upstream body, URL, headers or wrapped error.
// Cancellation is exposed only as a safe standard context error via Unwrap.
type Error struct {
	Class    ErrorClass
	Status   int
	RetryAt  time.Time
	Canceled bool
	Deadline bool
}

func (e *Error) Error() string { return "provider: " + string(e.Class) }
func (e *Error) Unwrap() error {
	if e.Canceled {
		return context.Canceled
	}
	if e.Deadline {
		return context.DeadlineExceeded
	}
	return nil
}

// Bounds uses calendar arithmetic, including 23/25-hour local days.
func Bounds(q Query) (time.Time, time.Time, error) {
	loc, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		return time.Time{}, time.Time{}, &Error{Class: Unavailable}
	}
	start, err := time.ParseInLocation("2006-01-02", q.LocalDate, loc)
	if err != nil || start.Format("2006-01-02") != q.LocalDate {
		return time.Time{}, time.Time{}, &Error{Class: BadRequest}
	}
	var end time.Time
	switch q.Period {
	case Day:
		end = start.AddDate(0, 0, 1)
	case Week:
		start = start.AddDate(0, 0, -(int(start.Weekday())+6)%7)
		end = start.AddDate(0, 0, 7)
	case Month:
		start = time.Date(start.Year(), start.Month(), 1, 0, 0, 0, 0, loc)
		end = start.AddDate(0, 1, 0)
	case Year:
		start = time.Date(start.Year(), 1, 1, 0, 0, 0, 0, loc)
		end = start.AddDate(1, 0, 0)
	default:
		return time.Time{}, time.Time{}, &Error{Class: BadRequest}
	}
	return start.UTC(), end.UTC(), nil
}
func Validate(q Query) error {
	if q.Kind != Work && q.Kind != Power {
		return &Error{Class: BadRequest}
	}
	if q.Scope != Common && q.Scope != Consumption && q.Scope != SOC {
		return &Error{Class: BadRequest}
	}
	if q.Resolution != "15m" && q.Resolution != "60m" {
		return &Error{Class: BadRequest}
	}
	_, _, err := Bounds(q)
	return err
}
func ValueQuality(v *float64, unit Unit) Quality {
	if v == nil {
		return UnavailableQuality
	}
	if math.IsNaN(*v) || math.IsInf(*v, 0) || *v < 0 || (unit == Percent && *v > 100) {
		return Invalid
	}
	return Complete
}

// Summarize accounts for nulls, gaps, overlaps, and missing requested edges.
func Summarize(samples []Sample, from, to time.Time) Quality {
	if len(samples) == 0 {
		return UnavailableQuality
	}
	valid, missing := false, false
	end := from
	for _, s := range samples {
		if s.Quality == Invalid || !s.From.Before(s.To) || s.From.Before(end) || s.From.Before(from) || s.To.After(to) {
			return Invalid
		}
		if s.Quality == Partial {
			missing = true
		}
		if s.From.After(end) {
			missing = true
		}
		end = s.To
		if s.Value == nil || s.Quality == UnavailableQuality {
			missing = true
		} else {
			valid = true
		}
	}
	if !valid {
		return UnavailableQuality
	}
	if missing || end.Before(to) {
		return Partial
	}
	return Complete
}

// CheckBalance flags contradictory aligned common channels without correcting
// measurements. Tolerance is max(1 W/Wh, 1% of the larger side), ADR-016.
func CheckBalance(d *Data) {
	channels := []Channel{PV, GridImport, BatteryDischarge, TotalLoad, GridExport, BatteryCharge}
	series := make([]int, len(channels))
	for i, c := range channels {
		series[i] = -1
		for j, s := range d.Series {
			if s.Channel == c {
				series[i] = j
				break
			}
		}
		if series[i] < 0 {
			return
		}
	}
	for n, ref := range d.Series[series[0]].Samples {
		var values [6]float64
		aligned := true
		for i, j := range series {
			ss := d.Series[j].Samples
			if n >= len(ss) || ss[n].Value == nil || ss[n].Quality != Complete || !ss[n].From.Equal(ref.From) || !ss[n].To.Equal(ref.To) {
				aligned = false
				break
			}
			values[i] = *ss[n].Value
		}
		if !aligned {
			continue
		}
		left, right := values[0]+values[1]+values[2], values[3]+values[4]+values[5]
		if math.IsInf(left, 0) || math.IsInf(right, 0) || math.Abs(left-right) > math.Max(1, 0.01*math.Max(left, right)) {
			for _, j := range series {
				d.Series[j].Samples[n].Quality = Invalid
				d.Series[j].Quality = Invalid
			}
		}
	}
}

// IntegrateConstant explicitly assumes a constant W value over a bounded gap.
// It returns kWh; unknown/invalid samples and excessive gaps are rejected.
func IntegrateConstant(s Sample, maxGap time.Duration) (*float64, error) {
	if s.Value == nil {
		return nil, nil
	}
	if s.Quality != Complete || ValueQuality(s.Value, Watt) != Complete || !s.From.Before(s.To) || s.To.Sub(s.From) > maxGap {
		return nil, &Error{Class: BadRequest}
	}
	v := *s.Value * s.To.Sub(s.From).Hours() / 1000
	if math.IsInf(v, 0) {
		return nil, &Error{Class: BadRequest}
	}
	return &v, nil
}
