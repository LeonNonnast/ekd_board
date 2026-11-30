# TASK-012: P4-T2 App-Gerüst und UX-Bausteine

Status: implementiert, lokale Gates bestanden; Orchestrator-Review ausstehend. 30.11.2026. Umfang und Entscheidungen: [ADR-020](../adr/020-app-bausteine.md).

## Umsetzung

Lokale AppShell, StatusBand mit zentraler Priorität, Value und reine Formatierer, Explainer, ErrorCard, Skeleton, ThemeSelect und Offline-Lifecycle. DE/EN-Kataloge vollständig; vorhandene Fehlerübersetzung und Supportdetails wiederverwendet. JSON-Farb-/Musterquelle mit Kontrast-/CSS-Driftprüfung als Teil von `make web-check`. Keine neue Dependency, Migration, API, Providerannahme oder Speicherung. AGENTS/R04 enthielten bereits den angenommenen Anlagen-UUID-Kontoanker; keine sachliche Änderung erforderlich.

Entwicklungs-/Test-Storyboard `/app/_bausteine` mit allen drei Wertdarstellungen, zusätzlich ungültigem Wert, Ladeplatzhalter und Fehlerkarte. Kein Storyboard-Chunk im regulären Produktionsbuild. Komponenten isoliert wiederverwendbar; Dashboard/SSE-Client/Einstellungen verbleiben gemäß Roadmap bei den Folgetasks.

## Verifikation

Befehle unter vorhandener Node 24.22.3 (`/tmp/node-v24.22.3-linux-x64/bin`) und Go 1.27.4. Alle folgenden Abschlussprüfungen bestanden (Exit 0):

| Befehl | Ergebnis |
|---|---|
| `make format-check lint vet test` | gofmt, Go-/Web-Lint, vet und Go-Race-Tests grün; ohne TEST_DATABASE_URL werden eigenständige DB-Integrationstests wie vorgesehen übersprungen |
| `make web-check` | npm ci, QR-Prüfung, Typen, Lint, DE/EN-Verbotswörter, Kontrast-/Token-Driftcheck, 48 Unit-/Komponententests und Produktionsbuild grün |
| `cd web && npm run lint:i18n && npm run test:e2e` | 35 Tests bestanden (1,6 min), echter TLS-Server/Auth/PostgreSQL mit Provider-Simulator |
| `make build` | Vue-Produktionsbuild und eingebettetes Go-Binary erfolgreich |
| Produktionsartefaktprüfung per Python | weder Storyboard-Chunk noch `/app/_bausteine` in den JavaScript-Assets |
| `make vuln` | keine Go-Schwachstellen gefunden |
| `cd web && npm audit --audit-level=high` | 0 Schwachstellen |
| `git diff --check` | keine Whitespacefehler |

Die sechs neuen E2E-Fälle prüfen 320/360/768/1280 px und iPhone-13-/Pixel-7-Profile in Chromium. Jeweils DE/EN und Hell/Dunkel/Automatisch: Screenshots bei 100 % sowie 200 % Schrift, Overflow-Prüfung bei 200 %, mindestens 48 px Navigationsziele, axe ohne Befunde auf Seite und Erklärfenster, Tab/Shift-Tab, Escape und Fokus-Rückgabe. Reduced Motion ist in allen Profilen aktiv. Offline-/Online-Wechsel wird pro Profil geprüft. Visuelle Sichtung der Screenshots einschließlich 360/768/1280 px und 320 px bei 200 %; größere Schrift lässt die mobile Navigation bei Bedarf in zwei Reihen umbrechen. Artefakte lokal unter `web/test-results/components-components-reflow-themes-focus-and-axe-*/` (ignorierte Testausgabe).

Die ersten Browserläufe fanden eine doppelte Landmark, eine unzulässige Beschriftung am generischen Ladecontainer, den Tab-Austritt aus dem nativen Ein-Knopf-Dialog und einen Theme-Konflikt am externen Sprachumschalter. Behoben durch eindeutige Struktur, benannte Gruppe, explizite Tab-Schleife und Sprachwahl innerhalb des Themes. Der abschließende vollständige Lauf ist grün. Ein früher vollständiger Lauf wurde nach 34 Tests mit Signal 143 beendet; dessen Teilergebnis wird nicht als vollständiger Erfolg gewertet. Ein anfänglicher paralleler Lintlauf kollidierte mit `npm ci`; nach abgeschlossenem Installationsschritt erfolgreich wiederholt. Keine Gates abgesenkt oder Tests deaktiviert.

`make postgres-test` nicht separat ausgeführt, da keine DB-/SQL-Änderung; die E2E-Suite verwendet eine echte disposable PostgreSQL-Datenbank. Kein EKD-Live-Zugriff, keine Schlüsseldatei gelesen, kein Commit/Push/Deployment.

## Grenzen

Die Komponentenschnittstellen liefern Events für Neuversuch, Abbruch, Auswahl/Umbenennen und Reconnect; sie behaupten keine implementierte Kontoeinstellungsseite. Aufrufende Seiten liefern Abrufzeit, lokalisierte Backend-Erklärungen, Qualitätsstatus und serverseitigen Wiederaufnahmezeitpunkt. Keine neue Offline-Aufbewahrung. VoiceOver/TalkBack/NVDA und Tests mit Laien benötigen weiterhin die V1-Abnahme. Extern vor öffentlichem 1.0.0 offen: EKD-Nutzungsrechte und UUID bei Eigentümerwechsel.
