package auth

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"github.com/LeonNonnast/ekd_board/internal/live"
	"io"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/LeonNonnast/ekd_board/internal/api/gen"
	authsql "github.com/LeonNonnast/ekd_board/internal/auth/gen"
	"github.com/LeonNonnast/ekd_board/internal/provider"
)

// productRoutes runs inside the existing finite-response authorization fence.
func (s *Service) productRoutes(w http.ResponseWriter, r *http.Request) bool {
	if r.URL.Path == "/v1/preferences" && (r.Method == "GET" || r.Method == "PUT") {
		s.preferences(w, r)
		return true
	}
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) != 4 || parts[0] != "v1" || parts[1] != "installations" || parts[3] != "series" || r.Method != "GET" {
		return false
	}
	q := provider.Query{Kind: provider.Work, Scope: provider.Common, Period: provider.Day, LocalDate: r.URL.Query().Get("date"), Resolution: "60m"}
	from, to, err := provider.Bounds(q)
	if err != nil || r.URL.Query().Get("period") != "day" {
		fail(w, 400, "invalid_request")
		return true
	}
	channels := strings.Split(r.URL.Query().Get("channels"), ",")
	seen := map[string]bool{}
	for _, ch := range channels {
		if seen[ch] || (ch != "pv" && ch != "total_load" && ch != "grid_import" && ch != "grid_export" && ch != "wallbox" && ch != "heat_pump" && ch != "heating_rod") {
			fail(w, 400, "invalid_request")
			return true
		}
		seen[ch] = true
	}
	now := time.Now().UTC()
	if !from.Before(now) {
		fail(w, 400, "invalid_request")
		return true
	}
	if to.After(now) {
		to = now
	}
	data := provider.Data{}
	for _, scope := range []provider.Scope{provider.Common, provider.Consumption} {
		needed := false
		for _, ch := range channels {
			device := ch == "wallbox" || ch == "heat_pump" || ch == "heating_rod"
			if (scope == provider.Consumption) == device {
				needed = true
			}
		}
		if !needed {
			continue
		}
		q.Scope = scope
		grant, err := s.dataGrant(r, parts[2], &q)
		if err != nil {
			fail(w, 404, "not_found")
			return true
		}
		result, err := grant.Fetch(r.Context())
		if err != nil {
			var access *live.AccessError
			if errors.As(err, &access) {
				switch access.Status {
				case "session_ended":
					fail(w, 401, "session_expired")
				case "scope_revoked":
					fail(w, 403, "scope_revoked")
				case "throttled":
					if access.RetryAt != nil {
						writeFailure(w, 429, "provider_rate_limited", *access.RetryAt)
					} else {
						fail(w, 503, "provider_unavailable")
					}
				default:
					fail(w, 503, "provider_unavailable")
				}
			} else {
				respondError(w, err)
			}
			return true
		}
		data.Series = append(data.Series, result.Series...)
		if result.FetchedAt.After(data.FetchedAt) {
			data.FetchedAt = result.FetchedAt
		}
	}
	out := daySeries(data, channels, from, to)
	writeJSON(w, out)
	return true
}

type dayEntry struct {
	Channel provider.Channel  `json:"channel"`
	Method  string            `json:"method"`
	Points  []gen.SeriesPoint `json:"points"`
	Total   gen.Value         `json:"total"`
}
type dayResponse struct {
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
func daySeries(data provider.Data, channels []string, from, to time.Time) dayResponse {
	out := dayResponse{Window: gen.Window{Start: from, End: to, Timezone: "Europe/Berlin", DataAsOf: data.FetchedAt}, Series: []dayEntry{}}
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
func (s *Service) preferences(w http.ResponseWriter, r *http.Request) {
	access, _ := FromContext(r.Context())
	if !access.Authorized || !access.AccountID.Valid {
		fail(w, 403, "continuity_required")
		return
	}
	// Serialize this short account-setting commit with logout/rotation. No provider
	// or other network call runs while the auth mutex is held here.
	s.mu.Lock()
	defer s.mu.Unlock()
	hash, err := hex.DecodeString(access.SessionHash)
	if err != nil {
		fail(w, 401, "session_expired")
		return
	}
	current, key, err := s.loadHash(r.Context(), hash)
	clear(key)
	if err != nil {
		respondError(w, err)
		return
	}
	if !current.Authorized || current.AccountID != access.AccountID {
		fail(w, 403, "continuity_required")
		return
	}
	q := authsql.New(s.db)
	if r.Method == "PUT" {
		r.Body = http.MaxBytesReader(w, r.Body, 16384)
		var value gen.Preferences
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		if decoder.Decode(&value) != nil || decoder.Decode(new(any)) != io.EOF || (value.Language != "de" && value.Language != "en") || (value.Theme != "system" && value.Theme != "light" && value.Theme != "dark") || (value.DisplayMode != "simple" && value.DisplayMode != "detailed" && value.DisplayMode != "analysis") || value.HomeLayout == nil || len(value.HomeLayout) > 100 {
			fail(w, 400, "invalid_request")
			return
		}
		for _, card := range value.HomeLayout {
			if len(card.CardId) == 0 || len(card.CardId) > 100 {
				fail(w, 400, "invalid_request")
				return
			}
		}
		raw, err := json.Marshal(value)
		if err != nil {
			respondError(w, err)
			return
		}
		if err = q.SavePreferences(r.Context(), authsql.SavePreferencesParams{AccountID: access.AccountID.UUID, Value: raw}); err != nil {
			respondError(w, err)
			return
		}
	}
	raw, err := q.GetPreferences(r.Context(), access.AccountID.UUID)
	if err != nil {
		respondError(w, err)
		return
	}
	defaults := []byte(`{"language":"de","theme":"system","displayMode":"simple","homeLayout":[],"arrivalDismissed":false}`)
	var value gen.Preferences
	if json.Unmarshal(defaults, &value) != nil || json.Unmarshal(raw, &value) != nil {
		fail(w, 500, "internal_error")
		return
	}
	writeJSON(w, value)
}
