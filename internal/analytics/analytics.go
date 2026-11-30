// Package analytics adapts authorized readings to the versioned KPI engine.
// A Source is scoped by its caller; a future consent-bound DB adapter can satisfy
// the same interface without changing LIVE data access or the calculation kernel.
package analytics

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"time"

	"github.com/LeonNonnast/ekd_board/internal/api/gen"
	"github.com/LeonNonnast/ekd_board/internal/kpi"
	"github.com/LeonNonnast/ekd_board/internal/provider"
)

type Source interface {
	Read(context.Context, provider.Query) (provider.Data, error)
}
type ReadFunc func(context.Context, provider.Query) (provider.Data, error)

func (f ReadFunc) Read(ctx context.Context, q provider.Query) (provider.Data, error) {
	return f(ctx, q)
}

type Sentence struct {
	Key    string         `json:"key"`
	Values map[string]any `json:"values"`
}
type Result struct {
	OmittedIntervals     []kpi.OmittedInterval `json:"omittedIntervals"`
	ID                   string                `json:"id"`
	DefinitionVersion    string                `json:"definitionVersion"`
	ConfigurationVersion string                `json:"configurationVersion,omitempty"`
	DefinitionHash       string                `json:"definitionHash"`
	Result               Measurement           `json:"result"`
	Assumptions          []string              `json:"assumptions"`
}
type Measurement struct {
	Value    any          `json:"value"`
	Unit     string       `json:"unit"`
	Quality  string       `json:"quality"`
	Coverage gen.Coverage `json:"coverage"`
}
type Response struct {
	Money      *MoneyDetails `json:"money,omitempty"`
	Window     gen.Window    `json:"window"`
	Results    []Result      `json:"results"`
	Conclusion Sentence      `json:"conclusion"`
}

type Snapshot struct {
	Catalog     *kpi.Catalog
	Definitions []kpi.Info
}

// Read fetches each necessary kind/scope once, through the caller's budget/cache.
// No NOW or inventory calls are added to historical requests.
func Read(ctx context.Context, source Source, q provider.Query, inputs map[string]kpi.Input) ([]provider.Data, error) {
	queries := []provider.Query{}
	seen := map[string]bool{}
	for _, in := range inputs {
		request := q
		request.Scope = provider.Common
		request.Kind = provider.Work
		request.Resolution = "60m"
		if in.Kind == "power" {
			request.Kind = provider.Power
			request.Resolution = "15m"
		}
		if in.Channel == "wallbox" || in.Channel == "heat_pump" || in.Channel == "heating_rod" {
			request.Scope = provider.Consumption
		}
		if in.Channel == "battery_soc" {
			request.Scope = provider.SOC
			request.Resolution = "15m"
		}
		key := string(request.Kind) + ":" + string(request.Scope)
		if !seen[key] {
			seen[key] = true
			queries = append(queries, request)
		}
	}
	// Stable order makes paid calls and failures reproducible.
	sort.Slice(queries, func(i, j int) bool {
		return string(queries[i].Kind)+string(queries[i].Scope) < string(queries[j].Kind)+string(queries[j].Scope)
	})
	out := []provider.Data{}
	for _, request := range queries {
		d, err := source.Read(ctx, request)
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, nil
}

func Context(data []provider.Data, from, to time.Time) kpi.EvalContext {
	var asOf time.Time
	for _, d := range data {
		if asOf.IsZero() || d.FetchedAt.Before(asOf) {
			asOf = d.FetchedAt
		}
	}
	return kpi.EvalContext{Start: from, End: to, Timezone: "Europe/Berlin", DataAsOf: asOf}
}
func Bundle(data []provider.Data, inputs map[string]kpi.Input, ec kpi.EvalContext) kpi.Bundle {
	out := kpi.Bundle{}
	for ch, in := range inputs {
		for _, d := range data {
			for _, s := range d.Series {
				if string(s.Channel) != ch || string(s.Unit) != in.Unit {
					continue
				}
				for _, p := range s.Samples {
					// Provider responses can include future/unfinished native buckets.
					if p.From.Before(ec.Start) || p.To.After(ec.End) {
						continue
					}
					quality := string(p.Quality)
					if s.Quality == provider.Invalid {
						quality = "invalid"
					}
					if p.Derived && quality != "invalid" {
						quality = "unavailable"
					}
					out[ch] = append(out[ch], kpi.Interval{Start: p.From, End: p.To, Value: p.Value, Status: quality})
				}
			}
		}
	}
	return out
}
func Measure(r kpi.KpiResult, ec kpi.EvalContext) Measurement {
	seconds := ec.End.Sub(ec.Start).Seconds()
	return Measurement{r.Value, r.Unit, r.Status, gen.Coverage{RequestedSeconds: float32(seconds), ValidSeconds: float32(seconds * r.Coverage), Ratio: float32(r.Coverage)}}
}
func Evaluate(ctx context.Context, snap Snapshot, ids []string, data []provider.Data, ec kpi.EvalContext) (Response, error) {
	out := Response{Window: gen.Window{Start: ec.Start, End: ec.End, Timezone: gen.Timezone(ec.Timezone), DataAsOf: ec.DataAsOf}, Results: []Result{}}
	definitions := map[string]kpi.Info{}
	for _, d := range snap.Definitions {
		definitions[d.ID] = d
	}
	for _, id := range ids {
		info, ok := definitions[id]
		if !ok {
			return out, fmt.Errorf("unknown definition")
		}
		key := kpi.Key(info.ID, info.Version)
		evaluationContext := ec
		if ec.Thresholds != nil {
			thresholds := snap.Catalog.DefaultThresholds(key)
			thresholds.BatteryEmptyPercent = ec.Thresholds.BatteryEmptyPercent
			thresholds.BatteryFullPercent = ec.Thresholds.BatteryFullPercent
			evaluationContext.Thresholds = &thresholds
		}
		r, err := snap.Catalog.Evaluate(ctx, key, Bundle(data, snap.Catalog.Inputs(key), evaluationContext), evaluationContext)
		if err != nil {
			return out, err
		}
		if info.Status == "disabled" {
			r.Value = nil
			r.Status = "unavailable"
		}
		out.Results = append(out.Results, Result{ConfigurationVersion: r.ConfigurationVersion, ID: id, DefinitionVersion: strconv.Itoa(info.Version), DefinitionHash: info.Hash, Result: Measure(r, ec), Assumptions: r.Assumptions, OmittedIntervals: r.OmittedIntervals})
	}
	out.Conclusion = Conclusion(out.Results)
	return out, nil
}

// Sentences contain only values already present in the API's KPI results.
func Conclusion(results []Result) Sentence {
	values := map[string]any{}
	partial := false
	for _, r := range results {
		if r.Result.Value == nil {
			continue
		}
		if r.ID == "E09_NOT_GRID" && r.Result.Quality == "complete" {
			return Sentence{"history.notFromGrid", map[string]any{"percent": r.Result.Value}}
		}
		if r.Result.Quality != "complete" && r.Result.Quality != "partial" {
			continue
		}
		switch r.ID {
		case "E01":
			values["solar"] = r.Result.Value
			partial = partial || r.Result.Quality == "partial"
		case "E03":
			values["imported"] = r.Result.Value
			partial = partial || r.Result.Quality == "partial"
		}
	}
	if len(values) == 2 {
		if partial {
			return Sentence{"history.energyPartial", values}
		}
		return Sentence{"history.energy", values}
	}
	return Sentence{"history.unavailable", map[string]any{}}
}
