# TASK-022: P7-T2 Historienimport und Datenquelle

Status: implementiert, lokale Pflichtprüfungen ausgeführt; Orchestrator-/SQL-/Security-/KPI-Review ausstehend. Keine Commits, Pushes, Railway-Variablenänderungen oder Deployments durch diesen Lauf.

## Umfang

Übernommene Teilergebnisse geprüft und vervollständigt: River 0.51.2 im Server/worker-only, Migration 7 und River-Migrationen, DB-Leases, Monatsbackfill und überlappende Inkremente, Scope-/Geräteprüfung, gemeinsames niedrig priorisiertes Budget, Fehlerpausen/Backoff, Keywechsel mit Generation-Fencing, DB-/Live-KPI-/Series-Datenquelle und autorisierter Monatsstatus. [ADR-028](../adr/028-sync-importworker.md) begründet die Implementierungsentscheidungen und den zusätzlichen Scope-/NOW-Budgetbedarf.

Keine neue Oberfläche oder Pflichtvariable. UI/S11 folgt P7-T3. Keine EKD-Live-Aufrufe, keine Übergabe-Rohdaten, ausschließlich Simulator und disposable PostgreSQL.

## Akzeptanznachweise

`internal/syncer/syncer_test.go`: doppelte Imports und geänderte Tagesantworten ohne Doppelzählung, 23-/25-h-Tage und vollständige März-/Oktobermonate, konkurrierende Worker/Lease-Ablauf, Rollback nach Fehler vor Watermark, Widerruf während Provider-I/O, 401/403/404/429-Pausen ohne Retry-Sturm, gemeinsames 50er-Budget mit Live-Reserve, neuester bereiter Monat (auch Monatserster), idempotentes Enqueue und erneutes Inkrement, Shutdown mit laufendem I/O unter zehn Sekunden, DB-/heute-Live-Trennung, Konto-/Scope-Isolation, Monatsfortschritt und durchsatzabhängige Restzeit. `internal/auth/consent_test.go` prüft bestätigten Credential-Wechsel und Kontinuitäts-/Cross-Tenant-Schutz; bestehende reduzierte/fremde Scope-Tests bleiben aktiv. Migrations-Roundtrip prüft Migration 7 zurück/vorwärts.

## Gate-Ergebnisse

Alle Befehle mit dem vorgegebenen Node-PATH (v24.22.1), Go 1.27.4. Tatsächliche lokale Ergebnisse am 01.12.2026:

| Befehl | Ergebnis |
|---|---|
| `make generate-check` | Exit 2 ausschließlich im abschließenden Git-Vergleich: generierte Go-/TS-Contract-Dateien gegenüber HEAD uncommittet. Das vorgeschaltete Skript meldet „Generated files reproduce byte-for-byte.“ Keine Generatorabweichungen. |
| `make openapi-lint` | Exit 0; eigene OpenAPI und Invarianten für 21 Operationen grün. |
| `make format-check vet lint test` | Exit 0; einschließlich `go test -race ./...`. Web-Lint meldet bestehende 298 Warnungen, keine Fehler. |
| `make postgres-test` | Exit 0; disposable PostgreSQL 18.3, Race-Tests einschließlich Auth, Migrationen, Budget, Registry und Sync. Sync-Paket 25,493 s, vollständige DST-Monate eingeschlossen. |
| `make vuln` | Exit 0; keine bekannten Schwachstellen gemeldet. |
| `make web-check` | Exit 0; npm ci, QR, Typen, Lint, DE/EN, Kontraste, 74 Unit-Tests, Build und Bundle-Grenzen. |
| `python3 scripts/licenses.py` | Exit 0; 412 Lizenzdatensätze einschließlich River-MPL und zugänglicher Originalquellen. |
| `make build` | Exit 0; Web-Build und eingebettetes Go-Binary. |
| `cd web && npm run test:e2e` | Exit 0; 82 Tests in 3,8 min, echte Auth/PostgreSQL mit Simulator, bestehende Ansichten einschließlich 360/768/1280 px, iPhone und Pixel. |
| `cd web && npm audit --audit-level=high` | Exit 0; zwei bestehende moderate Entwicklungsabhängigkeitsbefunde (glob/js-beautify), kein hoher/kritischer Befund. Keine ungeplante Versionsänderung. |
| `git diff --check` | Exit 0. |

Zusätzlicher Smoke des gebauten `bin/server --worker-only` gegen disposable PostgreSQL mit ausschließlich synthetischer Testkonfiguration: Prozess startet, SIGTERM endet mit Exit 0 nach 0,004 s. Integrationstest bricht auch laufendes Provider-I/O ab, ohne Daten oder Wasserzeichen zu committen.

Der erste übernommene Stand scheiterte an UUID-/Text-Typisierung in der Worker-Autorisierung und einer falschen Monatserster-Erwartung. Beides korrigiert, anschließend alle betroffenen Prüfungen erneut ausgeführt. Eine vom Linter beanstandete veraltete River-Migrationsmethode wurde durch Rivers aktuelle Einzeltransaktions-Migration unter separatem Startup-Lock ersetzt; konkurrierender Startup und Roundtrip sind grün. Kein Gate verändert, keine Tests deaktiviert. Kein GitHub-CI-/Deployment-Nachweis behauptet.

## Offen

Review und G07-Betriebsnachweise (Restore-/Widerrufsabgleich, Alarmierung, Staging, Freigabe/Rollback), S11/Fortschrittsoberfläche separat. EKD-Nutzungsrechte und UUID-Verhalten beim Eigentümerwechsel bleiben vor öffentlichem 1.0.0 blockierend.
