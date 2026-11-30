package analytics

import (
	"github.com/LeonNonnast/ekd_board/internal/api/gen"
	"github.com/LeonNonnast/ekd_board/internal/kpi"
	"github.com/LeonNonnast/ekd_board/internal/provider"
	"time"
)

type Point struct {
	Start       time.Time   `json:"start"`
	End         time.Time   `json:"end"`
	Measurement Measurement `json:"measurement"`
}
type Entry struct {
	Channel           string      `json:"channel"`
	Method            string      `json:"method"`
	Points            []Point     `json:"points"`
	Total             Measurement `json:"total"`
	DefinitionID      string      `json:"definitionId"`
	DefinitionVersion string      `json:"definitionVersion"`
	DefinitionHash    string      `json:"definitionHash"`
}
type SeriesResponse struct {
	Window     gen.Window `json:"window"`
	Series     []Entry    `json:"series"`
	Conclusion Sentence   `json:"conclusion"`
}

func Series(snap Snapshot, channels []string, data []provider.Data, kpis Response, ec kpi.EvalContext) SeriesResponse {
	out := SeriesResponse{Window: kpis.Window, Series: []Entry{}, Conclusion: kpis.Conclusion}
	for _, ch := range channels {
		entry := Entry{Channel: ch, Method: "native", Points: []Point{}}
		for _, info := range snap.Definitions {
			key := kpi.Key(info.ID, info.Version)
			role := snap.Catalog.Role(key)
			if role != "energy_total" && role != "level_range" {
				continue
			}
			inputs := snap.Catalog.Inputs(key)
			in, ok := inputs[ch]
			if !ok || len(inputs) != 1 {
				continue
			}
			for _, result := range kpis.Results {
				if result.ID == info.ID {
					entry.DefinitionID = info.ID
					entry.DefinitionVersion = result.DefinitionVersion
					entry.DefinitionHash = result.DefinitionHash
					entry.Total = result.Result
					entry.Total.Unit = in.Unit
					if value, ok := entry.Total.Value.(float64); ok && result.Result.Unit == "kWh" {
						entry.Total.Value = value * 1000
					}
					if role == "level_range" {
						entry.Total.Value = nil
						entry.Total.Quality = "unavailable"
					}
				}
			}
			bundle := Bundle(data, inputs, ec)
			for _, p := range bundle[ch] {
				quality := p.Status
				var value any
				valid := 0.0
				if p.Value != nil && (quality == "complete" || quality == "partial") {
					value = *p.Value
					if quality == "complete" {
						valid = 1
					}
				}
				seconds := p.End.Sub(p.Start).Seconds()
				entry.Points = append(entry.Points, Point{p.Start, p.End, Measurement{value, in.Unit, quality, gen.Coverage{RequestedSeconds: float32(seconds), ValidSeconds: float32(seconds * valid), Ratio: float32(valid)}}})
			}
			break
		}
		out.Series = append(out.Series, entry)
	}
	return out
}
