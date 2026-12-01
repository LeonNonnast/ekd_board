# ADR-005: Toolchain und Abhängigkeiten

Status: angenommen für den ausdrücklich beauftragten P1-Implementierungsumfang, 30.11.2026. Architektur-/SQL-Review durch den Orchestrator steht aus.

## Kontext

P1 benötigt einen reproduzierbaren Build und eine öffentlich lesbare Landingpage. Auth, OpenAPI-Fachverträge, sqlc-Abfragen und River-Jobs folgen in P2/P4. Die lokale Go-Version war 1.26.8, Node 22.22.1. `govulncheck` meldete erreichbare Standardbibliothekslücken bis einschließlich Go 1.26.8; deshalb wird die von go.dev als aktuell stabil ausgewiesene Go-Version 1.27.4 gewählt. Node 24.22.3 ist eine verifizierte LTS-Version; die lokal vorhandene Node-Version liegt unter den Engine-Anforderungen von jsdom. Die Abhängigkeiten wurden über npm-Registry/Go-Modulproxy und deren mitgelieferte Lizenztexte geprüft.

## Entscheidung

GitHub Actions sind auf verifizierte Commit-SHAs der Tags checkout v4.2.2, setup-go v5.5.0 und setup-node v4.4.0 gepinnt. Lighthouse 13.6.0 (Apache-2.0) wurde ausschließlich als separates lokales Messwerkzeug ausgeführt.

Exakte Versionen in `go.mod`/`go.sum`, `web/package.json`/`package-lock.json`, `tools/versions.json`, Dockerfile und CI. Kein Floating `latest` beim Build.

| Komponente | Version | Lizenz / Einsatz |
|---|---|---|
| Go | 1.27.4 | BSD-3-Clause; Compiler/stdlib, Single Binary |
| Node | 24.22.3 LTS | MIT mit Drittanbieterhinweisen; ausschließlich Build/Test |
| Vue | 3.5.46 | MIT, Composition API/script setup |
| Vite / Vue-Plugin | 8.4.0 / 6.0.11 | MIT, SPA ohne SSR |
| TypeScript / vue-tsc | 5.9.3 / 3.3.14 | Apache-2.0 / MIT; strict |
| Tailwind / Vite-Plugin | 4.3.5 / 4.3.5 | MIT |
| shadcn-vue | 2.9.0 | MIT; lokales Source-Ownership-Muster, CLI-Version reserviert, CLI nicht installiert |
| cva / clsx / tailwind-merge | 0.7.1 / 2.1.1 / 3.7.1 | Apache-2.0 / MIT / MIT |
| Vue Router / vue-i18n | 5.6.0 / 11.4.24 | MIT; lazy Routes, vollständige DE/EN-Kataloge |
| TanStack Vue Query / ECharts | 5.108.4 / 6.1.0 | MIT / Apache-2.0; gewählt, in P1 ohne Laufzeitimport |
| GSAP inkl. ScrollTrigger | 3.15.1 | eigene Standard No Charge License, siehe unten |
| chi | 5.5.0 | MIT; kleiner HTTP-Router |
| pgx v5 | 5.13.0 | MIT; stdlib-Adapter für goose, Fachqueries später sqlc/pgx |
| goose | 3.30.2 | MIT; versionierte SQL-Migrationen und Session-Advisory-Lock |
| sqlc | 1.31.1 | MIT; Tool für P2, keine vorgetäuschte Codegenerierung ohne Queries |
| River | 0.51.2 | MPL-2.0; unmodifiziert vorgesehen, kein Worker/Import vor Sync-Consent |
| oapi-codegen | 2.9.0 | Apache-2.0; Tool ab P2, noch kein Fach-API-Contract |
| golangci-lint / govulncheck | 2.15.0 / 1.10.0 | GPL-3.0 (nur separat ausgeführtes Build-Werkzeug) / BSD-3-Clause |
| Vitest / Vue Test Utils / jsdom | 5.1.2 / 2.4.11 / 31.0.1 | MIT |
| Playwright | 1.65.1 | Apache-2.0; echte Browser-Smokes |
| ESLint / Vue-Plugin / typescript-eslint | 10.16.0 / 10.13.0 / 8.74.0 | MIT |
| @eslint/js / globals / Prettier | 10.0.1 / 17.14.0 / 3.10.1 | MIT |
| Alpine / PostgreSQL Testimage | 3.23.3 / 18.3-alpine3.23 | Betriebssystempakete separat lizenziert / PostgreSQL License |

Der shadcn-Generator zieht in dieser Version ungepatchte Metamorph-/Stylus-Abhängigkeiten ein. Daher keine CLI im Dependency-Graph: die Version ist in package.json `config.shadcnVueVersion` festgelegt, die kleine native Button-Komponente wird lokal gepflegt. Kein kopierter Registry-Code. Overrides für glob 14.0.2, minimatch 11.0.1 und decode-uri-component 0.5.1 beheben transitive npm-Advisories; sie sind im Lockfile festgelegt und durch Build/Tests geprüft. Test Utils 2.4.11 vermeidet weitere Generatorabhängigkeiten. `npm audit` ist ein Gate.

### Lizenzbewertung

MIT/BSD/ISC/Apache/BlueOak erlauben proprietären Anwendungscode mit Erhalt der jeweiligen Hinweise. `scripts/licenses.py` inventarisiert installierte npm-Pakete und aufgelöste Go-Module, bewahrt mitgelieferte LICENSE/NOTICE-Texte und prüft die npm-Lizenzliste. Notices werden im Runtime-Image mitgeliefert. Das ist keine Open-Source-Lizenz für diese Anwendung.

GSAP ist **nicht MIT/Open Source**. [Standardlizenz, Stand 30.05.2025](https://gsap.com/community/standard-license/): kommerzielle Webseiten und Apps inklusive ScrollTrigger kostenlos erlaubt; visuelle Animationsbuilder in Konkurrenz zu Webflow eingeschränkt; Copyright-Hinweise dürfen nicht entfernt werden. Energy Dashboard ist eine Energieanalyse, kein Animationsbuilder. Die Bibliothek bleibt unverändert, ihre Hinweise bleiben im Bundle/Notice erhalten. Keine Weitergabe als eigenständiges Produkt.

River ist **MPL-2.0 mit dateibezogenem Copyleft**, keine Verpflichtung, unabhängige proprietäre Anwendungsdateien offenzulegen. P1 linkt River noch nicht. Vor Auslieferung in P4 unveränderten River-Quellstand und MPL-Lizenz zugänglich machen; Änderungen an River-Dateien müssten unter MPL veröffentlicht werden. Kein River Pro/kommerzielles Add-on gewählt. golangci-lint ist GPL-lizenziert, wird nur als getrenntes Entwicklungswerkzeug ausgeführt und nicht im Binary ausgeliefert. Buildabhängigkeiten enthalten ebenfalls MPL-Dateien (Lightning CSS); keine davon wird in das Produktbundle importiert. Alpine enthält u. a. GPL-BusyBox; bei Image-Weitergabe gelten dessen eigenständige Quellen-/Lizenzpflichten, ohne proprietäre Go-Dateien umzulizenzieren. Upstream-Lizenzen/Quellen zu Alpine-Paketen: https://pkgs.alpinelinux.org/.

## Betrieb und Sicherheit

Konfiguration ausschließlich über Env; Produktion verlangt HTTPS-Origin, PostgreSQL-TLS und zwei unabhängige Base64-32-Byte-Secrets. In P1 nur validiert, noch keine Auth/Verschlüsselung. Kein lokaler fester Secret-Fallback. Ohne lokale DB bleibt Liveness erfolgreich und Readiness 503. DB-Fehler führen beim konfigurierten Start zum Abbruch, ohne DSN/Secret-Logs. Startup hat 60 s, Readiness 2 s und Shutdown 10 s Budget. Pool maximal 5 Verbindungen. goose hält den Advisory-Lock für den Migrationslauf; Readiness verlangt exakt Version 1. Keine tenantbezogenen Tabellen in P1.

HTTP: eigene zufällige Request-IDs statt Vertrauen in eingehende IDs; Logs ohne URL, IP, Body, Cookies oder Query. CSP ohne inline/eval für Skripte. `style-src 'unsafe-inline'` ist für GSAP-Styles notwendig; nur lokale Skripte können diese erzeugen. HSTS nur in Produktion (TLS-Abschluss Railway). Hashassets immutable, HTML no-cache, API/Health no-store; unbekannte Assets niemals HTML-Fallback. API `/v1` reserviert mit JSON-404. Kein Service Worker, Tracking, Cookie oder Providerrequest. GSAP dynamisch nur von Landingroute, bei reduzierter Bewegung gar nicht geladen; Media-Query-Änderungen räumen Animationen auf.

Go-Fachlogik erhält später eigene Pakete; keine fachlichen Formeln in HTTP oder Vue. `web/go.mod` isoliert das Frontendverzeichnis, damit `go test ./...` keine Go-Beispiele aus node_modules ausführt. Web-Build muss vor Go-Build/Tests erfolgen, da dist ausschließlich generiert und ignoriert ist. Keine erfundenen OpenAPI-/sqlc-/River-Artefakte für spätere Phasen.

## Alternativen

Stdlib-Router statt chi möglich; chi vereinfacht Middleware und zukünftige Modulrouten. Eigener Migrationsrunner verworfen: goose bringt Advisory-Lock, History und kontrollierbare SQL-Migrationen. Distroless statt Alpine möglich; Alpine erleichtert in P1 CA-/tzdata-Nachweise und Container-Diagnose. TypeScript 7 wird noch nicht gewählt, um die etablierte Vue-Typprüfung nicht unnötig zu migrieren. Node nur im Build, kein zusätzlicher SSR-Dienst.

## Konsequenzen

Versionsupdates erfordern Lockfile-/ADR-/Lizenzreview. P1 baut und testet die Auslieferungsbasis; weder Main-Branchschutz noch Railway-CI-Verknüpfung können durch Workflow-YAML allein erzwungen werden. Branchschutz und ein Merge erst nach grüner CI bleiben Orchestratoraufgaben. Rechtstextfreigabe und G07 bleiben vor öffentlichem Release offen.

Aktivierungsvermerk P3-T2, 30.11.2026: sqlc 1.31.1 wird mit dem separaten tools/sqlc-Modul samt Prüfsummen tatsächlich verwendet; make generate/generate-check erfassen die Budgetabfragen. Ausgabe für den bestehenden pgx-stdlib-Pool über database/sql, keine zusätzliche DB-Verbindungsschicht. Begründung und ergänzende Lizenzprüfung: [ADR-017](017-budget-und-ram-cache.md).


P7-T2 aktiviert River 0.51.2 und die gleich versionierten Submodule für Worker und Migrationen; transitiv neu im Laufzeitgraph sind lib/pq 1.12.3 und tidwall gjson 1.20.0/sjson 1.2.5/match 1.2.0/pretty 1.2.1 (MIT), unverändert aus dem gepinnten River-Modulgraph. Lizenztexte und River-MPL-Quellhinweise werden von `scripts/licenses.py` erfasst und über das bestehende Docker-COPY unter `/usr/share/licenses/energy-dashboard/` ausgeliefert. Keine Modifikation von River-Dateien. Konkrete Daten-/Queue-/Poolentscheidung: [ADR-028](028-sync-importworker.md).
