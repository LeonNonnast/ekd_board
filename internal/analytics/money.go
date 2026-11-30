package analytics

import (
	"context"
	"github.com/LeonNonnast/ekd_board/internal/kpi"
	"github.com/LeonNonnast/ekd_board/internal/provider"
	"time"
)

type MoneyRow struct {
	Start  time.Time `json:"start"`
	End    time.Time `json:"end"`
	Kind   string    `json:"kind"`
	Rate   string    `json:"rate"`
	Energy Result    `json:"energy"`
	Amount Result    `json:"amount"`
}
type MoneyMonth struct {
	Start   time.Time `json:"start"`
	Results []Result  `json:"results"`
}
type MoneyDetails struct {
	Rows   []MoneyRow   `json:"rows"`
	Months []MoneyMonth `json:"months"`
}

// MoneyBreakdown evaluates the same immutable data/definition snapshot. It never
// fetches or splits native buckets and performs no independent money arithmetic.
func MoneyBreakdown(ctx context.Context, snap Snapshot, data []provider.Data, ec kpi.EvalContext) (*MoneyDetails, error) {
	out := &MoneyDetails{Rows: []MoneyRow{}, Months: []MoneyMonth{}}
	for _, kind := range []string{"import", "export"} {
		ids := []string{"E03", "G01"}
		if kind == "export" {
			ids = []string{"E04", "G02"}
		}
		for _, tariff := range ec.Tariffs[kind] {
			part := ec
			if tariff.Start.After(part.Start) {
				part.Start = tariff.Start
			}
			if tariff.End.Before(part.End) {
				part.End = tariff.End
			}
			if !part.Start.Before(part.End) {
				continue
			}
			result, err := Evaluate(ctx, snap, ids, data, part)
			if err != nil {
				return nil, err
			}
			out.Rows = append(out.Rows, MoneyRow{part.Start, part.End, kind, tariff.CentsPerKWh, result.Results[0], result.Results[1]})
		}
	}
	loc, err := time.LoadLocation(ec.Timezone)
	if err != nil {
		return nil, err
	}
	at := ec.Start.In(loc)
	month := time.Date(at.Year(), at.Month(), 1, 0, 0, 0, 0, loc)
	for month.Before(ec.End) {
		part := ec
		part.Start = month.UTC()
		part.End = month.AddDate(0, 1, 0).UTC()
		if part.Start.Before(ec.Start) {
			part.Start = ec.Start
		}
		if part.End.After(ec.End) {
			part.End = ec.End
		}
		result, err := Evaluate(ctx, snap, []string{"G01", "G02"}, data, part)
		if err != nil {
			return nil, err
		}
		out.Months = append(out.Months, MoneyMonth{part.Start, result.Results})
		month = month.AddDate(0, 1, 0)
	}
	return out, nil
}
