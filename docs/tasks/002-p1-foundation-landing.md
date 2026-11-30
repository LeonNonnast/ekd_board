# TASK-002: P1 Foundation + Landing

Status: implementiert und lokal verifiziert am 30.11.2026; unabhängiges Review, Commits, GitHub-CI und Railway-Nachweis offen. Auftrag direkt vom Nutzer gemäß ADR-002. Keine Veröffentlichung und kein Push autorisiert.

## Umfang

ADR-005 mit exakten Versionen/Lizenzen, Go-Modul und Env-Konfiguration, chi HTTP-Server mit JSON-Logs/Securityheadern und Graceful Shutdown, goose-Migrationen unter PostgreSQL-Advisory-Lock, pgx-DB-Grenze und Health/Ready. Vue 3 strict SPA mit eingebettetem Build, lazy Landing-/Login-/Rechtsrouten, DE/EN, GSAP/ScrollTrigger-SVG nur für Landing, Light/Dark und reduced motion. Native deaktivierte Login-UI, ausdrücklich markierte Rechtstextentwürfe. Keine Auth, Kundendaten, API-Fachverträge, KPI-Formeln oder Providerannahmen.

Dockerfile, railway.json, .dockerignore, .env.example, Makefile, GitHub Actions, Drittanbieterinventar/-texte und Betriebs-/Handbuchdoku enthalten. Zukünftige sqlc/oapi-codegen/River-Versionen sind festgelegt, aber diese Komponenten werden ohne ihren P2/P4-Fachumfang noch nicht ausgeführt oder gelinkt. shadcn-CLI bleibt wegen ungepatchter Generatorabhängigkeiten aus dem installierten Graph; lokale kleine UI-Komponente nach dessen Source-Ownership-Prinzip, kein kopierter Registry-Code.

## Tatsächlich ausgeführte Prüfungen

Toolchain für den finalen Lauf: Go 1.27.4 und Node 24.22.3 LTS. Node-Binary von nodejs.org mit SHA256 gegen die veröffentlichte SHASUMS256.txt geprüft und in /tmp für diese Session verwendet. Lokales Go 1.26.8 wurde nach govulncheck-Befunden durch die aktuelle stabile Toolchain ersetzt; kein Vulnerability-Gate deaktiviert.

| Befehl | Ergebnis |
|---|---|
| `gofmt -w cmd internal`, `make format-check` | bestanden |
| `go vet ./...` | bestanden |
| `go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0 run` | 0 issues |
| `go test -race ./...` | bestanden; DB-Test ohne TEST_DATABASE_URL ausdrücklich übersprungen |
| `make postgres-test` | bestanden gegen echtes postgres:18.3-alpine3.23; drei konkurrierende Starter, Migration mehrfach idempotent, Readiness lehnt fremde Version ab |
| `cd web && npm ci` | bestanden; finaler Graph ohne bekannte npm-Advisories |
| `npm run typecheck`, `npm run lint` in web | bestanden |
| `npm run test:unit` in web | 3 Tests bestanden: DE/EN-Inhalte, kein Animationsstart bei reduced motion, Katalogvollständigkeit |
| `npm run build` in web | bestanden; GSAP, ScrollTrigger und Animation in separaten Chunks |
| `make build` | Go-Binary mit eingebettetem Vue-Build erstellt |
| `npm run test:e2e` in web | 3 Chromium-Tests bestanden: Sprachwechsel/HTML-lang/Login/Rechtstexte; mobile Dark/reduced motion/keine API-/Fremdrequests oder Cookies; Login lädt kein GSAP |
| `go run golang.org/x/vuln/cmd/govulncheck@v1.10.0 ./...` | No vulnerabilities found |
| `cd web && npm audit --audit-level=moderate` | 0 vulnerabilities |
| `python3 scripts/licenses.py` | 306 Lizenzdatensätze inventarisiert, npm-Lizenzliste geprüft und Texte bewahrt |
| `DOCKER_CONFIG=/tmp/energy-docker-config docker build -t energy-dashboard:p1 .` | bestanden, final mit Go 1.27.4 und Notices |
| `bash scripts/container-smoke.sh` | echte PostgreSQL-DB + gebaute Runtime: /healthz, /readyz, /, /app/login, /impressum, /datenschutz jeweils 200; /v1/not-implemented 404; UID 10001, kein Node, CA/tzdata; bei DB-Ausfall Ready 503/Health 200; SIGTERM Exit 0 |
| `git diff --check` | bestanden für versionierte Änderungen; alle neuen Dateien separat auf Whitespace geprüft |

Go-Tests prüfen Produktionspflichtfelder, Port/Env, Secretformat, URL/TLS und redigierte Fehler; HTTP-Tests prüfen SPA-History-Fallback, fehlende Assets, JSON-404, Cache-/Securityheader und fehlgeschlagene Readiness. DB-Testdaten sind ausschließlich synthetische disposable Metadaten. Kein autorisierter EKD-Zugang benötigt oder verwendet.

Desktop (1440 px, hell) und Mobile (375 px, dunkel) wurden im Chromium aufgenommen und visuell geprüft. Keine horizontalen Überläufe im mobilen Browser-Test. Keine WCAG-Vollzertifizierung behauptet.

## Lighthouse Mobile

Lighthouse 13.6.0 (Apache-2.0), Chromium 159.0.8154.6, lokales eingebettetes Go-Binary mit Standard-Mobile-Simulation. Messwerte und Umgebung: [Lighthouse-Nachweis](../verification/p1-lighthouse-mobile.json). Finaler Messwert: **Performance 100 / Accessibility 100 / Best Practices 100**. Ziel L07 (jeweils mindestens 90) lokal erreicht. Lokale Labormessung, keine Aussage über Railway-Netzwerklatenz.

## Offene Freigaben und Grenzen

- `.git` ist durch die vorgegebene Sandbox **read-only**. `git switch -c feat/p1-foundation-landing` scheiterte am Anlegen des Refs; `git add … && git commit …` scheiterte an `.git/index.lock` vor dem Commit. Kein Commit erstellt und keine Identität überschrieben. Globale Identität war korrekt: Leon Nonnast <leonnonnast@outlook.de>. Gewünschter Footer: `Co-Authored-By: Codex <noreply@openai.com>`.
- Vorgesehene kleine Commitgruppen: `docs: pin P1 toolchain and dependency licenses`; `feat: add Go foundation and PostgreSQL migrations`; `feat: add bilingual energy landing and login placeholder`; `build: add Docker Railway and CI verification`. CHANGELOG enthält alle Änderungen. Der Orchestrator muss sie nach Review in einer Umgebung mit schreibbarem `.git` committen.
- Keine Pushes, Deployments, echten Secrets oder Railway-Änderungen durchgeführt. D09 und Deployment-Akzeptanz von TRD-003 bleiben offen. GitHub Actions nur konfiguriert, kein realer CI-Lauf/Branchschutz nachgewiesen.
- G01–G06 soweit P1 betroffen lokal geprüft; unabhängiges Architektur-/SQL-/Sicherheitsreview steht aus. Noch keine G07-Freigabe, Produktions-Restore, Rechtsfreigabe oder bestätigte Provider-Identität. P2–P6 bleiben eigenständige Aufgaben.
