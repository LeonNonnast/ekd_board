package auth

import (
	"encoding/hex"
	"encoding/json"
	"github.com/LeonNonnast/ekd_board/internal/live"
	"github.com/LeonNonnast/ekd_board/internal/syncer"
	"io"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/LeonNonnast/ekd_board/internal/api/gen"
	authsql "github.com/LeonNonnast/ekd_board/internal/auth/gen"
	"github.com/LeonNonnast/ekd_board/internal/provider"
)

// productRoutes runs inside the existing finite-response authorization fence.
func (s *Service) productRoutes(w http.ResponseWriter, r *http.Request) bool {
	if (r.URL.Path == "/v1/export" && r.Method == "POST") || (strings.HasPrefix(r.URL.Path, "/v1/export/") && r.Method == "GET") {
		s.accountRights(w, r)
		return true
	}
	if r.URL.Path == "/v1/sync-status" && r.Method == "GET" {
		access, _ := FromContext(r.Context())
		if !access.Authorized || !access.AccountID.Valid {
			fail(w, 403, "continuity_required")
			return true
		}
		out, err := syncer.Status(r.Context(), s.db, access.AccountID.UUID, access.Installations)
		if err == nil && out.State == gen.SyncStatusStateDisabled {
			var estimate int
			estimate, err = syncer.OfferEstimate(r.Context(), s.db, access.AccountID.UUID, len(access.Installations), time.Now())
			if err == nil {
				out.EstimatedRemainingSeconds = &estimate
			}
		}
		if err != nil {
			respondError(w, err)
		} else {
			writeJSON(w, out)
		}
		return true
	}
	if r.URL.Path == "/v1/sync-consent" && (r.Method == "GET" || r.Method == "PUT") {
		s.consent(w, r)
		return true
	}
	if r.URL.Path == "/v1/preferences" && (r.Method == "GET" || r.Method == "PUT") {
		s.preferences(w, r)
		return true
	}
	return s.settingRoutes(w, r) || s.kpiRoutes(w, r)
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
	tx, err := s.db.BeginTx(r.Context(), nil)
	if err != nil {
		respondError(w, err)
		return
	}
	defer func() { _ = tx.Rollback() }()
	q := authsql.New(tx)
	if err = lockSettingSession(r, q, access, current); err != nil {
		respondError(w, err)
		return
	}
	if r.Method == "PUT" {
		r.Body = http.MaxBytesReader(w, r.Body, 16384)
		var value gen.Preferences
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		if decoder.Decode(&value) != nil || decoder.Decode(new(any)) != io.EOF || (value.Language != "de" && value.Language != "en") || (value.Theme != "system" && value.Theme != "light" && value.Theme != "dark") || (value.DisplayMode != "simple" && value.DisplayMode != "detailed" && value.DisplayMode != "analysis") || value.HomeLayout == nil || len(value.HomeLayout) > 100 {
			fail(w, 400, "invalid_request")
			return
		}
		if value.DismissedHints != nil {
			if len(*value.DismissedHints) > 100 {
				fail(w, 400, "invalid_request")
				return
			}
			for _, hint := range *value.DismissedHints {
				if len(hint) == 0 || len(hint) > 100 {
					fail(w, 400, "invalid_request")
					return
				}
			}
		}
		if value.OfferDeclinedUntil != nil && (value.OfferDeclinedUntil.Year() < 1 || value.OfferDeclinedUntil.Year() > 9999) {
			fail(w, 400, "invalid_request")
			return
		}

		seenCards := map[string]bool{}
		for _, card := range value.HomeLayout {
			if len(card.CardId) == 0 || len(card.CardId) > 100 || seenCards[card.CardId] {
				fail(w, 400, "invalid_request")
				return
			}
			seenCards[card.CardId] = true
		}

		// A stale tab must not resurrect one-time hints dismissed elsewhere.
		if err = q.LockAccountSettings(r.Context(), access.AccountID.UUID); err != nil {
			respondError(w, err)
			return
		}
		existing, err := q.GetPreferences(r.Context(), access.AccountID.UUID)
		if err != nil {
			respondError(w, err)
			return
		}
		var previous gen.Preferences
		if json.Unmarshal(existing, &previous) != nil {
			fail(w, 500, "internal_error")
			return
		}
		// Counters are server-owned. A stale tab cannot clear a refusal.
		value.LoginCount = previous.LoginCount
		if previous.OfferDeclinedUntil != nil && (value.OfferDeclinedUntil == nil || value.OfferDeclinedUntil.Before(*previous.OfferDeclinedUntil)) {
			value.OfferDeclinedUntil = previous.OfferDeclinedUntil
		} else if value.OfferDeclinedUntil != nil && (previous.OfferDeclinedUntil == nil || value.OfferDeclinedUntil.After(*previous.OfferDeclinedUntil)) {
			until := time.Now().UTC().Add(90 * 24 * time.Hour)
			value.OfferDeclinedUntil = &until
		}
		hints := []string{}
		for _, list := range []*[]string{previous.DismissedHints, value.DismissedHints} {
			if list == nil {
				continue
			}
			for _, hint := range *list {
				if !slices.Contains(hints, hint) {
					hints = append(hints, hint)
				}
			}
		}
		if len(hints) > 100 {
			fail(w, 400, "invalid_request")
			return
		}
		slices.Sort(hints)
		value.DismissedHints = &hints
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
	if err = tx.Commit(); err != nil {
		respondError(w, err)
		return
	}
	writeJSON(w, value)
}
