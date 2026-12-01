package auth

import (
	"archive/zip"
	"bytes"
	"context"
	"database/sql"
	"encoding/csv"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	authsql "github.com/LeonNonnast/ekd_board/internal/auth/gen"
	"github.com/LeonNonnast/ekd_board/internal/kpi"
	"github.com/LeonNonnast/ekd_board/internal/syncer"
	"github.com/google/uuid"
)

const exportLimit = 32 << 20
const exportTTL = 5 * time.Minute

type accountExport struct {
	account uuid.UUID
	expires time.Time
	archive []byte
}

// accountRights handles only finite, account-wide operations. The full stored
// installation set must be covered; a reduced key cannot export or erase it.
func (s *Service) accountRights(w http.ResponseWriter, r *http.Request) {
	access, _ := FromContext(r.Context())
	s.mu.Lock()
	defer s.mu.Unlock()
	if !access.Authorized || !access.AccountID.Valid {
		fail(w, 403, "continuity_required")
		return
	}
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
	tx, err := s.db.BeginTx(r.Context(), &sql.TxOptions{Isolation: sql.LevelRepeatableRead})
	if err != nil {
		respondError(w, err)
		return
	}
	defer func() { _ = tx.Rollback() }()
	if err = lockSettingSession(r, authsql.New(tx), access, current); err != nil {
		respondError(w, err)
		return
	}
	var locked uuid.UUID
	if err = tx.QueryRowContext(r.Context(), `SELECT id FROM account WHERE id=$1 FOR UPDATE`, access.AccountID.UUID).Scan(&locked); err != nil {
		respondError(w, err)
		return
	}
	rows, err := tx.QueryContext(r.Context(), `SELECT id,external_uuid FROM installation WHERE account_id=$1 ORDER BY id`, locked)
	if err != nil {
		respondError(w, err)
		return
	}
	scope, err := parseScope(current.ScopeInstallations)
	allowed := err == nil
	count := 0
	for rows.Next() {
		var id, external uuid.UUID
		if err = rows.Scan(&id, &external); err != nil {
			break
		}
		count++
		found := false
		for _, v := range scope {
			if v == external {
				found = true
			}
		}
		if !found {
			allowed = false
		}
	}
	scanErr := rows.Err()
	_ = rows.Close()
	if err != nil || scanErr != nil {
		fail(w, 503, "provider_unavailable")
		return
	}
	if !allowed || count == 0 {
		fail(w, 403, "scope_revoked")
		return
	}
	now := time.Now().UTC()
	for id, item := range s.exports {
		if !now.Before(item.expires) {
			clear(item.archive)
			delete(s.exports, id)
		}
	}
	if r.Method == "DELETE" {
		// Match import/dispatcher order: consent before queue/state locks.
		if _, err = tx.ExecContext(r.Context(), `SELECT generation FROM sync_consent WHERE account_id=$1 FOR UPDATE`, locked); err != nil {
			respondError(w, err)
			return
		}
		hashes, err := accountSessionHashes(r.Context(), tx, locked)
		if err == nil {
			err = syncer.DeleteAccountJobs(r.Context(), tx, locked)
		}
		// Workers fence their commit on this same consent row. Removing it also
		// invalidates detached/retried workers in other processes.
		if err == nil {
			_, err = tx.ExecContext(r.Context(), `DELETE FROM sync_consent WHERE account_id=$1`, locked)
		}
		if err == nil {
			_, err = tx.ExecContext(r.Context(), `DELETE FROM account WHERE id=$1`, locked)
		}
		if err == nil {
			err = tx.Commit()
		}
		if err != nil {
			respondError(w, err)
			return
		}
		for _, h := range hashes {
			s.revoke(h, access.AccountID)
		}
		for id, item := range s.exports {
			if item.account == locked {
				clear(item.archive)
				delete(s.exports, id)
			}
		}
		cookie(w, "", time.Unix(1, 0))
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if r.Method == "GET" {
		id, e := uuid.Parse(strings.TrimPrefix(r.URL.Path, "/v1/export/"))
		item, ok := s.exports[id]
		if e != nil || !ok || item.account != locked {
			fail(w, 404, "not_found")
			return
		}
		if err = tx.Commit(); err != nil {
			respondError(w, err)
			return
		}
		w.Header().Set("Content-Type", "application/zip")
		w.Header().Set("Content-Disposition", `attachment; filename="energy-data.zip"`)
		_, _ = w.Write(item.archive)
		return
	}
	// One archive/account; four archives/process. Synchronous creation is bounded
	// by the request deadline and the total uncompressed CSV size.
	for id, item := range s.exports {
		if item.account == locked {
			clear(item.archive)
			delete(s.exports, id)
		}
	}
	if len(s.exports) >= 4 {
		fail(w, 503, "provider_unavailable")
		return
	}
	language := "de"
	if strings.HasPrefix(r.Header.Get("Accept-Language"), "en") {
		language = "en"
	}
	archive, err := buildAccountArchive(r.Context(), tx, locked, language, now, s.kpis)
	if err == nil {
		err = tx.Commit()
	}
	if err != nil {
		clear(archive)
		respondError(w, err)
		return
	}
	id := uuid.New()
	expires := now.Add(exportTTL)
	s.exports[id] = accountExport{account: locked, expires: expires, archive: archive}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	writeJSON(w, map[string]any{"id": id, "state": "ready", "expiresAt": expires})
}

func accountSessionHashes(ctx context.Context, tx *sql.Tx, id uuid.UUID) ([][]byte, error) {
	rows, err := tx.QueryContext(ctx, `SELECT id_hash FROM session WHERE account_id=$1`, id)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out [][]byte
	for rows.Next() {
		var hash []byte
		if err = rows.Scan(&hash); err != nil {
			return nil, err
		}
		out = append(out, hash)
	}
	return out, rows.Err()
}

// Explicit projections are the export allowlist. No credentials, verifiers,
// sessions, job payloads or internal audit identifiers enter this archive.
var exportTables = []struct{ name, query string }{
	{"account", `SELECT id,created_at FROM account WHERE id=$1`},
	{"installations", `SELECT id,provider,external_uuid,timezone,display_name FROM installation WHERE account_id=$1 ORDER BY id`},
	{"preferences", `SELECT value->>'language' AS language,value->>'theme' AS theme,value->>'displayMode' AS display_mode,value->'homeLayout' AS home_layout,value->'dismissedHints' AS dismissed_hints,value->>'offerDeclinedUntil' AS offer_declined_until FROM preferences WHERE account_id=$1`},
	{"settings", `SELECT installation_id,value->>'name' AS name,value->'thresholds' AS thresholds FROM installation_settings WHERE account_id=$1 ORDER BY installation_id`},
	{"tariffs", `SELECT installation_id,valid_from,valid_until,import_ct_per_kwh,export_ct_per_kwh FROM tariff WHERE account_id=$1 ORDER BY installation_id,valid_from`},
	{"consent", `SELECT generation,version,text_hash,terms,granted_at,revoked_at FROM sync_consent_event WHERE account_id=$1 ORDER BY generation`},
	{"energy_intervals", `SELECT installation_id,channel,start_utc,end_utc,energy_wh,quality,consent_generation,source_ref,fetched_at FROM energy_interval WHERE account_id=$1 ORDER BY installation_id,start_utc,channel`},
	{"measurements", `SELECT installation_id,channel,timestamp_utc,interval_end_utc,value,unit,quality,consent_generation,source_ref,fetched_at FROM measurement WHERE account_id=$1 ORDER BY installation_id,timestamp_utc,channel`},
	{"active_definitions", `SELECT d.id,d.version,d.hash,d.yaml FROM kpi_definition d JOIN kpi_manifest m USING(id,version,hash) JOIN kpi_registry r USING(generation) WHERE r.singleton AND $1::uuid IS NOT NULL ORDER BY d.id`},
	{"registry", `SELECT generation FROM kpi_registry WHERE singleton AND $1::uuid IS NOT NULL`},
}

var germanColumns = map[string]string{
	"yaml": "Berechnungsdefinition (YAML)", "hash": "Definitionshash", "id": "Kennung", "created_at": "Angelegt am (UTC)", "provider": "Anbieter", "external_uuid": "Anlagenkennung beim Anbieter", "timezone": "Zeitzone", "display_name": "Anlagenname", "installation_id": "Anlagenkennung", "language": "Sprache", "theme": "Farbdarstellung", "display_mode": "Ansicht", "home_layout": "Startseitenkarten", "dismissed_hints": "Ausgeblendete Hinweise", "offer_declined_until": "Angebot abgelehnt bis (UTC)", "name": "Name", "thresholds": "Schwellenwerte", "valid_from": "Gültig ab (UTC)", "valid_until": "Gültig bis (UTC)", "import_ct_per_kwh": "Bezugspreis (0,01 ct/kWh)", "export_ct_per_kwh": "Einspeisepreis (0,01 ct/kWh)", "generation": "Einwilligungsstand", "version": "Version", "text_hash": "Texthash", "terms": "Einwilligungstext", "granted_at": "Zugestimmt am (UTC)", "revoked_at": "Widerrufen am (UTC)", "channel": "Messkanal", "start_utc": "Beginn (UTC)", "end_utc": "Ende (UTC)", "energy_wh": "Energie (Wh)", "quality": "Datenqualität", "consent_generation": "Einwilligungsstand", "source_ref": "Datenquelle", "fetched_at": "Datenstand (UTC)", "timestamp_utc": "Zeitpunkt (UTC)", "interval_end_utc": "Intervallende (UTC)", "value": "Messwert", "unit": "Einheit",
}

type exportWriter struct {
	w         io.Writer
	remaining *int
}

func (w exportWriter) Write(p []byte) (int, error) {
	if len(p) > *w.remaining {
		return 0, fmt.Errorf("export exceeds size limit")
	}
	*w.remaining -= len(p)
	return w.w.Write(p)
}
func csvValue(value any) string {
	var out string
	switch v := value.(type) {
	case nil:
		return ""
	case time.Time:
		out = v.UTC().Format(time.RFC3339Nano)
	case []byte:
		out = string(v)
	default:
		out = fmt.Sprint(v)
	}
	// Neutralize spreadsheet formula injection, including names with leading
	// whitespace/control characters. The README documents this reversible escape.
	trimmed := strings.TrimLeft(out, " \t\r\n")
	if len(trimmed) > 0 && strings.ContainsRune("=+-@", rune(trimmed[0])) {
		return "'" + out
	}
	return out
}
func buildAccountArchive(ctx context.Context, tx *sql.Tx, id uuid.UUID, language string, now time.Time, baseline *kpi.Catalog) ([]byte, error) {
	var buffer bytes.Buffer
	archive := zip.NewWriter(&buffer)
	remaining := exportLimit
	add := func(name string) (io.Writer, error) {
		w, e := archive.Create(name)
		return exportWriter{w, &remaining}, e
	}
	for _, table := range exportTables {
		rows, err := tx.QueryContext(ctx, table.query, id)
		if err != nil {
			return nil, err
		}
		err = func() error {
			defer func() { _ = rows.Close() }()
			columns, e := rows.Columns()
			if e != nil {
				return e
			}
			var raw bytes.Buffer
			scratchLimit := remaining / 2
			writer := csv.NewWriter(exportWriter{&raw, &scratchLimit})
			if e = writer.Write(columns); e != nil {
				return e
			}
			values := make([]any, len(columns))
			dest := make([]any, len(columns))
			for i := range values {
				dest[i] = &values[i]
			}
			for rows.Next() {
				if e = rows.Scan(dest...); e != nil {
					return e
				}
				record := make([]string, len(columns))
				for i, v := range values {
					record[i] = csvValue(v)
				}
				if e = writer.Write(record); e != nil {
					return e
				}
			}
			if e = rows.Err(); e != nil {
				return e
			}
			writer.Flush()
			if e = writer.Error(); e != nil {
				return e
			}
			machine, e := add("machine/" + table.name + ".csv")
			if e != nil {
				return e
			}
			if _, e = machine.Write(raw.Bytes()); e != nil {
				return e
			}
			localized, e := add(language + "/" + table.name + ".csv")
			if e != nil {
				return e
			}
			labels := append([]string(nil), columns...)
			for i, c := range columns {
				if language == "de" {
					labels[i] = germanColumns[c]
				} else {
					labels[i] = strings.ReplaceAll(c, "_", " ")
					if c == "import_ct_per_kwh" {
						labels[i] = "Import price (0.01 ct/kWh)"
					}
					if c == "export_ct_per_kwh" {
						labels[i] = "Export price (0.01 ct/kWh)"
					}
				}
			}
			header := csv.NewWriter(localized)
			if e = header.Write(labels); e != nil {
				return e
			}
			header.Flush()
			if e = header.Error(); e != nil {
				return e
			}
			if _, e = localized.Write(raw.Bytes()[bytes.IndexByte(raw.Bytes(), '\n')+1:]); e != nil {
				return e
			}
			return nil
		}()
		if err != nil {
			return nil, err
		}
	}
	for _, info := range baseline.Definitions() {
		source := baseline.Source(fmt.Sprintf("%s@%d", info.ID, info.Version))
		w, e := add(fmt.Sprintf("baseline/%s-%d.yaml", info.ID, info.Version))
		if e != nil {
			return nil, e
		}
		if _, e = w.Write(source); e != nil {
			return nil, e
		}
	}
	manifest, err := add("baseline/manifest.csv")
	if err != nil {
		return nil, err
	}
	csvManifest := csv.NewWriter(manifest)
	if err = csvManifest.Write([]string{"id", "version", "hash", "status"}); err != nil {
		return nil, err
	}
	for _, info := range baseline.Definitions() {
		if err = csvManifest.Write([]string{info.ID, fmt.Sprint(info.Version), info.Hash, info.Status}); err != nil {
			return nil, err
		}
	}
	csvManifest.Flush()
	if err = csvManifest.Error(); err != nil {
		return nil, err
	}
	readmeText := `Energy Analytics — data export
Format version: 1
Snapshot: %s
Timezone: Europe/Berlin; CSV timestamps are UTC.
Intervals: [start,end). Blank values are unknown, never zero.
Native energy: energy_wh / 1000 = kWh; no interpolation or estimated gaps.
Prices: integer hundredths of ct/kWh; cost in EUR = energy_wh * price / 10000000.
Ratios: aggregate numerator / aggregate denominator * 100; no daily-ratio averages.
No calculated KPI results are stored or exported. This is the retained source data, settings, tariffs and consent history, not a reconstruction of past dashboard calculations.
active_definitions.csv contains active versions/hashes/YAML. Registry generation 1 with an empty manifest uses baseline/*.yaml.
Sources and individual fetch times: source_ref, fetched_at. Energy in Wh; state of charge in percent.
machine/: stable field names; en/: localized column names. CSV is UTF-8, comma separated, decimal point. JSON values remain JSON.
Spreadsheet safety: strings beginning with = + - @ after whitespace are prefixed with an apostrophe in both variants; remove that one prefix to recover the original.
Keys, encrypted credentials, session IDs and verifiers are excluded.
`
	if language == "de" {
		readmeText = `Energy Analytics — Datenexport
Formatversion: 1
Datenstand des Exports: %s
Zeitzone: Europe/Berlin; Zeitangaben in CSV-Dateien sind UTC.
Intervalle: [Beginn,Ende). Leere Werte sind unbekannt, niemals null Watt.
Native Energie: energy_wh / 1000 = kWh; keine Interpolation oder Hochrechnung von Datenlücken.
Preise: ganze Hundertstel ct/kWh; Betrag in EUR = energy_wh * Preis / 10000000.
Quoten: aggregierter Zähler / aggregierter Nenner * 100; kein Mittelwert von Tagesquoten.
Keine gespeicherten oder exportierten KPI-Ergebnisse; enthalten sind aufbewahrte Quelldaten, Einstellungen, Tarife und Einwilligungen. Keine Rekonstruktion früherer Anzeigen.
active_definitions.csv enthält aktive Versionen, Hashes und YAML-Definitionen. Bei Registry-Generation 1 mit leerem Manifest gelten baseline/*.yaml.
Datenquellen und einzelne Abrufzeitpunkte: source_ref, fetched_at. Energie in Wh; Ladestand in Prozent.
machine/: stabile Feldnamen; de/: deutsche Spaltennamen. CSV in UTF-8, kommagetrennt, Dezimalpunkt. JSON-Werte bleiben JSON.
Tabellensicherheit: Zeichenfolgen mit = + - @ nach führenden Leerzeichen erhalten in beiden Varianten ein Apostroph als Präfix; dieses eine Präfix zum Wiederherstellen entfernen.
Schlüssel, verschlüsselte Zugangsdaten, Sitzungskennungen und Verifier sind ausgeschlossen.
`
	}
	readme := fmt.Sprintf(readmeText, now.Format(time.RFC3339Nano))
	w, err := add("LIESMICH-README.txt")
	if err != nil {
		return nil, err
	}
	if _, err = io.WriteString(w, readme); err != nil {
		return nil, err
	}
	if err = archive.Close(); err != nil {
		return nil, err
	}
	return buffer.Bytes(), nil
}
