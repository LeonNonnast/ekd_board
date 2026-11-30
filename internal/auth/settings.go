package auth

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/LeonNonnast/ekd_board/internal/api/gen"
	authsql "github.com/LeonNonnast/ekd_board/internal/auth/gen"
	"github.com/LeonNonnast/ekd_board/internal/kpi"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
)

var ratePattern = regexp.MustCompile(`^[0-9]{1,7}(\.[0-9]{1,2})?$`)

func scaledRate(rate *gen.TariffRate) (sql.NullInt64, bool) {
	if rate == nil {
		return sql.NullInt64{}, true
	}
	if rate.Unit != "ct/kWh" || !ratePattern.MatchString(rate.Value) {
		return sql.NullInt64{}, false
	}
	parts := strings.Split(rate.Value, ".")
	fraction := "00"
	if len(parts) == 2 {
		fraction = (parts[1] + "00")[:2]
	}
	n, err := strconv.ParseInt(parts[0]+fraction, 10, 64)
	return sql.NullInt64{Int64: n, Valid: true}, err == nil && n <= 100000000
}
func wireRate(n sql.NullInt64) *gen.TariffRate {
	if !n.Valid {
		return nil
	}
	return &gen.TariffRate{Value: strconv.FormatInt(n.Int64/100, 10) + "." + strconv.FormatInt(100+n.Int64%100, 10)[1:], Unit: "ct/kWh"}
}
func decodeSetting(w http.ResponseWriter, r *http.Request, v any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 256*1024)
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	return d.Decode(v) == nil && d.Decode(new(any)) == io.EOF
}
func (s *Service) settingRoutes(w http.ResponseWriter, r *http.Request) bool {
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) != 4 || parts[0] != "v1" || parts[1] != "installations" || (parts[3] != "settings" && parts[3] != "tariffs") || (r.Method != "GET" && r.Method != "PUT") {
		return false
	}
	access, _ := FromContext(r.Context())
	id, err := uuid.Parse(parts[2])
	if err != nil {
		fail(w, 404, "not_found")
		return true
	}
	if !access.Authorized || !access.AccountID.Valid {
		fail(w, 403, "continuity_required")
		return true
	}
	// Short DB operations only; serializes mutations with local logout/key rotation.
	s.mu.Lock()
	defer s.mu.Unlock()
	hash, err := hex.DecodeString(access.SessionHash)
	if err != nil {
		fail(w, 401, "session_expired")
		return true
	}
	current, key, err := s.loadHash(r.Context(), hash)
	clear(key)
	if err != nil {
		respondError(w, err)
		return true
	}
	if !current.Authorized || current.AccountID != access.AccountID {
		fail(w, 403, "continuity_required")
		return true
	}
	scoped, err := s.installations(r.Context(), current)
	if err != nil {
		respondError(w, err)
		return true
	}
	if _, ok := scoped[id]; !ok {
		fail(w, 404, "not_found")
		return true
	}
	tx, err := s.db.BeginTx(r.Context(), nil)
	if err != nil {
		respondError(w, err)
		return true
	}
	defer func() { _ = tx.Rollback() }()
	q := authsql.New(tx)
	if err = lockSettingSession(r, q, access, current); err != nil {
		respondError(w, err)
		return true
	}
	if err = q.LockAccountSettings(r.Context(), access.AccountID.UUID); err != nil {
		respondError(w, err)
		return true
	}
	var out any
	if parts[3] == "settings" {
		raw, e := q.GetSettings(r.Context(), authsql.GetSettingsParams{AccountID: access.AccountID.UUID, InstallationID: id})
		if e != nil {
			respondError(w, e)
			return true
		}
		value := gen.Settings{Name: "", Thresholds: gen.Settings{}.Thresholds}
		_ = json.Unmarshal([]byte(`{"name":"","thresholds":[]}`), &value)
		if json.Unmarshal(raw, &value) != nil {
			fail(w, 500, "internal_error")
			return true
		}
		if r.Method == "PUT" {
			value = gen.Settings{}
			if !decodeSetting(w, r, &value) || len(strings.TrimSpace(value.Name)) == 0 || utf8.RuneCountInString(value.Name) > 200 || value.Thresholds == nil || !validSettingThresholds(value) {
				fail(w, 400, "invalid_request")
				return true
			}
			// Supported threshold IDs and ranges are validated by the backend.
			value.Name = strings.TrimSpace(value.Name)
			raw, err = json.Marshal(value)
			if err == nil {
				err = q.SaveSettings(r.Context(), authsql.SaveSettingsParams{AccountID: access.AccountID.UUID, InstallationID: id, Value: raw})
			}
			if err == nil {
				err = q.RenameInstallation(r.Context(), authsql.RenameInstallationParams{AccountID: access.AccountID.UUID, ID: id, DisplayName: sql.NullString{String: value.Name, Valid: true}})
			}
			if err != nil {
				respondError(w, err)
				return true
			}
		}
		out = value
	} else {
		if r.Method == "PUT" {
			var value gen.Tariffs
			if !decodeSetting(w, r, &value) || value.Timezone != "Europe/Berlin" || value.Tariffs == nil || len(value.Tariffs) > 1000 {
				fail(w, 400, "invalid_request")
				return true
			}
			if err = q.DeleteTariffs(r.Context(), authsql.DeleteTariffsParams{AccountID: access.AccountID.UUID, InstallationID: id}); err != nil {
				respondError(w, err)
				return true
			}
			for _, t := range value.Tariffs {
				imp, ok := scaledRate(t.ImportRate)
				exp, ok2 := scaledRate(t.ExportRate)
				if !ok || !ok2 || t.Start.IsZero() || t.Start.Year() < 1 || t.Start.Year() > 9999 || t.Start.Location() != time.UTC || (t.End != nil && (!t.Start.Before(*t.End) || t.End.Year() > 9999 || t.End.Location() != time.UTC)) {
					fail(w, 400, "invalid_request")
					return true
				}
				end := sql.NullTime{}
				if t.End != nil {
					end = sql.NullTime{Time: *t.End, Valid: true}
				}
				err = q.InsertTariff(r.Context(), authsql.InsertTariffParams{AccountID: access.AccountID.UUID, InstallationID: id, ValidFrom: t.Start, ValidUntil: end, ImportCtPerKwh: imp, ExportCtPerKwh: exp})
				if err != nil {
					var pg *pgconn.PgError
					if errors.As(err, &pg) && pg.Code == "23P01" {
						fail(w, 409, "tariff_overlap")
					} else {
						respondError(w, err)
					}
					return true
				}
			}
		}
		rows, e := q.GetTariffs(r.Context(), authsql.GetTariffsParams{AccountID: access.AccountID.UUID, InstallationID: id})
		if e != nil {
			respondError(w, e)
			return true
		}
		value := gen.Tariffs{Timezone: "Europe/Berlin", Tariffs: []gen.Tariff{}}
		for _, row := range rows {
			t := gen.Tariff{Start: row.ValidFrom.UTC(), ImportRate: wireRate(row.ImportCtPerKwh), ExportRate: wireRate(row.ExportCtPerKwh)}
			if row.ValidUntil.Valid {
				v := row.ValidUntil.Time.UTC()
				t.End = &v
			}
			value.Tariffs = append(value.Tariffs, t)
		}
		out = value
	}
	if err = tx.Commit(); err != nil {
		respondError(w, err)
		return true
	}
	writeJSON(w, out)
	return true
}
func (s *Service) tariffContext(r *http.Request, id uuid.UUID) (map[string][]kpi.Tariff, error) {
	access, _ := FromContext(r.Context())
	out := map[string][]kpi.Tariff{}
	if !access.Authorized || !access.AccountID.Valid {
		return out, nil
	}
	rows, err := authsql.New(s.db).GetTariffs(r.Context(), authsql.GetTariffsParams{AccountID: access.AccountID.UUID, InstallationID: id})
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		end := time.Date(9999, 12, 31, 23, 59, 59, 0, time.UTC)
		if row.ValidUntil.Valid {
			end = row.ValidUntil.Time
		}
		for kind, rate := range map[string]sql.NullInt64{"import": row.ImportCtPerKwh, "export": row.ExportCtPerKwh} {
			if rate.Valid {
				out[kind] = append(out[kind], kpi.Tariff{Start: row.ValidFrom, End: end, CentsPerKWh: wireRate(rate).Value})
			}
		}
	}
	return out, nil
}

func settingThresholds(value gen.Settings) (kpi.Thresholds, bool) {
	thresholds := kpi.Thresholds{}
	seen := map[string]bool{}
	for _, item := range value.Thresholds {
		if seen[item.Id] {
			return thresholds, false
		}
		seen[item.Id] = true
		switch item.Id {
		case "batteryEmptyPercent", "batteryFullPercent":
			if item.Unit != "%" || item.Value < 0 || item.Value > 100 {
				return thresholds, false
			}
			if item.Id == "batteryEmptyPercent" {
				thresholds.BatteryEmptyPercent = float64(item.Value)
			} else {
				thresholds.BatteryFullPercent = float64(item.Value)
			}
		case "nightStartMinute", "nightEndMinute":
			if item.Unit != "min" || item.Value < 0 || item.Value >= 1440 || item.Value != float32(int(item.Value)) {
				return thresholds, false
			}
			clock := fmt.Sprintf("%02d:%02d", int(item.Value)/60, int(item.Value)%60)
			if item.Id == "nightStartMinute" {
				thresholds.NightStart = clock
			} else {
				thresholds.NightEnd = clock
			}
		default:
			return thresholds, false
		}
	}
	if seen["batteryEmptyPercent"] != seen["batteryFullPercent"] || seen["nightStartMinute"] != seen["nightEndMinute"] {
		return thresholds, false
	}
	if seen["batteryEmptyPercent"] && thresholds.BatteryEmptyPercent >= thresholds.BatteryFullPercent {
		return thresholds, false
	}
	if seen["nightStartMinute"] && thresholds.NightStart == thresholds.NightEnd {
		return thresholds, false
	}
	return thresholds, true
}
func validSettingThresholds(value gen.Settings) bool { _, ok := settingThresholds(value); return ok }
func (s *Service) applySettingThresholds(r *http.Request, id uuid.UUID, ec *kpi.EvalContext) error {
	access, _ := FromContext(r.Context())
	if !access.Authorized || !access.AccountID.Valid {
		return nil
	}
	raw, err := authsql.New(s.db).GetSettings(r.Context(), authsql.GetSettingsParams{AccountID: access.AccountID.UUID, InstallationID: id})
	if err != nil {
		return err
	}
	var settings gen.Settings
	if json.Unmarshal(raw, &settings) != nil {
		return errors.New("invalid stored settings")
	}
	if len(settings.Thresholds) == 0 {
		return nil
	}
	thresholds, ok := settingThresholds(settings)
	if !ok {
		return errors.New("invalid stored thresholds")
	}
	ec.Thresholds = &thresholds
	ec.ConfigurationVersion = fmt.Sprintf("%x", sha256.Sum256(raw))
	return nil
}

func lockSettingSession(r *http.Request, q *authsql.Queries, access Access, previous authsql.Session) error {
	current, err := q.LoadSession(r.Context(), previous.IDHash)
	if errors.Is(err, sql.ErrNoRows) {
		return &failure{401, "session_expired"}
	}
	if err != nil {
		return err
	}
	if !time.Now().Before(current.ExpiresIdle) || !time.Now().Before(current.ExpiresAbs) {
		return &failure{401, "session_expired"}
	}
	if !current.Authorized || current.AccountID != access.AccountID || string(current.ScopeInstallations) != string(previous.ScopeInstallations) {
		return &failure{403, "continuity_required"}
	}
	return nil
}
