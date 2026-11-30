package live

import (
	"github.com/LeonNonnast/ekd_board/internal/api/gen"
	"github.com/LeonNonnast/ekd_board/internal/provider"
	"math"
	"time"
)

type dayEntry struct {
	Channel provider.Channel  `json:"channel"`
	Method  string            `json:"method"`
	Points  []gen.SeriesPoint `json:"points"`
	Total   gen.Value         `json:"total"`
}
type DayResponse struct {
	Window gen.Window `json:"window"`
	Series []dayEntry `json:"series"`
}

func measurement(value *float64, quality provider.Quality, valid, requested float64) gen.Value {
	if value != nil && (provider.ValueQuality(value, provider.WattHour) == provider.Invalid || *value > math.MaxFloat32) {
		quality = provider.Invalid
		value = nil
		valid = 0
	}

	out := gen.Value{Unit: "Wh", Quality: gen.Quality(quality), Coverage: gen.Coverage{RequestedSeconds: float32(requested), ValidSeconds: float32(valid), Ratio: float32(valid / requested)}}
	if value != nil && (quality == provider.Complete || quality == provider.Partial) {
		v := float32(*value)
		out.Value = &v
	}
	return out
}

// Native Wh intervals only: no power integration, extrapolation or splitting of
// an unfinished bucket. Coverage measures valid time, including explicit gaps.
func DaySeries(data provider.Data, channels []string, from, to time.Time) DayResponse {
	out := DayResponse{Window: gen.Window{Start: from, End: to, Timezone: "Europe/Berlin", DataAsOf: data.FetchedAt}, Series: []dayEntry{}}
	for _, ch := range channels {
		entry := dayEntry{Channel: provider.Channel(ch), Method: "native", Points: []gen.SeriesPoint{}}
		samples := []provider.Sample{}
		invalid := false
		for _, series := range data.Series {
			if string(series.Channel) != ch || series.Unit != provider.WattHour {
				continue
			}
			if series.Quality == provider.Invalid {
				invalid = true
			}
			for _, sample := range series.Samples {
				if sample.To.After(to) {
					continue
				}
				samples = append(samples, sample)
			}
		}
		quality := provider.Summarize(samples, from, to)
		if invalid {
			quality = provider.Invalid
		}
		sum, valid := 0.0, 0.0
		available := false
		for _, sample := range samples {
			if !sample.From.Before(sample.To) || sample.From.Before(from) || sample.To.After(to) {
				continue
			}
			duration := sample.To.Sub(sample.From).Seconds()
			q := sample.Quality
			if sample.Value == nil && q != provider.Invalid {
				q = provider.UnavailableQuality
			}
			if provider.ValueQuality(sample.Value, provider.WattHour) == provider.Invalid {
				q = provider.Invalid
				quality = provider.Invalid
			}
			seconds := 0.0
			if sample.Value != nil && (q == provider.Complete || q == provider.Partial) {
				available = true
				sum += *sample.Value
				if q == provider.Complete {
					seconds = duration
					valid += duration
				}
			}
			entry.Points = append(entry.Points, gen.SeriesPoint{Start: sample.From, End: sample.To, Measurement: measurement(sample.Value, q, seconds, duration)})
		}
		var value *float64
		if available && quality != provider.Invalid {
			value = &sum
		} else if quality != provider.Invalid {
			quality = provider.UnavailableQuality
		}
		if quality == provider.Invalid {
			valid = 0
			for i := range entry.Points {
				entry.Points[i].Measurement = measurement(nil, provider.Invalid, 0, entry.Points[i].End.Sub(entry.Points[i].Start).Seconds())
			}
		}
		entry.Total = measurement(value, quality, valid, to.Sub(from).Seconds())
		out.Series = append(out.Series, entry)
	}
	return out
}
