package auth

import (
	"encoding/hex"
	"encoding/json"
	"github.com/LeonNonnast/ekd_board/internal/live"
	"io"
	"net/http"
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
	return s.kpiRoutes(w, r)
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
