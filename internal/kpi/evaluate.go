package kpi

import (
	"context"
	"errors"
	"fmt"
	"math"
	"reflect"
	"sort"
	"time"

	"github.com/google/cel-go/cel"
	"github.com/google/cel-go/common/types"
	"github.com/google/cel-go/common/types/ref"
)

const MaxPointsPerChannel = 100000
const MaxPoints = 1000000
const MaxWork = 5000000
const MaxWorkingBytes = 64 << 20

type Range struct {
	Min float64 `json:"min"`
	Max float64 `json:"max"`
}
type OmittedInterval struct {
	Start  time.Time `json:"start"`
	End    time.Time `json:"end"`
	Reason string    `json:"reason"`
}
type KpiResult struct {
	OmittedIntervals     []OmittedInterval `json:"omittedIntervals"`
	Value                any               `json:"value"`
	Unit                 string            `json:"unit"`
	Coverage             float64           `json:"coverage"`
	Status               string            `json:"status"`
	Assumptions          []string          `json:"assumptions"`
	DefinitionVersion    int               `json:"definitionVersion"`
	Hash                 string            `json:"hash"`
	DataAsOf             time.Time         `json:"dataAsOf"`
	Start                time.Time         `json:"start"`
	End                  time.Time         `json:"end"`
	Timezone             string            `json:"timezone"`
	DSLVersion           string            `json:"dslVersion"`
	KernelVersion        string            `json:"kernelVersion"`
	Dependencies         map[string]string `json:"dependencies"`
	Thresholds           Thresholds        `json:"thresholds"`
	ConfigurationVersion string            `json:"configurationVersion"`
}
type budget struct {
	ctx         context.Context
	work, bytes int
}

func (b *budget) charge(n int) error {
	b.work += n
	if b.work > MaxWork {
		return problem("resource_limit", "", "evaluation", "work limit exceeded")
	}
	return b.ctx.Err()
}
func (b *budget) reserve(n int) error {
	if n < 0 || b.bytes > MaxWorkingBytes-n {
		return problem("resource_limit", "", "evaluation", "working memory limit exceeded")
	}
	b.bytes += n
	return b.charge(0)
}
func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

type series struct {
	input    Input
	points   []Interval
	selected []int
}
type evaluation struct {
	budget                        *budget
	series                        map[string]*series
	coverage                      float64
	partial, invalid, unavailable bool
	failure                       error
	context                       EvalContext
	thresholds                    Thresholds
	omitted                       []OmittedInterval
}

// Evaluate expects a channel-keyed, immutable bundle and an explicit reproducibility context.
// Evidence is trusted caller context; test-vector confirmations are never read here.
func (c *Catalog) Evaluate(ctx context.Context, key string, bundle Bundle, ec EvalContext) (KpiResult, error) {
	if err := checkContext(ec); err != nil {
		return KpiResult{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	nodes, err := c.closure(key)
	if err != nil {
		return KpiResult{}, err
	}
	d := c.definitions[key].def
	thresholds := d.Thresholds
	if ec.Thresholds != nil {
		thresholds = *ec.Thresholds
	}
	config := ec.ConfigurationVersion
	if config == "" {
		config = "definition"
	}
	result := KpiResult{OmittedIntervals: []OmittedInterval{}, Unit: d.Result.Unit, Status: "unavailable", Assumptions: []string{}, DefinitionVersion: d.Version, Hash: d.hash, DataAsOf: ec.DataAsOf, Start: ec.Start, End: ec.End, Timezone: ec.Timezone, DSLVersion: DSLVersion, KernelVersion: KernelVersion, Dependencies: map[string]string{}, Thresholds: thresholds, ConfigurationVersion: config}
	ev := &evaluation{context: ec, thresholds: thresholds, budget: &budget{ctx: ctx}, series: map[string]*series{}}
	assumptions := map[string]bool{}
	for _, n := range nodes {
		for _, in := range n.def.Inputs {
			if old := ev.series[in.Channel]; old != nil && (old.input.Unit != in.Unit || old.input.Kind != in.Kind || !reflect.DeepEqual(old.input.Integration, in.Integration)) {
				return result, problem("unit_mismatch", key, "inputs", "inconsistent channel policies in graph")
			}
			ev.series[in.Channel] = &series{input: in, points: bundle[in.Channel]}
		}
		for _, a := range n.def.Assumptions {
			assumptions[a.Code] = true
			if a.RequiresEvidence && !ec.Evidence[a.Code] {
				ev.unavailable = true
			}
		}
		if n.def.key() != key {
			result.Dependencies[n.def.key()] = n.def.hash
		}
	}
	for code := range assumptions {
		result.Assumptions = append(result.Assumptions, code)
	}
	sort.Strings(result.Assumptions)
	if err = ev.align(ec); err != nil {
		return result, err
	}
	result.Coverage = ev.coverage
	if ev.invalid {
		result.Status = "invalid"
		return result, nil
	}
	if ev.unavailable || ev.coverage == 0 {
		return result, nil
	}
	values := map[string]any{}
	for _, n := range nodes {
		if err = ev.budget.charge(1); err != nil {
			return result, err
		}
		vars := map[string]any{}
		for alias, in := range n.def.Inputs {
			vars[alias] = in.Channel
		}
		for _, dep := range n.def.Dependencies {
			vars[dep.Alias] = values[Key(dep.ID, dep.Version)]
		}
		bound, e := n.env.Extend(ev.bindings()...)
		if e != nil {
			return result, problem("evaluation", n.def.key(), "formula", "binding failed")
		}
		prog, e := bound.Program(n.ast, cel.CostLimit(1000000), cel.InterruptCheckFrequency(1))
		if e != nil {
			return result, problem("evaluation", n.def.key(), "formula", "program construction failed: "+e.Error())
		}
		out, _, e := prog.ContextEval(ctx, vars)
		result.OmittedIntervals = append([]OmittedInterval{}, ev.omitted...)
		if ev.failure != nil {
			return result, ev.failure
		}
		if err = ctx.Err(); err != nil {
			return result, err
		}
		if ev.invalid {
			result.Status = "invalid"
			return result, nil
		}
		if ev.unavailable {
			result.Coverage = ev.coverage
			return result, nil
		}
		if e != nil {
			result.Status = "invalid"
			return result, nil
		}
		var native any
		if n.def.Result.Shape == "range" {
			raw, e := out.ConvertToNative(reflect.TypeFor[map[string]float64]())
			if e != nil {
				result.Status = "invalid"
				return result, nil
			}
			m := raw.(map[string]float64)
			if !finite(m["min"]) || !finite(m["max"]) {
				result.Status = "invalid"
				return result, nil
			}
			native = map[string]float64{"min": m["min"], "max": m["max"]}
		} else if n.def.Result.Unit == "EUR" {
			native = out.Value()
			if _, ok := native.(string); !ok {
				result.Status = "invalid"
				return result, nil
			}
		} else {
			native = out.Value()
			if integer, ok := native.(int64); ok {
				native = float64(integer)
			}
			v, ok := native.(float64)
			if !ok || !finite(v) || (n.def.Result.Unit == "%" && (v < 0 || v > 100)) {
				result.Status = "invalid"
				return result, nil
			}
		}
		result.Coverage = ev.coverage
		if ev.coverage+1e-12 < n.def.Quality.MinCoverage {
			ev.unavailable = true
		}
		values[n.def.key()] = native
	}
	if ev.unavailable {
		return result, nil
	}
	result.Value = values[key]
	result.Status = "complete"
	if ev.coverage < 1 || ev.partial {
		result.Status = "partial"
	}
	return result, nil
}

// align finds shared whole-interval boundaries, then admits only uninterrupted valid
// partitions between them. Fine native buckets can aggregate; none are split.
func (ev *evaluation) align(ec EvalContext) error {
	channels := make([]string, 0, len(ev.series))
	for name := range ev.series {
		channels = append(channels, name)
	}
	sort.Strings(channels)
	total := 0
	for _, name := range channels {
		s := ev.series[name]
		total += len(s.points)
		if len(s.points) > MaxPointsPerChannel || total > MaxPoints {
			return problem("resource_limit", "", "inputs", "point limit exceeded")
		}
		if err := ev.budget.reserve(len(s.points) * 8); err != nil {
			return err
		}
		// Allocate exact capacity up front, after reservation; no append growth beyond it.
		s.selected = make([]int, 0, len(s.points))
		for i, p := range s.points {
			if err := ev.budget.charge(1); err != nil {
				return err
			}
			if p.Start.Year() < 1 || p.End.Year() > 9999 || !p.Start.Before(p.End) || (i > 0 && p.Start.Before(s.points[i-1].End)) {
				ev.invalid = true
			}
			if p.Status != "complete" && p.Status != "partial" && p.Status != "unavailable" && p.Status != "invalid" {
				ev.invalid = true
			}
			if p.Status == "invalid" || (p.Value != nil && (!finite(*p.Value) || *p.Value < 0 || (s.input.Unit == "%" && *p.Value > 100))) {
				ev.invalid = true
			}
		}
	}
	if ev.invalid || len(channels) == 0 {
		return nil
	}
	first := ev.series[channels[0]].points
	if err := ev.budget.reserve(len(first) * 2 * 24); err != nil {
		return err
	}
	boundaries := make([]time.Time, 0, len(first)*2)
	for _, p := range first {
		if err := ev.budget.charge(1); err != nil {
			return err
		}
		for _, t := range []time.Time{p.Start, p.End} {
			if !t.Before(ec.Start) && !t.After(ec.End) && (len(boundaries) == 0 || !boundaries[len(boundaries)-1].Equal(t)) {
				boundaries = append(boundaries, t)
			}
		}
	}
	for _, name := range channels[1:] {
		points := ev.series[name].points
		pos, out := 0, 0
		for _, t := range boundaries {
			if err := ev.budget.charge(1); err != nil {
				return err
			}
			for pos < len(points) && points[pos].End.Before(t) {
				pos++
				if err := ev.budget.charge(1); err != nil {
					return err
				}
			}
			if pos < len(points) && (points[pos].Start.Equal(t) || points[pos].End.Equal(t)) {
				boundaries[out] = t
				out++
			}
		}
		boundaries = boundaries[:out]
	}
	positions := make([]int, len(channels))
	ends := make([]int, len(channels))
	covered := 0.0
	for i := 1; i < len(boundaries); i++ {
		start, end := boundaries[i-1], boundaries[i]
		valid := true
		partial := false
		for j, name := range channels {
			s := ev.series[name]
			pos := positions[j]
			for pos < len(s.points) && !s.points[pos].End.After(start) {
				pos++
				if err := ev.budget.charge(1); err != nil {
					return err
				}
			}
			positions[j] = pos
			cursor := start
			for pos < len(s.points) && s.points[pos].Start.Before(end) {
				if err := ev.budget.charge(1); err != nil {
					return err
				}
				p := s.points[pos]
				if !p.Start.Equal(cursor) || p.End.After(end) || p.Value == nil || p.Status == "unavailable" {
					valid = false
				}
				if s.input.Integration != nil && elapsed(p.Start, p.End) > float64(s.input.Integration.MaxGapSeconds) {
					valid = false
				}
				// Trapezoid requires the next explicitly contiguous observation.
				if s.input.Integration != nil && s.input.Integration.Method == "trapezoid" {
					if pos+1 >= len(s.points) || !s.points[pos+1].Start.Equal(p.End) || s.points[pos+1].Value == nil || (s.points[pos+1].Status != "complete" && s.points[pos+1].Status != "partial") {
						valid = false
					}
				}
				partial = partial || p.Status == "partial"
				cursor = p.End
				pos++
			}
			if !cursor.Equal(end) {
				valid = false
			}
			ends[j] = pos
		}
		if !valid {
			continue
		}
		covered += elapsed(start, end)
		ev.partial = ev.partial || partial
		for j, name := range channels {
			s := ev.series[name]
			for k := positions[j]; k < ends[j]; k++ {
				if err := ev.budget.charge(1); err != nil {
					return err
				}
				s.selected = append(s.selected, k)
			}
		}
	}
	ev.coverage = math.Min(1, covered/elapsed(ec.Start, ec.End))
	return nil
}
func (ev *evaluation) aggregate(mode string) func(ref.Val) ref.Val {
	return func(v ref.Val) ref.Val {
		s := ev.series[string(v.(types.String))]
		sum, weighted, duration := 0.0, 0.0, 0.0
		lo, hi := math.Inf(1), math.Inf(-1)
		for _, index := range s.selected {
			if err := ev.budget.charge(1); err != nil {
				ev.failure = err
				return types.NewErr("resource_limit")
			}
			p := s.points[index]
			x := *p.Value
			hours := (elapsed(p.Start, p.End) / 3600)
			if mode == "integrate" {
				ev.partial = true
				if s.input.Integration.Method == "trapezoid" {
					x = (x + *s.points[index+1].Value) / 2
				}
			}
			sum += x
			weighted += x * hours
			duration += hours
			lo = math.Min(lo, x)
			hi = math.Max(hi, x)
		}
		switch mode {
		case "range":
			return types.NewStringInterfaceMap(types.DefaultTypeAdapter, map[string]any{"min": lo, "max": hi})
		case "mean":
			return ev.number(weighted / duration)
		case "peak":
			return ev.number(hi)
		case "integrate":
			return ev.number(weighted)
		default:
			return ev.number(sum)
		}
	}
}
func elapsed(start, end time.Time) float64 {
	return float64(end.Unix()-start.Unix()) + float64(end.Nanosecond()-start.Nanosecond())/1e9
}
func (ev *evaluation) number(value float64) ref.Val {
	if !finite(value) {
		ev.invalid = true
		return types.NewErr("nonfinite arithmetic")
	}
	return types.Double(value)
}
func (ev *evaluation) bindings() []cel.EnvOption {
	s, n := cel.StringType, cel.DoubleType
	unary := func(name, id string, in *cel.Type, fn func(ref.Val) ref.Val) cel.EnvOption {
		return cel.Function(name, cel.Overload(id, []*cel.Type{in}, n, cel.UnaryBinding(fn)))
	}
	binary := func(name, id string, fn func(ref.Val, ref.Val) ref.Val) cel.EnvOption {
		return cel.Function(name, cel.Overload(id, []*cel.Type{n, n}, n, cel.BinaryBinding(fn)))
	}
	return append(ev.extendedBindings(), []cel.EnvOption{
		unary("sumEnergy", "sum_energy", s, ev.aggregate("sum")),
		unary("timeMean", "time_mean", s, ev.aggregate("mean")),
		unary("peak", "peak", s, ev.aggregate("peak")),
		cel.Function("extrema", cel.Overload("extrema_percent", []*cel.Type{s}, cel.MapType(s, n), cel.UnaryBinding(ev.aggregate("range")))),
		cel.Function("integrate", cel.Overload("integrate_power", []*cel.Type{s, s, cel.IntType}, n, cel.FunctionBinding(func(args ...ref.Val) ref.Val { return ev.aggregate("integrate")(args[0]) }))),
		unary("toKWh", "to_kwh", n, func(v ref.Val) ref.Val { return ev.number(float64(v.(types.Double)) / 1000) }),
		unary("toWh", "to_wh", n, func(v ref.Val) ref.Val { return ev.number(float64(v.(types.Double)) * 1000) }),
		unary("toKW", "to_kw", n, func(v ref.Val) ref.Val { return ev.number(float64(v.(types.Double)) / 1000) }),
		binary("ratioPercent", "ratio_percent", func(a, b ref.Val) ref.Val {
			if b == types.Double(0) {
				ev.unavailable = true
				return types.NewErr("zero denominator")
			}
			return ev.number(float64(a.(types.Double)) / float64(b.(types.Double)) * 100)
		}),
		binary("_/_", "divide_double", func(a, b ref.Val) ref.Val {
			if b == types.Double(0) {
				ev.unavailable = true
				return types.NewErr("zero denominator")
			}
			return ev.number(float64(a.(types.Double)) / float64(b.(types.Double)))
		}),
		binary("_*_", "multiply_double", func(a, b ref.Val) ref.Val { return ev.number(float64(a.(types.Double)) * float64(b.(types.Double))) }),
		binary("_+_", "add_double", func(a, b ref.Val) ref.Val { return ev.number(float64(a.(types.Double)) + float64(b.(types.Double))) }),
		binary("_-_", "subtract_double", func(a, b ref.Val) ref.Val { return ev.number(float64(a.(types.Double)) - float64(b.(types.Double))) }),
		cel.Function("_+_", cel.Overload("add_int64", []*cel.Type{cel.IntType, cel.IntType}, cel.IntType, cel.BinaryBinding(func(a, b ref.Val) ref.Val { return a.(types.Int).Add(b) }))),
		cel.Function("_-_", cel.Overload("subtract_int64", []*cel.Type{cel.IntType, cel.IntType}, cel.IntType, cel.BinaryBinding(func(a, b ref.Val) ref.Val { return a.(types.Int).Subtract(b) }))),
		cel.Function("_*_", cel.Overload("multiply_int64", []*cel.Type{cel.IntType, cel.IntType}, cel.IntType, cel.BinaryBinding(func(a, b ref.Val) ref.Val { return a.(types.Int).Multiply(b) }))),
		cel.Function("_/_", cel.Overload("divide_int64", []*cel.Type{cel.IntType, cel.IntType}, cel.IntType, cel.BinaryBinding(func(a, b ref.Val) ref.Val {
			if b == types.Int(0) {
				ev.unavailable = true
				return types.NewErr("zero denominator")
			}
			return a.(types.Int).Divide(b)
		}))),
	}...)
}
func (c *Catalog) testVectors(ctx context.Context, key string) error {
	ctx, cancel := context.WithTimeout(ctx, c.definitions[key].remaining)
	defer cancel()
	d := c.definitions[key].def
	for _, v := range d.TestVectors {
		bundle := Bundle{}
		declared := map[string]string{}
		nodes, err := c.closure(key)
		if err != nil {
			return err
		}
		for _, n := range nodes {
			for alias, in := range n.def.Inputs {
				if old, ok := declared[alias]; ok && old != in.Channel {
					return problem("test_vector", key, "testVectors", "ambiguous transitive input alias")
				}
				declared[alias] = in.Channel
			}
		}
		if len(v.Inputs) != len(declared) {
			return problem("test_vector", key, "testVectors", "provide each transitive input alias exactly once")
		}
		for alias, points := range v.Inputs {
			channel, ok := declared[alias]
			if !ok {
				return problem("unknown_reference", key, "testVectors", "undeclared input alias")
			}
			if old, ok := bundle[channel]; ok && !reflect.DeepEqual(old, points) {
				return problem("test_vector", key, "testVectors", "conflicting channel aliases")
			}
			bundle[channel] = points
		}
		ec := v.Context
		ec.Evidence = map[string]bool{}
		for _, code := range v.Confirmed {
			ec.Evidence[code] = true
		}
		got, err := c.Evaluate(ctx, key, bundle, ec)
		if err != nil {
			return err
		}
		if got.Status != v.Expected.Status || math.Abs(got.Coverage-v.Expected.Coverage) > v.Expected.Tolerance || !equalValue(got.Value, v.Expected.Value, v.Expected.Tolerance) {
			return problem("test_vector", key, "testVectors", fmt.Sprintf("vector %q failed", v.Name))
		}
	}
	return nil
}
func equalValue(a, b any, tolerance float64) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	if x, ok := a.(string); ok {
		y, ok := b.(string)
		return ok && x == y
	}
	if x, ok := a.(float64); ok {
		y, ok := b.(float64)
		return ok && finite(x) && finite(y) && math.Abs(x-y) <= tolerance
	}
	x, ok := a.(map[string]float64)
	if !ok {
		return false
	}
	y, ok := b.(map[string]any)
	if !ok || len(y) != 2 {
		return false
	}
	for _, key := range []string{"min", "max"} {
		v, ok := y[key].(float64)
		if !ok || !finite(v) || !finite(x[key]) || math.Abs(x[key]-v) > tolerance {
			return false
		}
	}
	return true
}

// IsResourceLimit distinguishes bounded work rejection from data quality results.
func IsResourceLimit(err error) bool {
	var diagnostic *Diagnostic
	return errors.As(err, &diagnostic) && diagnostic.Code == "resource_limit"
}
