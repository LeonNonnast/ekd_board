# TASK-006 / P2-T4: V1-Produktvertrag und Codegenerierung

Status: lokal implementiert und geprüft, 30.11.2026. Orchestrator-Review/Commit offen. Kein Commitversuch, Push, GitHub-CI- oder Deploymentnachweis.

## Umfang

- `api/openapi.yaml`: OpenAPI 3.0.3 mit allen 20 beauftragten Operationen, Cookie-Security und zusätzlichem CSRF-Header bei schreibenden Routen einschließlich Login; Fehler und no-store auch für SSE/Exporte. Login benötigt noch kein Cookie, verlangt laut Vertrag aber Origin/Fetch-Prüfung und Header.
- Anlagen mit internen IDs/Kanälen, number|null-Werte, quality/gemeinsame Coverage, explizite Einheiten, UTC-Zeitstempel/lokale Zone, zeitgültige Dezimaltarife; lokalisierte KPI-Erklärungen und Reproduzierbarkeitsmetadaten. Vier diskriminierte SSE-Payloads, monotone IDs, Reconnect-Snapshot und sichtbare Nachfrage beschrieben.
- Präferenzen mit Sprache/Theme/Einfach-Ausführlich-Analyse/Kartenreihenfolge; isoliertes LIVE ohne vorhandene Kontoeinstellungen. Bestätigter Keywechsel über autorisierte bestehende Sitzung und explizites Login-Feld. Consent mit versionierten Bedingungen, Generation und Widerruf; Export einschließlich gespeicherter Daten/Einstellungen ohne Secrets, Kontolöschung.
- oapi-codegen 2.9.0 strict/chi nach `internal/api/gen`, openapi-typescript 7.13.0 nach `web/src/api/gen`, separate gesperrte Go-/npm-Toolgraphs. 20 strikte 501-Stubs, sichere JSON-Transportfehler und einheitlicher API-404-Fallback. Keine Auth-/Provider-/Persistenzlogik.
- CI und Make-Targets für Spec-Lint/Invarianten/Generierung/Reproduktionsprüfung. Lint verweigert Key-/Token-/Credential-Parameter in URLs und prüft Security/no-store/CSRF sowie Fehlercodes gegen TRD-004 §8.1.
- [ADR-010](../adr/010-api-contract-codegen.md), ADR-007-CSRF-Ergänzung, TRD-001 R06, TRD-004 §8-Codes, README/Systemstand/Betrieb/Changelog und Lizenzinventur aktualisiert. AGENTS und R04 waren bereits korrekt auf ADR-008 b+c/Anlagen-UUID ausgerichtet.

## Lokale Verifikation

Node 24.22.3 aus `/tmp/node-v24.22.3-linux-x64/bin` vorangestellt, Go 1.27.4 gemäß bestehender Toolchain.

| Befehl | Ergebnis |
|---|---|
| `make api-tools` | bestanden, gesperrter npm-Toolgraph installiert |
| `make openapi-lint` | bestanden, keine Spec-Fehler/Warnungen; Invarianten für 20 Operationen bestanden |
| `make generate-check` | bestanden, bytegleiche Go-/TS-Generierung und `git diff --exit-code` für Generatverzeichnisse |
| `make format-check` | bestanden |
| `make vet` | bestanden |
| `make lint` | bestanden, golangci-lint 0 Befunde und ESLint |
| `make test` | bestanden, Go-Race-Tests einschließlich aller 20 Stub-Routen und negativer Transportfälle; echter DB-Test ohne TEST_DATABASE_URL übersprungen |
| `make vuln` | bestanden, keine Go-Sicherheitsbefunde |
| `make web-check` | bestanden, npm ci/typecheck/lint, 5 Unit-Tests, Vite-Build; npm-Audit beim Installieren ohne Befunde |
| `make build` | bestanden, Vite und Go-Single-Binary |
| `npm audit --prefix tools/openapi --audit-level=moderate` | bestanden, 0 Befunde |
| `go -C tools/codegen mod verify` | bestanden |
| `python3 scripts/licenses.py` | bestanden, 354 Lizenzdatensätze einschließlich Toolgraphs |
| `git diff --check` | bestanden |

Neue Generatdateien sind noch unversioniert, weil ausschließlich der Orchestrator nach Review committet. Deshalb ergänzt generate-check den Git-Check durch einen Vorher-/Nachher-Bytevergleich aller Generatdateien; der Reproduktionsnachweis gilt auch ohne Staging. Der Git-Check allein wäre hier unzureichend. CI prüft nach dem Commit denselben Befehl gegen versionierte Artefakte.

Keine UI- oder DB-Änderungen: Playwright-Screenshots/E2E und `make postgres-test` nicht betroffen. Kein Live-Test/Provideraufruf und kein Zugriff auf Testschlüssel oder raw-Verzeichnis. Vorbereitende Fehler im Tool-Checksum-Graph und Lizenzinventar wurden korrigiert; der vollständige abschließende Gate-Lauf war grün.

## Grenzen und Folgearbeit

Auth-/Origin-/CSRF-/Tenant-/Scope-Guards, vollständige Schemaeingabevalidierung, reale SSE-Übertragung und alle Fachaktionen folgen ab P3. Generierte Transportdekodierung ersetzt diese Prüfungen nicht. Die Stub-Tests belegen ausschließlich Inertheit und Fehlerformat, keine funktionierende Mandantentrennung einer noch nicht existierenden Fachimplementierung. Kein sichtbarer Anmelde- oder Entwicklungsstatus ergänzt.

Consent-Frequenz/Retention werden erst in ADR-013 verbindlich festgelegt. Semantische KPI-/Bilanzannahmen bleiben an die vorgesehenen Contract- und Engine-Tests gebunden. G01/G04-Review und G07 bleiben beim Orchestrator; öffentliche 1.0.0-Blocker bleiben EKD-Nutzungsbedingungen/Drittanbieter-Erlaubnis und EKD-Auskunft zur UUID bei Eigentümerwechsel.
