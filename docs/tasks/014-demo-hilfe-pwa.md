# TASK-014: Beispiel-Anlage, öffentliche Hilfe und PWA

Status: implementiert und lokal geprüft; Orchestrator-Review ausstehend. Stand 30.11.2026.

## Umfang und Zuordnung

P4-T4; TRD-001 R06; TRD-004 U48/U58/U59, S13/S14 und F1b. Entscheidung: [ADR-022](../adr/022-oeffentliche-demo-offline.md).

- `/beispiel`: gemeinsame Jetzt-Seitenkomponente, synthetischer JSON-Datensatz aus dem Go-Simulator, fester Nachmittag mit Datenlücke und Nacht, dauerhaftes Beispielband, Verbindungslink im Daumenbereich, flüchtige Darstellungs-Presets. Keine Produkt-API, Cookies oder Browser-Persistenz der Auswahl.
- `/hilfe`: DE/EN, öffentlich, verlinkbare/druckbare Schlüssel-Anleitung, sechs S14-FAQ, Domain-/Phishing-Hinweise, Glossar und Datenschutz in einfachen Worten. Zugriff aus Header/Footer und Anmeldesheet. Kein Entwurfslabel gemäß vorrangiger Nutzerkorrektur.
- Manifest und eigener kleiner Service Worker; vollständige öffentliche Positivliste beim Build, versionierter Cache, Abrufe ohne Credentials. Keine Speicherung/Offline-Fallbacks für API, SSE, private App-Routen, Exporte, Queries oder POST. Keine Migration/neue Abhängigkeit, kein Live-Key und kein EKD-Aufruf.
- Native Tagesabbildung unverändert von Auth nach `internal/live` extrahiert, von Live-Route und Generator gemeinsam genutzt. Keine KPI-Formeln im Browser. `make demo-data` Teil von `make generate`/`generate-check` einschließlich Bytevergleich.

## Lokale Verifikation

Toolchain: Go 1.27.4 und vorhandenes Node 24.22.3 unter `/tmp/node-v24.22.3-linux-x64/bin`. Tatsächlich ausgeführte Abschlussprüfungen (Exit 0):

| Befehl | Ergebnis |
|---|---|
| `make generate-check` | Go/TS/sqlc und Demo-JSON reproduzieren bytegleich; keine generierten Vertragsdifferenzen |
| `make format-check lint vet test` | Go-Format, golangci-lint, ESLint, vet und Race-Tests grün; ESLint meldet Formatwarnungen ohne Fehler |
| `make web-check` | npm ci, QR-/i18n-/Kontrastprüfung, Typecheck, ESLint, 53 Unit-Tests, Build grün |
| `cd web && npm run lint:i18n && npm run test:e2e` | 57/57 Browserprüfungen grün; echte disposable PostgreSQL, HTTPS und Simulator |
| `cd web && npm run test:e2e -- e2e/demo-help.spec.ts` | nach letzter Änderung am Cache-Build erneut 7/7 grün |
| `make openapi-lint` | Spec und Vertragsinvarianten grün |
| `make vuln` | govulncheck ohne Befunde |
| `make build` | Vue in Go-Binary eingebettet |
| `DOCKER_CONFIG=/tmp/energy-docker-config docker build -t energy-dashboard:p1 .` und `bash scripts/container-smoke.sh` | frisch gebautes Image; öffentliche neue Seiten, Manifest/SW und bisherige Routen geprüft; DB-Bereitschaft, Nicht-root, kein Node, SIGTERM Exit 0 |

Keine DB-/Migrationsänderung; `make postgres-test` nicht erforderlich. E2E verwendet unabhängig davon echte PostgreSQL-18-Container. Keine neuen Abhängigkeiten oder Lizenzänderungen.

Die sieben neuen Browserprüfungen belegen Offline-Neuladen, Tag mit markierter Lücke, Nacht, ausbleibende Produkt-API-Aufrufe und Cookies; Anfrage-Interception beweist die SW-Umgehung von `/v1/*`, Cache-Storage-Inspektion die exakte öffentliche Positivliste. Absichtlich cachebare synthetische API-Antworten werden nicht gespeichert; offline scheitert eine private Anfrage. Axe ohne Befunde auf beiden neuen Seiten DE/EN. Screenshots für 360/768/1280 px sowie iPhone 13 und Pixel 7; Printansicht und erreichbare Tablet-Navigation eingeschlossen. Ausgabe unter `web/test-results/demo-help-*` (von Playwright generiert, nicht versioniert), visuell geprüft.

[Lighthouse-Nachweis](../verification/p4-demo-hilfe-lighthouse-mobile.json): Lighthouse 13.6.0, Chromium 159, Standard-Mobile-Simulation gegen das lokale eingebettete Produktionsbinary. `/beispiel` und `/hilfe` jeweils **Performance 100 / Accessibility 100 / Best Practices 100**. Ausführung mit bereits gestartetem Headless-Chromium auf Port 19225: `lighthouse http://127.0.0.1:18086/beispiel --port=19225 --only-categories=performance,accessibility,best-practices --output=json --output-path=/tmp/ekd-demo-lighthouse-final.json --quiet`, für `/hilfe` entsprechend. Lokale Labormessung, kein Produktionsnachweis.

Zwischenläufe: ungeeignetes System-Node ohne TypeScript-Unterstützung durch die vorhandene freigegebene Node-Version ersetzt. Neuer kurzer Hilfe-Link erhielt mindestens 48 px Breite; Screenreader-Bereiche benannt; Manifest-MIME explizit gesetzt. Screenshotreview fand verdeckte Tablet-Navigation: Abstand folgt jetzt per ResizeObserver der Bandhöhe. Ein nach der Bereichsbenennung mehrdeutiger Testselektor wurde auf die konkrete Combobox begrenzt. Kein Gate abgesenkt oder Test deaktiviert.

## Grenzen und Veröffentlichung

Demo zeigt Jetzt; Verlauf und Geld gehören zu ihren Folgetasks und sind nicht als unfertige Navigation sichtbar. Offline-Nutzung setzt einen erfolgreichen vollständigen Online-Aufruf und Service-Worker-Unterstützung voraus. Cache enthält nur öffentliche Programmdateien und synthetische Daten. Kein privater Offline-Modus.

Extern vor öffentlichem 1.0.0 blockierend: EKD-Nutzungsbedingungen/Drittanbieter-Erlaubnis und UUID bei Eigentümerwechsel. G07/Review/Deployment-Nachweise weiterhin separat erforderlich. AGENTS.md und TRD-001 R04 nutzen bereits den angenommenen Anlagen-UUID-Kontoanker nach ADR-008 (b+c); keine erneute Identitätsentscheidung. Kein Commit, Push, GitHub-CI-Lauf oder Railway-Deployment durch diesen Task.
