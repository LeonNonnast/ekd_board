# TASK-007: Provider-Schnittstelle, EKD und Simulator

Status: lokal implementiert; Gates/Nachweise siehe unten, Orchestrator-Review ausstehend. Datum 30.11.2026. Umfang: TRD-001 R01/R02/R05, TRD-004 U16/U44/U48.

## Umsetzung

`internal/provider` definiert Kanäle/Einheiten/UTC-Intervalle, Nullable-Werte und Qualitätsstatus, Query/ETag-Vertrag, redigierte Fehler, Kalendergrenzen, Bilanzprüfung und explizite begrenzte Konstantleistungsintegration. `internal/provider/ekd` implementiert die fünf Operationen auf fester HTTPS-Origin, Request-Timeout, Redirect-Verweigerung, begrenzte Antwortgröße und keine Logs/automatischen Retries. `internal/provider/sim` liefert alle sechs beauftragten Profile mit fester Uhr/Seed, Fehlerklassen, Verzögerungen, DST, Geräten und Lücken. Kein Server-/UI-/DB-Anschluss. Entscheidungen und Grenzen: [ADR-016](../adr/016-provider-adapter-simulator.md).

Alle 25 vorhandenen JSON-Fixtures sind durch den Testlauf erfasst: Anlagen/Key-Metadaten, NOW, History einschließlich abweichender Auflösungen und SOC-Timeline, Totals sowie Fehler. GridDraw-Fixture wird zum Parsernachweis als einzelner Common-Kanal eingelesen; der nicht benötigte Sonderendpunkt ist nicht Teil des Adapters. Zusätzliche Tests prüfen fehlende/null Werte, Verbrauchsvorzeichen/Netzrichtungswechsel, abgeleitete Batterie, ungültige Zeitintervalle, Lücken/Überlappungen, DST, ungültige Bilanzen ohne Korrektur, 1000 W × 30 min, 304, keine Retries, feste Header/Origin und redigierte Parser-/Transport-/HTTP-Fehler. Simulator prüft fremde Anlage negativ, Geräteprofile, deterministische Wiederholung, Seed und abbrechbare langsame Antworten.

## Nachweise

Tatsächlich lokal ausgeführt am 30.11.2026:

| Befehl | Ergebnis |
|---|---|
| `make format-check vet lint test vuln build` | Exit 0; golangci-lint 0 Befunde, `go test -race ./...` bestanden, govulncheck ohne Befund, Vue-/Go-Build bestanden |
| `make web-check` | Exit 0; npm ci, Typecheck, ESLint, 5 Unit-Tests und Vite-Build bestanden |
| `make openapi-lint generate-check` | Exit 0; Vertragsinvarianten und bytegleiche Generierung, kein Generatdiff |
| `GOMAXPROCS=2 go test -run XXX -fuzz FuzzParseHistory -fuzztime 30s ./internal/provider/ekd` | Exit 0; letzter Lauf 227.872 Ausführungen, kein Fehler; Fuzz-Seeds auf kurze Timelines reduziert, vollständige Fixtures zusätzlich unverändert im regulären Test |
| `GOMAXPROCS=2 go test -run XXX -fuzz FuzzIntervals -fuzztime 30s ./internal/provider` | Exit 0; 2.184.514 Ausführungen, kein Fehler |
| `EKD_LIVE_TESTS=1 go test -tags ekdlive ./internal/provider/ekd -run '^TestLiveContract$' -count=1 -v` | Exit 0, fünf Requests (Liste, Key-Metadaten, NOW, common/work, common/power); Batterie-Untertest wegen unzureichender Bewegung ausdrücklich SKIP, kein bestätigtes Batterievorzeichen |
| `go test -tags ekdlive ./internal/provider/ekd -run TestLiveContract -v` | Ohne Opt-in ausdrücklich SKIP; regulärer CI-/Testlauf greift nicht auf EKD zu |
| `grep -rn 'x-client-api-key' internal` gefiltert mit `grep -v _test` | Genau ein Treffer: Header-Setter in `ekd/client.go` |
| `git diff --check` und gezielte Secretmuster-Prüfung der neuen Providerquellen/Dokumente | Exit 0; kein EKD-Keymuster |
| `python3 scripts/licenses.py` | **Exit 1**, bestehende optionale Web-Abhängigkeit `atob@2.1.2`: `(MIT OR Apache-2.0)` fehlt in bestehender Allowlist. Keine neue Dependency durch diesen Task; Skript/Allowlist/Notices unverändert. Diesen zusätzlichen Gate-Befund nicht als bestanden werten. |

Ein erster Lintversuch überlappte mit `npm ci` aus web-check und fand deshalb das System-ESLint statt des lokalen Pakets. Anschließend alle Pflicht-Go-Gates nach abgeschlossenem npm ci erneut erfolgreich ausgeführt. Bei der Abschlussprüfung Simulator-Gap auch für native 4h-Buckets abgesichert; Geräteenergie und Gesamtlast nutzen dieselben synthetischen 15-Minuten-Energieintervalle, erneuter Race-/Gate-Lauf bestanden.

Keine UI-/DB-Änderung, daher keine neue E2E-/PostgreSQL-Prüfung erforderlich. Der reguläre DB-Integrationstest ohne TEST_DATABASE_URL ersetzt keinen echten PostgreSQL-Nachweis. Keine Commits/Pushes/Deployments und kein GitHub-CI-Nachweis; `.git` bleibt unverändert.

## Offene Punkte

Review der Providersemantik/Prüftoleranz durch Orchestrator; bestehender Lizenzgate-Befund zu atob (oben). Kein integriertes Abrufbudget oder Scope-Koordinator in diesem Task: vor Serveranschluss zwingend ADR-007/008/009 umsetzen. Geräteinklusion und bewegtes Batterievorzeichen bleiben nur mit hinreichendem Live-Nachweis bestätigbar. Externe öffentliche 1.0.0-Blocker: Nutzungsbedingungen und UUID bei Eigentümerwechsel.
