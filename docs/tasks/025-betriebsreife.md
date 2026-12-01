# TASK-025: P8-T2 Betriebsreife und Härtung

Status: implementiert und lokal geprüft. Orchestrator-/Security-/SQL-Review und G07 separat. 01.12.2026. Grundlage: TRD-001 R07, TRD-003 D01–D10; [ADR-031](../adr/031-betriebsreife-und-metriken.md).

## Ergebnis

- `/metrics` im Prometheus-Format 0.0.4 mit getrenntem Env-Bearer, constant-time Digestvergleich, 401 ohne gültiges Token, no-store und Securityheadern. Festes Labelschema ohne Konto-/Anlagen-/IP-Werte. API-Latenzhistogramm, Status-/429-Zähler, tatsächliche EKD-Transportversuche nach fester Klasse/Status, aktive SSE-Anfragen und aggregierte PostgreSQL-Gauges für Budget/Job-Lag/DB-Größe. Keine neue Bibliothek; Alternativen/Lizenzentscheidung in ADR-031.
- Globaler `/v1`-Schutz 100/s, Burst 300 vor Auth/DB, Eingabegrenze 1 MiB zusätzlich zu engeren Handlerlimits, Recovery mit Request-ID ohne Panicinhalt. Bestehende HSTS/CSP/Permissions-Policy gelten auch für neue Route und Fehler.
- `APP_ENV=staging` und `PROVIDER=sim` verwenden vorhandene synthetische Providerdaten. Produktion akzeptiert ausschließlich ekd. Eigene Staging-DB/-Rolle im bestehenden PostgreSQL dokumentiert, keine Umgebung provisioniert.
- `server --migrate-only` startet keine Worker/HTTP-/Providerabrufe. Restoreprobe mit disposable PostgreSQL 18.3, Custom-Dump, frischer DB, Schema-/Datenvergleich, wiederholten Migrationen und HTTP-Smoke; CI-Schritt ergänzt. Container-Smoke prüft echte Auth gegen Simulator, Erststartschutz, SSE-Snapshot/-Heartbeat, Metrikschutz und Runtime/Shutdown. Dockerfile kopiert bisher fehlenden eingebetteten KPI-Katalog und Schema in den Go-Build.
- Erststart-Login verwendet `service_starting` mit Retry-Angaben; eigener DE/EN-Countdown ohne Zuschreibung an EKD. Globaler Dienstschutz: `api_rate_limited`. OpenAPI/Go/TS, UX-Fehlertabelle und Auth-ADR aktualisiert; Backend-/Browser-Negativtests.
- README, AGENTS, CHANGELOG, TRDs, ADRs, Systemstand und Betriebsdoku aktualisiert. Keine neue Migration/Dependency. **METRICS_TOKEN ist neu verpflichtend für Produktion und Staging**, Base64 von 32 unabhängigen Zufallsbytes. PROVIDER optional, Default ekd. Keine Railway-Variable geändert, keine echten EKD-Aufrufe oder Schlüssel verwendet.

## Verifikation

Node 24.22.1 über vorgegebenen PATH. Ausschließlich lokale Nachweise, keine Aussage über GitHub-CI/Deploy. 
| Befehl | Ergebnis |
| --- | --- |
| `make format-check vet lint test` | grün; Go einschließlich Race-Detector |
| `make postgres-test` | grün gegen disposable PostgreSQL 18.3; Metrik-SQL, Auth-/Tenant-/Widerrufs-/Worker-/Migrations-Negativtests |
| `make vuln` | grün; keine bekannten Go-Schwachstellen gefunden |
| `make web-check` | grün; Typen, Lint, DE/EN/Verbotswörter, Kontrast, 10 Vitest-Dateien / 76 Tests, Build und Bundlegrenzen |
| `bash scripts/restore-test.sh` | grün; Dump, frische DB, Schema-/Datenvergleich, Goose-/River-Stand, doppelte Migration, Health/Ready |
| `make build` | grün; Vue und eingebettetes Go-Binary |
| `DOCKER_CONFIG=/tmp/energy-docker-config docker build -t energy-dashboard:p1 .` | grün; alternative Docker-Konfiguration wegen schreibgeschütztem Home-Verzeichnis |
| `bash scripts/container-smoke.sh` | grün; Login/Erststartcode, SSE-Snapshot/-Heartbeat, Metriken 401/200, Header, DB-Ausfall/Readiness, non-root/CA/tzdata und Shutdown |
| `make openapi-lint` | grün; 21 Operationen und Contract-Invarianten |
| `make generate-check` | Generierung bytegleich; nachgeschaltetes Git-Diff-Gate rot wegen beauftragter, uncommitteter Go-/TS-Vertragsänderungen. Nach Orchestrator-Commit erneut ausführen, Gate unverändert. |
| `python3 scripts/licenses.py` | grün; 412 geprüfte Lizenzdatensätze, Notices unverändert |
| `cd web && npm audit --audit-level=high` | Exit 0; zwei bestehende moderate Befunde (glob 14.0.2 / js-beautify 1.15.4), keine Lockfile-/Versionsänderung in diesem Task |
| `cd web && npm run test:e2e -- --workers=2` | **101/101 grün (3,6 min)**; vollständiger Gesamtlauf mit zwei Workern |
| `git diff --check`; `bash -n scripts/restore-test.sh scripts/container-smoke.sh` | grün |

ESLint meldet die vorhandenen 546 Formatwarnungen ohne Fehler, Vite den vorhandenen großen History-Chunk; Bundleprüfung besteht. Ein erster E2E-Gesamtlauf mit einem Worker endete nach 44 bestandenen Tests durch SIGTERM (Exit 143), ohne gemeldeten Testfehler. Auch eine lange kombinierte Gate-Shell wurde per SIGTERM beendet; die betroffenen Gates wurden einzeln erfolgreich erneut ausgeführt. Der erste vollständige Zwei-Worker-Lauf hatte 100 bestandene Tests und einen Fehler: normale parallele Navigationen erschöpften die anfängliche globale Grenze 20/s, Burst 120. Der Snapshot belegte `api_rate_limited` an der Anmeldung. Grenze daher begründet auf 100/s, Burst 300 angehoben (ADR-031), engere Login-/EKD-Limits unverändert; der anschließende vollständige Lauf besteht mit 101/101 Tests. Keine Tests ausgelassen oder Gates abgeschaltet.

Screenshots des neuen Dienststart-Hinweises unter `web/test-results/auth-service-recovery-*/recovery-{360,768,1280}.png` visuell geprüft: kein horizontaler Überlauf, Text/Abstände erhalten. Browserprüfung testet auch Sprachwechsel und gesperrten Anmeldeknopf während des Countdowns; vorhandene iPhone-/Pixel-/Hell-/Dunkel-/axe-Prüfungen im Gesamtlauf.

## Review-Nachbesserung vom 01.12.2026

Die fünf `rg`-Aufrufe in `scripts/container-smoke.sh` durch `grep -q` bzw. `grep -qi` ersetzt. Der Smoke-Test benötigt damit kein Ripgrep auf Host oder CI-Runner. Sonstige Prüfungen unverändert.

Erneut lokal ausgeführt, jeweils Exit 0: `make format-check lint vet test web-check build` (Node 24.22.1), `make postgres-test`, `bash scripts/restore-test.sh`, `DOCKER_CONFIG=/tmp/energy-docker-config docker build -t energy-dashboard:p1 .`, `bash scripts/container-smoke.sh` und `cd web && npm run test:e2e -- --workers=2` (101 bestanden, 3,3 min). Shell-Syntax und `git diff --check` ebenfalls grün. Bestehende ESLint-/Vite-Warnungen bleiben. Kein CI-/Deploymentnachweis oder Commit durch diese Nachbesserung.

## Betriebsgrenzen

Genau eine HTTP-Replik wegen prozesslokaler Schutzlimits. Zähler sind pro Prozess; ein separat gestarteter worker-only-Prozess hat keinen HTTP-Metriklistener, während die DB-Gauges auch seine Queue-/Budgetzustände abbilden. Für den V1-Standard mit eingebettetem Worker werden dessen EKD-Versuche mitgezählt. Kein Coverage-/Kostenmonitoring neu implementiert.

Staging-Provisionierung, produktive TLS-/Proxy-/SSE-/Rollback-Proben, reale Backup-/Logretention und Restore eines verschlüsselten Betriebsbackups mit Lösch-/Widerrufsabgleich bleiben G07-Nachweise beim Betreiber/Orchestrator. Die Doku erfindet keine Backupfrist. Externe 1.0.0-Blocker bleiben EKD-Erlaubnis und UUID bei Eigentümerwechsel. Kein Commit/Push/Deployment; `.git` unverändert.
