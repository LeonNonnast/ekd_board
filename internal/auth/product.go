package auth

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"github.com/LeonNonnast/ekd_board/internal/live"
	"io"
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

func daySeries(data provider.Data, channels []string, from, to time.Time) live.DayResponse {
	return live.DaySeries(data, channels, from, to)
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
