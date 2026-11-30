package kpi

import (
	"math/big"
	"regexp"
	"strconv"
	"time"

	"github.com/google/cel-go/cel"
	"github.com/google/cel-go/common/types"
	"github.com/google/cel-go/common/types/ref"
)

func (ev *evaluation) extendedBindings() []cel.EnvOption {
	s, n := cel.StringType, cel.DoubleType
	return []cel.EnvOption{
		cel.Function("unavailable", cel.Overload("unavailable", []*cel.Type{}, n, cel.FunctionBinding(func(...ref.Val) ref.Val { ev.unavailable = true; return types.NewErr("disabled definition") }))),
		cel.Function("averageEnergy", cel.Overload("average_energy", []*cel.Type{s, s}, n, cel.BinaryBinding(func(a, b ref.Val) ref.Val {
			series := ev.series[string(a.(types.String))]
			sum := 0.0
			for _, i := range series.selected {
				if !ev.charge() {
					return types.NewErr("resource_limit")
				}
				sum += *series.points[i].Value
			}
			divisor := elapsed(ev.context.Start, ev.context.End) / 3600
			if b == types.String("day") {
				divisor = 0
				loc, _ := time.LoadLocation(ev.context.Timezone)
				t := ev.context.Start.In(loc)
				day := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, loc)
				for day.Before(ev.context.End) {
					if !ev.charge() {
						return types.NewErr("resource_limit")
					}
					next := day.AddDate(0, 0, 1)
					start, end := day, next
					if start.Before(ev.context.Start) {
						start = ev.context.Start
					}
					if end.After(ev.context.End) {
						end = ev.context.End
					}
					divisor += elapsed(start, end) / elapsed(day, next)
					day = next
				}
			}
			return ev.number(sum / 1000 / divisor)
		}))),
		cel.Function("nightEnergy", cel.Overload("night_energy", []*cel.Type{s, s, s}, n, cel.FunctionBinding(ev.nightEnergy))),
		cel.Function("activeDuration", cel.Overload("active_duration", []*cel.Type{s, n}, n, cel.BinaryBinding(func(a, b ref.Val) ref.Val {
			series := ev.series[string(a.(types.String))]
			hours := 0.0
			for _, i := range series.selected {
				if !ev.charge() {
					return types.NewErr("resource_limit")
				}
				p := series.points[i]
				if *p.Value > float64(b.(types.Double)) {
					hours += elapsed(p.Start, p.End) / 3600
				}
			}
			return ev.number(hours)
		}))),
		cel.Function("coincidentEnergy", cel.Overload("coincident_energy", []*cel.Type{s, s}, n, cel.BinaryBinding(ev.coincidentEnergy))),
		cel.Function("tariffCost", cel.Overload("tariff_cost", []*cel.Type{s, s}, s, cel.BinaryBinding(ev.tariffCost))),
	}
}
func (ev *evaluation) charge() bool {
	if err := ev.budget.charge(1); err != nil {
		ev.failure = err
		return false
	}
	return true
}

// A native energy bucket crossing a night boundary is omitted, never divided.
func (ev *evaluation) nightEnergy(args ...ref.Val) ref.Val {
	loc, _ := time.LoadLocation(ev.context.Timezone)
	a, _ := time.Parse("15:04", ev.thresholds.NightStart)
	b, _ := time.Parse("15:04", ev.thresholds.NightEnd)
	series := ev.series[string(args[0].(types.String))]
	t := ev.context.Start.In(loc)
	day := time.Date(t.Year(), t.Month(), t.Day()-1, 0, 0, 0, 0, loc)
	sum, valid, requested := 0.0, 0.0, 0.0
	pos := 0
	for day.Before(ev.context.End) {
		if !ev.charge() {
			return types.NewErr("resource_limit")
		}
		start := time.Date(day.Year(), day.Month(), day.Day(), a.Hour(), a.Minute(), 0, 0, loc)
		end := time.Date(day.Year(), day.Month(), day.Day(), b.Hour(), b.Minute(), 0, 0, loc)
		if !end.After(start) {
			end = end.AddDate(0, 0, 1)
		}
		if start.Before(ev.context.Start) {
			start = ev.context.Start
		}
		if end.After(ev.context.End) {
			end = ev.context.End
		}
		if start.Before(end) {
			requested += elapsed(start, end)
			for pos < len(series.selected) && series.points[series.selected[pos]].Start.Before(start) {
				if !ev.charge() {
					return types.NewErr("resource_limit")
				}
				pos++
			}
			j := pos
			for j < len(series.selected) {
				if !ev.charge() {
					return types.NewErr("resource_limit")
				}
				p := series.points[series.selected[j]]
				if !p.Start.Before(end) {
					break
				}
				if !p.Start.Before(start) && !p.End.After(end) {
					sum += *p.Value
					valid += elapsed(p.Start, p.End)
				}
				j++
			}
			pos = j
		}
		day = day.AddDate(0, 0, 1)
	}
	if requested == 0 {
		ev.unavailable = true
		return types.NewErr("no night window")
	}
	ev.coverage = valid / requested
	if valid == 0 {
		ev.unavailable = true
		return types.NewErr("no night readings")
	}
	return ev.number(sum)
}

// Coincidence requires matching native intervals: no claim about energy origin.
func (ev *evaluation) coincidentEnergy(a, b ref.Val) ref.Val {
	left, right := ev.series[string(a.(types.String))], ev.series[string(b.(types.String))]
	sum, valid := 0.0, 0.0
	j := 0
	for _, i := range left.selected {
		if !ev.charge() {
			return types.NewErr("resource_limit")
		}
		p := left.points[i]
		for j < len(right.selected) && right.points[right.selected[j]].End.Before(p.End) {
			if !ev.charge() {
				return types.NewErr("resource_limit")
			}
			j++
		}
		if j == len(right.selected) {
			break
		}
		q := right.points[right.selected[j]]
		if p.Start.Equal(q.Start) && p.End.Equal(q.End) {
			valid += elapsed(p.Start, p.End)
			if *q.Value > 0 {
				sum += *p.Value
			}
		}
	}
	ev.coverage = valid / elapsed(ev.context.Start, ev.context.End)
	if valid == 0 {
		ev.unavailable = true
		return types.NewErr("unaligned intervals")
	}
	return ev.number(sum)
}

var decimalPrice = regexp.MustCompile(`^-?(?:0|[1-9][0-9]*)(?:\.[0-9]{1,6})?$`)

// All multiplication and addition of money uses rational decimal arithmetic.
// A price change inside a native bucket makes that bucket unavailable.
func (ev *evaluation) tariffCost(a, b ref.Val) ref.Val {
	tariffs := ev.context.Tariffs[string(b.(types.String))]
	if len(tariffs) > 1000 {
		ev.failure = problem("resource_limit", "", "tariffs", "at most 1000 tariffs")
		return types.NewErr("resource_limit")
	}
	prices := make([]*big.Rat, len(tariffs))
	for i, t := range tariffs {
		if !ev.charge() {
			return types.NewErr("resource_limit")
		}
		if !t.Start.Before(t.End) || (i > 0 && t.Start.Before(tariffs[i-1].End)) || len(t.CentsPerKWh) > 24 || !decimalPrice.MatchString(t.CentsPerKWh) {
			ev.invalid = true
			return types.NewErr("invalid tariffs")
		}
		prices[i], _ = new(big.Rat).SetString(t.CentsPerKWh)
	}
	total := new(big.Rat)
	valid := 0.0
	j := 0
	series := ev.series[string(a.(types.String))]
	for _, i := range series.selected {
		if !ev.charge() {
			return types.NewErr("resource_limit")
		}
		p := series.points[i]
		for j < len(tariffs) && !tariffs[j].End.After(p.Start) {
			if !ev.charge() {
				return types.NewErr("resource_limit")
			}
			j++
		}
		if j == len(tariffs) || p.Start.Before(tariffs[j].Start) || p.End.After(tariffs[j].End) {
			reason := "missing_price"
			if j < len(tariffs) && !p.Start.Before(tariffs[j].Start) && p.Start.Before(tariffs[j].End) && p.End.After(tariffs[j].End) {
				reason = "price_boundary"
			}
			if err := ev.budget.reserve(64); err != nil {
				ev.failure = err
				return types.NewErr("resource_limit")
			}
			ev.omitted = append(ev.omitted, OmittedInterval{p.Start, p.End, reason})
			continue
		}
		energy, _ := new(big.Rat).SetString(strconv.FormatFloat(*p.Value, 'f', -1, 64))
		amount := new(big.Rat).Mul(energy, prices[j])
		amount.Quo(amount, big.NewRat(100000, 1))
		total.Add(total, amount)
		valid += elapsed(p.Start, p.End)
	}
	ev.coverage = valid / elapsed(ev.context.Start, ev.context.End)
	if valid == 0 {
		ev.unavailable = true
		return types.NewErr("missing prices")
	}
	return types.String(total.FloatString(6))
}
