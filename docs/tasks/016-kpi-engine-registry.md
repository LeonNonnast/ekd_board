# TASK-016: P5-T2 KPI-Engine und Registry

Status: implementiert, lokale Gates bestanden; Orchestrator-/KPI-/SQL-Review ausstehend. Stand 30.11.2026. Grundlage: [ADR-012](../adr/012-kpi-dsl.md), [ADR-023](../adr/023-kpi-engine-registry.md), [TRD-001 R02/R03](../trd/001-v1.md), [Definitionsschema](../../contracts/kpi/definition.schema.json).

## Umsetzung

- `internal/kpi`: strikte einzelne UTF-8-YAML-Dokumente, Schema-/Semantikprüfung, exakter SHA-256 der gespeicherten Bytes, DE/EN-/Textprüfung, CEL-Compile und separater Dimensions-/AST-Pass. Aliase, Anker, Tags, Merge-/Duplicate Keys, fremde Felder und nichtendliche YAML-Werte werden abgewiesen. Unbekannte Referenzen/Hashes, Zyklen und Ressourcenüberschreitungen erreichen keinen aktiven Katalog.
- Native Summen, explizite Wh/kWh-/W/kW-Konvertierung, Quotienten aggregierter gemeinsamer Summen, beobachtete Prozentextrema, explizite step_left-/trapezoid-Integration, Zeitmittel und Spitzen. Nichtfinite Zwischen-/Endergebnisse sind invalid; Nullnenner unavailable; keine Hochrechnung, kein Aufteilen nativer Energie-Buckets. Fehlender Evidenzkontext bleibt unavailable.
- Ein Bundle über den vollständigen DAG teilt gemeinsame gültige Intervallgrenzen und Ressourcenbudget. Feinere native Intervalle dürfen einen gröberen gemeinsamen Bucket vollständig füllen. Eingänge werden nicht verändert. Das Ergebnis enthält Zeitraum, Zeitzone, tatsächlichen Datenstand, Einheit, Qualität/Coverage, Annahmen, Definition/Hash, DSL-/Kernversion, Dependency-Hashes und wirksame Schwellen/Konfigurationsversion.
- Lokale Kalendergrenzen für Stunde, Tag, Woche ab Montag, Monat und Jahr; wiederholte Stunden separat, 23-/25-h-Tage und halbstündige Umstellungen.
- `internal/kpiregistry`, Migration 4: unveränderliche Bytes/Hashes je ID/Version und unveränderliche Generationshistorie. Vorbereitete vollständige Manifeste werden unter einer DB-Zeilensperre mit Generationsvergleich atomar veröffentlicht. Rollback stellt das ganze vorherige Manifest wieder her. Snapshot-Lesen unter Repeatable Read hält laufende Auswertungen auf ihrer Generation.
- Shell-CLI im Server-Binary: import mit optionalem dry-run, activate, rollback, list. Ausschließlich vorhandenes DATABASE_URL; kein HTTP-Zugang und kein Webserverstart bei CLI-Kommandos. Import ist idempotent bei identischen Bytes, verlangt steigende neue Versionen und führt alle Vektoren aus. Disabled und nicht fachlich freigegebene evidenzpflichtige Kandidaten bleiben blockiert.
- Auth-sqlc begrenzt seine Eingabeschemas auf Migrationen 1–3; der neue Registry-Speicher wird separat durch Migration/Integration geprüft. Damit entstehen keine ungenutzten KPI-Modelle im Auth-Modul. Keine Generatdrift oder veränderte API.

## Fachliche und technische Nachweise

`internal/kpi/engine_test.go` prüft die drei bestehenden YAML-Beispiele und insbesondere:

| Fall | Nachweis |
|---|---|
| 1000 W über 30 min | explizite step_left-Integration: 0,5 kWh, als integrierte Teilbeobachtung gekennzeichnet |
| 2/10 | 20 %, keine Mittelung der Tages-/Intervallquoten |
| Energieausfall eines Inputs | Zähler/Nenner verwenden nur gemeinsame vollständige Intervalle |
| Feine/grobe native Buckets | vollständige Aggregation erlaubt, nicht auflösbare Schnitte ohne anteilige Schätzung |
| Kleine Datenlücke | beobachtete Summe unverändert, partial und 59/60 Coverage |
| Zu geringe Coverage | unavailable mit null und weiterhin sichtbarer Coverage |
| Nullnenner | unavailable/null, Coverage bleibt erhalten; auch skalare Ganzzahl-/Double-Division |
| Nichtendliche Zahlen | invalid/null, einschließlich verborgenem nichtendlichem Zwischenergebnis |
| Überlappungen/unmögliche Werte | invalid/null |
| Fehlende Messgrenzen-Evidenz | unavailable, synthetische Vektorbestätigung beeinflusst Produktionskontext nicht |
| DST | 23-/25-h-Tag, 167-h-Woche, wiederholte Stunden und 30-min-Umstellung |
| Definitionsfehler | Syntax, Einheiten, unbekannte Referenz/Version/Hash, Zyklus, AST-/DAG-Limits |
| Teurer Ausdruck | 60 gemeinsame Summen über 100.000 Punkte brechen am gemeinsamen Arbeitsbudget ab |
| Cancellation/Parallelität | abgebrochener context und parallele Auswertungen eines unveränderlichen Katalogs |

`internal/kpiregistry/registry_test.go` verwendet echte disposable PostgreSQL-Datenbanken mit eigenen Schemas. Nachgewiesen: dry-run ohne bleibende Daten, idempotenter Import, Versionskonflikt, Ablehnung falscher Vektoren bei Import **und** Aktivierung, disabled/Evidenzsperre, DB-seitig unveränderliche Historie einschließlich nachträglicher Manifest-Erweiterung, atomarer Dependency-Wechsel/Rollback, explizit ausgewiesene entfernte IDs, parallele konsistente Leser und Ablehnung veralteter vorbereiteter Generationen.

Eine zweite importierte E01-Formel verdoppelt dasselbe synthetische Bundle von 0,5 auf 1,0 kWh ohne Neubau; ein alter Snapshot bleibt bei 0,5 und Rollback liefert wieder 0,5. Der Migrationstest fährt KPI, Auth und Budget separat zurück und wieder vorwärts. CLI-Tests prüfen Argumente, Verzeichnisgrenzen und Symlink-Ablehnung.

## Lokale Gates

Mit vorgegebenem Node-PATH (v24.22.1), jeweils Exit 0:

```sh
make openapi-lint generate-check format-check vet lint test postgres-test vuln web-check build
GOMAXPROCS=2 go test -run XXX -fuzz FuzzCompile -fuzztime 30s ./internal/kpi
GOMAXPROCS=2 go test -run XXX -fuzz FuzzEvaluate -fuzztime 30s ./internal/kpi
go mod verify
python3 scripts/licenses.py
git diff --check
```

- Änderungsbezogene PEM-/EKD-Secret-Musterprüfung ohne Treffer; `go mod verify` bestanden.
- Codegenerierung reproduziert bytegleich und erzeugt keinen Git-Diff; eigenes OpenAPI-Lint bestanden.
- Go-Lint: 0 issues; Go-/PostgreSQL-Race-Tests bestanden. govulncheck: keine gefundenen Schwachstellen. Geprüfte Parser-/Schema-Abhängigkeiten und alle tatsächlich verwendeten Modulversionen in der Lizenzinventur/Notices.
- Web: QR, npm ci, Vue-/TypeScript-Prüfung, ESLint, i18n-/Kontrast-Lint, 53 Vitest-Tests in 6 Dateien und Build bestanden. Vorhandene 86 Vue-ESLint-Warnungen und DEP0169-Warnung zu url.parse bleiben unverändert; keine Regel abgeschwächt.
- Beide Fuzz-Läufe je 30 s bestanden; Workerzahl über GOMAXPROCS=2 auf diese Maschine begrenzt. Keine produktiven Provider-Aufrufe oder Schlüssel benutzt.

## Grenzen und Folgearbeit

Dies ist der begrenzte ausführbare Kern aus ADR-012/023. Die dort als Ausbauvertrag bezeichneten Masken-/Fenster-/Hysterese-/Tariffunktionen bleiben ausdrücklich beim Import abgelehnt. Exaktes Geld braucht zunächst Tarif-Inputs im Schema; es wird nicht über CEL-double gerechnet. Kein Katalog/API-/Dashboard-Anschluss, keine Ablösung der vorläufigen P4-Tagesrechnung durch diesen Task. Kein privater Ergebnis-Cache, keine LIVE-Messwertpersistenz, keine neue Pflichtvariable und keine Railway-Änderung. UI unverändert, daher kein zusätzlicher Browser-/Screenshotlauf.

Evidenzpflichtige Kandidaten wie E09 sind importier- und isoliert testbar, aber durch diesen Task nicht global fachlich freigegeben. Eine spätere Evidenz-Freigabe benötigt einen überprüften versionierten Prozess und weiterhin passende Laufzeitnachweise. E10/Ersparnis bleiben gesperrt. Orchestrator-/KPI-/SQL-Review und G07 bleiben offen. Externe 1.0.0-Blocker unverändert: EKD-Nutzungsbedingungen/Drittanbieter-Erlaubnis und UUID bei Eigentümerwechsel. Kein Commit/Push/Deployment und kein GitHub-CI-Erfolg behauptet.
