---
live_file: "unresolved: Hippocampus nicht verbunden; Live-Datensatz noch anzulegen"
---

# TASK-001: EKD-Vertrag und Identitätsvoraussetzungen nachweisen

Status: **abgeschlossen mit offenen Blockern**, 30.11.2026 (P2-T1); unabhängiges Quellen-/Sicherheitsreview durch den Orchestrator offen. Feature: [FEAT-001](../features/001-live.md). Anforderungen: [TRD-001 R01/R04](../trd/001-v1.md), [TRD-002 L02](../trd/002-landing-page.md), [TRD-004 §9/§10](../trd/004-ux.md).

## Ergebnis

[EKD-Spec/Prüfsumme/Abweichungen](../../contracts/providers/ekd/README.md), [Vertragsbericht](../../contracts/providers/ekd/contract.md) mit durchgängigen Markierungen [Doku]/[Live]/[Abgeleitet] und [25 synthetische Fixtures](../../tests/fixtures/ekd/README.md) liegen vor. Quellen sind die ausdrücklich freigegebenen spec-/fixtures-Dateien und der Bericht des Orchestrators vom 30.11.2026. Keine Rohantworten gelesen oder übernommen, kein Testkey gelesen, kein neuer Live-Request ausgeführt. Übergebene Live-Befunde sind von selbst ausgeführten Prüfungen getrennt.

Die Spec 0.64.6 wurde byte-identisch übernommen. Alle Fixture-UUIDs einschließlich Fehlerpfaden und Key-Metadaten wurden vor dem Schreiben ersetzt. Da die Übergabe-Fixtures noch echte Messwerte enthielten, wurden auch Messwerte, Summen und Kalenderdaten vollständig synthetisiert; null/fehlende Felder und Bucketformen bleiben erhalten. Beim minimalen 401-Fehler ohne Client-Header wurden unbelegte path/timestamp-Metadaten der Übergabe entfernt. Fixtures sind Antwortform-Beispiele und keine Live-Messbelege.

[ADR-006](../adr/006-ux-laien-zuerst.md)/TRD-004 sind angenommen. [ADR-008](../adr/008-kontoanker-anlagen-uuid.md) ist gemäß übergeordneter Nutzervorgabe mit Option **(b)+(c)** angenommen: Anlagen-UUID als Kontoanker, kein Altdatenzugriff durch einen unbekannten Key ohne bestätigten Wechsel aus einer bereits autorisierten laufenden Sitzung. AGENTS.md und R04 sind angepasst. Keine offene Nutzerentscheidung hierzu. Die ursprüngliche Kunden-ID-Voraussetzung wurde ausdrücklich ersetzt, nicht als bewiesen ausgegeben.

R01 dokumentiert belegte Endpunkte und 60/h pro Account aus der Spec (live nicht ausgereizt); L02 dokumentiert den neuen Einstieg. Die [Roadmap P2–P9](000-v1-roadmap.md) übernimmt die bereitgestellten Phasen/Task-Briefs unter den vorrangigen Nutzerentscheidungen. P1 ist bereits als c26f9ea committet. Keine Änderung am Anwendungscode, Adapter, DB-Schema oder der Landing-Umsetzung; letztere folgt in P3-T4. Keine Commits, Pushes oder Deployments durch Codex.

## Offene Blocker und Befundgrenzen

Vor öffentlichem 1.0.0 bleiben gemäß verbindlicher Orchestrator-Vorgabe genau zwei externe Klärungen blockierend (verantwortlich: Nutzer/Orchestrator):

1. **EKD-Nutzungsbedingungen/Drittanbieter-Erlaubnis:** Login, Verarbeitung und gegebenenfalls Speicherung für fremde Kunden sowie Nutzungs-/Verbreitungsrechte der Fremdspec nicht geklärt; deren fehlende Lizenz ist keine Erlaubnis.
2. **Eigentümerwechsel:** EKD-Auskunft fehlt, ob eine Anlagen-UUID neu vergeben wird und wie Rechte entzogen werden. ADR-008 Option (b) schützt gespeicherte Kontodaten; Option (c) bleibt offen.

Weitere technische Punkte sind offen, werden konservativ behandelt und sind keine ausstehenden Nutzerentscheidungen:

- **Kunden-ID nicht belegt:** durch angenommenen Anlagenanker abgelöst; keine Ableitung aus Key-Präfixzahl, Keyhash, Name oder E-Mail.
- **batteryPower-Vorzeichen bei Bewegung nicht live bestätigt:** kein behaupteter Nachweis und keine Freigabe unbelegter Richtungsanzeigen. Historische Lade-/Entladekanäle getrennt halten.
- **304-Kontingent unbekannt:** bis zur belastbaren Klärung jeden Abruf einschließlich 304 zählen. 429 wurde nicht provoziert; Retry-After bei 429 ist unbekannt.
- Geräteinklusion/housePower, Mehranlagen, reduzierte/fremde Scopes, Rotation, Retention/Korrekturen und DST-Übergangstage bleiben gesondert zu prüfen. Ein 404 bei unbekannter UUID ist kein vollständiger negativer Cross-Tenant-Nachweis.

## Tatsächlich ausgeführte Verifikation

Umgebung: Go 1.27.4; Node 24.22.3 LTS aus `/tmp/node-v24.22.3-linux-x64/bin` vorangestellt. Keine Toolchain-/Lockfileänderung.

| Befehl/Prüfung | Ergebnis |
|---|---|
| `cmp` zwischen freigegebener Übergabe-Spec und Repo-Spec | Exit 0, byte-identisch |
| `sha256sum contracts/providers/ekd/customer-api.spec.yaml` | `d5d21593fe0327359b24762623f5e2a9fad2c7512057e4a91fcf60648bfd007b` |
| `grep -rEn 'v1_[0-9]+_[A-Za-z0-9]{6,}' . --exclude-dir=node_modules --exclude-dir=.git` | keine Treffer; erwarteter Exit 1 |
| `grep -rEn '[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}' tests/fixtures` | ausschließlich festgelegte synthetische UUID, Exit 0 |
| Zusätzlicher Python-JSON-/Allowlist-Check aller 25 Fixtures | bestanden; nur synthetische UUID und `v1_0_XXXXX***`, Kalenderdaten ersetzt |
| Quellenmarkierungs-/Link-/Whitespace-Review einschließlich unversionierter Dateien | bestanden; keine fehlenden relativen Linkziele in den geänderten Dokumenten |
| `npx --yes @redocly/cli@1.34.5 lint contracts/providers/ekd/customer-api.spec.yaml` | **Exit 1: ein Upstream-Fehler, acht Warnungen**, siehe unten |
| `make format-check lint vet test web-check` | bestanden: gofmt, golangci-lint (0 issues), Web-ESLint, go vet, Race-Tests, npm ci (0 bekannte npm-Schwachstellen), vue-tsc, drei Unit-Tests und Vite-Build |
| `make build` | bestanden, Vue-Build und eingebettetes Go-Binary |
| `git diff --check` plus Whitespaceprüfung neuer Dateien | bestanden |

`go test -race ./...` führte ohne TEST_DATABASE_URL keinen echten PostgreSQL-Test aus. `make postgres-test` und `cd web && npm run test:e2e` sind hier nicht betroffen und wurden nicht erneut ausgeführt: ausschließlich Dokumentation/Spec/Fixtures, keine DB- oder UI-Änderungen. GitHub-CI und Railway-Deployment wurden nicht ausgeführt und werden nicht als bestanden ausgewiesen. Keine neuen automatisierten Contract-Tests in diesem Doku-Task; deren Implementierung folgt ab P3-T1.

### Review-Nachbesserung P2-T1 (30.11.2026)

In `history_common_work_year.json` wurden die sechs ersten Monats-Buckets von `2025-12-31T23:00:00.000Z` auf `2014-12-31T23:00:00.000Z` korrigiert. Bei der Synthetisierung war der Jahreswechsel nicht vollständig verschoben worden; die Intervalle liefen dadurch rückwärts.

Erneut selbst ausgeführt: rekursive Python-Prüfung aller 25 JSON-Fixtures, 3.000 Intervalle mit `fromTimestamp < toTimestamp` und 2.939 benachbarte Bucket-Paare mit exakt gleichem Ende/Anfang, keine Fehler. `make format-check lint vet test web-check build` mit der oben genannten Node-Toolchain: Exit 0. Spec-SHA256 unverändert wie oben; `git diff --check`: Exit 0. Keine DB-/UI-Änderungen, daher PostgreSQL- und E2E-Gates nicht erneut ausgeführt. Kein Live-Zugriff, Commit, Push oder Deployment. Die dokumentierten Upstream-Lint-Befunde bleiben bestehen; der Fremdspec-Linter wurde für diese Fixture-Korrektur nicht erneut ausgeführt.

### Unveränderte Fremdspec: Lint-Befunde

Werkzeugentscheidung und Lizenzmetadaten: [ADR-014](../adr/014-provider-spec-validierung.md). Standardregelwerk, kein Ignore, keine unterdrückten Regeln:

- Ein Fehler `operation-summary` bei GET history/consumption/work, Spec Zeile 321.
- Eine Warnung `info-license`, Zeile 732.
- Sieben Warnungen `no-invalid-media-type-examples`: 404-Beispielen fehlt errorCode, Zeilen 48, 139, 230, 311, 392, 475, 569.

Die npx-Installation meldete außerdem veraltete transitive Entwicklungsabhängigkeiten; keine davon wurde dem Produktgraph hinzugefügt. npm ci meldete einen bestehenden Hinweis auf ein noch nicht durch allowScripts freigegebenes vue-demi-postinstall; Exit 0, Typprüfung/Tests/Build bestanden. Keine Fremdspec repariert, kein Gate umgangen. Daher ausdrücklich **kein vollständig grüner OpenAPI-Lint-Nachweis**.

## Folgende Contract-Tests

Simulator-/Fixturetests für Antwortformen, Einheiten, null/fehlende Felder, Fehler und die Spec-Abweichungen folgen in P3-T1. Identitäts-/Cross-Tenant-Tests und Kontinuitätsschutz folgen vor Auth-Freigabe gemäß ADR-008 und Threat Model (P2-T2). Tests müssen fachliche Annahmen gezielt widerlegen können; synthetische Fixtures allein bestätigen keine Providersemantik.

Autorisierte Live-Contract-Tests nur separat markiert, opt-in `EKD_LIVE_TESTS=1`, Key ausschließlich aus `/home/leonnonnast/.config/ekd_board/test.env` (`EKD_TEST_API_KEY`), maximal zehn Requests je Lauf, nie in Standard-CI. Keine Key-/Präfix-/Rohantwortausgabe, keine Persistenz, kein Zugriff auf raw/ der Übergabe. Neue Live-Nachweise getrennt datieren; Fixtures niemals automatisch mit Kundenantworten überschreiben.
