package auth

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/LeonNonnast/ekd_board/internal/live"
	"github.com/google/uuid"
	"net/http"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/LeonNonnast/ekd_board/internal/analytics"
	authsql "github.com/LeonNonnast/ekd_board/internal/auth/gen"
	"github.com/LeonNonnast/ekd_board/internal/kpi"
	"github.com/LeonNonnast/ekd_board/internal/kpiregistry"
	"github.com/LeonNonnast/ekd_board/internal/provider"
	"github.com/LeonNonnast/ekd_board/internal/syncer"
)

func (s *Service) kpiSnapshot(ctx context.Context) (analytics.Snapshot, error) {
	snap, err := kpiregistry.New(s.db).Snapshot(ctx)
	if err != nil {
		return analytics.Snapshot{}, err
	}
	if snap.Generation == 1 && len(snap.Manifest) == 0 {
		return analytics.Snapshot{Catalog: s.kpis, Definitions: s.kpis.Definitions()}, nil
	}
	infos := []kpi.Info{}
	for _, info := range snap.Manifest {
		infos = append(infos, info)
	}
	sort.Slice(infos, func(i, j int) bool { return infos[i].ID < infos[j].ID })
	return analytics.Snapshot{Catalog: snap.Catalog, Definitions: infos}, nil
}
func (s *Service) definitionLanguage(r *http.Request) (string, error) {
	lang := "de"
	access, _ := FromContext(r.Context())
	if access.Authorized && access.AccountID.Valid {
		raw, err := authsql.New(s.db).GetPreferences(r.Context(), access.AccountID.UUID)
		if err != nil {
			return "", err
		}
		var p struct {
			Language string `json:"language"`
		}
		if json.Unmarshal(raw, &p) != nil {
			return "", errors.New("invalid preferences")
		}
		if p.Language == "en" {
			lang = "en"
		}
	}
	best := -1.0
	for _, entry := range strings.Split(r.Header.Get("Accept-Language"), ",") {
		parts := strings.Split(strings.TrimSpace(entry), ";")
		tag := strings.ToLower(strings.Split(parts[0], "-")[0])
		weight := 1.0
		if len(parts) > 1 {
			var err error
			weight, err = strconv.ParseFloat(strings.TrimPrefix(strings.TrimSpace(parts[1]), "q="), 64)
			if err != nil || weight > 1 || weight < 0 {
				continue
			}
		}
		if (tag == "de" || tag == "en") && weight > 0 && weight > best {
			best = weight
			lang = tag
		}
	}
	return lang, nil
}

func (s *Service) kpiRoutes(w http.ResponseWriter, r *http.Request) bool {
	if r.Method != "GET" {
		return false
	}
	if r.URL.Path == "/v1/kpis/definitions" {
		snap, err := s.kpiSnapshot(r.Context())
		if err != nil {
			respondError(w, err)
			return true
		}
		lang, err := s.definitionLanguage(r)
		if err != nil {
			respondError(w, err)
			return true
		}
		out := []kpi.PublicDefinition{}
		for _, info := range snap.Definitions {
			out = append(out, snap.Catalog.Public(kpi.Key(info.ID, info.Version), lang))
		}
		// Disabled explanations remain discoverable even with an active DB manifest.
		for _, info := range s.kpis.Definitions() {
			if info.Status == "disabled" && snap.Catalog.Source(kpi.Key(info.ID, info.Version)) == nil {
				out = append(out, s.kpis.Public(kpi.Key(info.ID, info.Version), lang))
			}
		}
		w.Header().Set("Content-Language", lang)
		w.Header().Set("Vary", "Accept-Language")
		writeJSON(w, out)
		return true
	}
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) != 4 || parts[0] != "v1" || parts[1] != "installations" || (parts[3] != "kpis" && parts[3] != "series") {
		return false
	}
	allowed := map[string]bool{"period": true, "date": true}
	if parts[3] == "kpis" {
		allowed["ids"] = true
	} else {
		allowed["channels"] = true
	}
	for name, values := range r.URL.Query() {
		if len(values) != 1 || !allowed[name] {
			fail(w, 400, "invalid_request")
			return true
		}
	}

	q := provider.Query{Kind: provider.Work, Scope: provider.Common, Period: provider.Period(r.URL.Query().Get("period")), LocalDate: r.URL.Query().Get("date"), Resolution: "60m"}
	from, to, err := provider.Bounds(q)
	now := time.Now().UTC()
	if err != nil || !from.Before(now) {
		fail(w, 400, "invalid_request")
		return true
	}
	if to.After(now) {
		to = now
	}
	snap, err := s.kpiSnapshot(r.Context())
	if err != nil {
		respondError(w, err)
		return true
	}
	ids := strings.Split(r.URL.Query().Get("ids"), ",")
	channels := []string{}
	if parts[3] == "series" {
		channels = strings.Split(r.URL.Query().Get("channels"), ",")
		ids = []string{}
		for _, ch := range channels {
			id, ok := seriesDefinition(snap, ch)
			if !ok {
				fail(w, 400, "invalid_request")
				return true
			}
			ids = append(ids, id)
		}
		// Sentences share this request's data and definition snapshot. No extra reads.
		for _, id := range []string{"E01", "E03", "E09_NOT_GRID"} {
			if containsDefinition(snap, id) && !slices.Contains(ids, id) && ((id == "E01" && slices.Contains(channels, "pv")) || (id == "E03" && slices.Contains(channels, "grid_import")) || (id == "E09_NOT_GRID" && slices.Contains(channels, "grid_import") && slices.Contains(channels, "total_load"))) {
				ids = append(ids, id)
			}
		}
	}
	if len(ids) > 32 || len(channels) > 11 {
		fail(w, 400, "invalid_request")
		return true
	}
	byID := map[string]kpi.Info{}
	for _, info := range snap.Definitions {
		byID[info.ID] = info
	}
	requested := map[string]bool{}
	inputs := map[string]kpi.Input{}
	for _, id := range ids {
		info, ok := byID[id]
		if !ok || requested[id] {
			fail(w, 400, "invalid_request")
			return true
		}
		requested[id] = true
		if info.Status == "disabled" {
			continue
		}
		for _, in := range snap.Catalog.Inputs(kpi.Key(id, info.Version)) {
			inputs[in.Channel+":"+in.Unit] = in
		}
	}
	source := analytics.ReadFunc(func(ctx context.Context, q provider.Query) (provider.Data, error) {
		grant, err := s.dataGrant(r, parts[2], &q)
		if err != nil {
			return provider.Data{}, err
		}
		fetch := func(ctx context.Context, query provider.Query) (provider.Data, error) {
			g, e := s.dataGrant(r, parts[2], &query)
			if e != nil {
				return provider.Data{}, e
			}
			return g.Fetch(ctx)
		}
		access, _ := FromContext(r.Context())
		if access.Authorized && access.AccountID.Valid {
			installation, e := uuid.Parse(parts[2])
			if e != nil {
				return provider.Data{}, e
			}
			// Revalidate this session even when all requested data comes from storage.
			if e = grant.Check(ctx, func() error { return nil }); e != nil {
				return provider.Data{}, e
			}
			return syncer.Read(ctx, s.db, access.AccountID.UUID, installation, q, now, fetch)
		}
		return fetch(ctx, q)
	})
	data, err := analytics.Read(r.Context(), source, q, inputs)
	if err != nil {
		respondDataError(w, err)
		return true
	}
	ec := analytics.Context(data, from, to)
	installationID, _ := uuid.Parse(parts[2])
	ec.Tariffs, err = s.tariffContext(r, installationID)
	if err != nil {
		respondError(w, err)
		return true
	}
	if err = s.applySettingThresholds(r, installationID, &ec); err != nil {
		respondError(w, err)
		return true
	}
	// A request consisting only of disabled definitions performs no provider I/O.
	if ec.DataAsOf.IsZero() {
		ec.DataAsOf = now
	}
	out, err := analytics.Evaluate(r.Context(), snap, ids, data, ec)
	if err != nil {
		respondError(w, err)
		return true
	}
	if q.Period == provider.Month && parts[3] == "kpis" {
		out.Daily, err = analytics.DailyResults(r.Context(), snap, ids, data, ec)
		if err != nil {
			respondError(w, err)
			return true
		}
		if out.Daily != nil {
			count := 0
			for _, day := range out.Daily {
				if len(day.Results) > 0 && day.Results[0].Result.Quality == "complete" && day.Results[0].Result.Value != nil {
					count++
				}
			}
			out.CompleteDays = &count
		}
	}
	if parts[3] == "series" {
		writeJSON(w, analytics.Series(snap, channels, data, out, ec))
		return true
	}
	if requested["G01"] && requested["G02"] && containsDefinition(snap, "E03") && containsDefinition(snap, "E04") {
		out.Money, err = analytics.MoneyBreakdown(r.Context(), snap, data, ec)
		if err != nil {
			respondError(w, err)
			return true
		}
	}
	writeJSON(w, out)
	return true
}
func containsDefinition(snap analytics.Snapshot, id string) bool {
	for _, d := range snap.Definitions {
		if d.ID == id {
			return true
		}
	}
	return false
}
func seriesDefinition(snap analytics.Snapshot, ch string) (string, bool) {
	for _, info := range snap.Definitions {
		key := kpi.Key(info.ID, info.Version)
		role := snap.Catalog.Role(key)
		if info.Status == "disabled" || (role != "energy_total" && role != "level_range") {
			continue
		}
		inputs := snap.Catalog.Inputs(key)
		if len(inputs) == 1 {
			if _, ok := inputs[ch]; ok {
				return info.ID, true
			}
		}
	}
	return "", false
}
func respondDataError(w http.ResponseWriter, err error) {
	var access *live.AccessError
	if !errors.As(err, &access) {
		respondError(w, err)
		return
	}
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
}
