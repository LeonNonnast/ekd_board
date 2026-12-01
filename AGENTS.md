---
live_file: "unresolved: Hippocampus nicht verbunden; Live-Datensatz noch anzulegen"
---

# Arbeitsregeln – Energy Analytics V1

## Verbindliche Grundlage

Die vom Nutzer freigegebene V1-Planung vom 30.11.2026 gilt. Einstieg: [README](README.md), [Anforderungen](docs/trd/001-v1.md), [Entscheidungen](docs/adr/001-v1-baseline.md), [Systemstand](docs/system-infra.md). Verbindliche UX: [TRD-004](docs/trd/004-ux.md) und [ADR-006 – Laien zuerst](docs/adr/006-ux-laien-zuerst.md), angenommen am 30.11.2026. Vor Änderungen relevante ADRs und [EKD-Contract](contracts/providers/ekd/README.md) lesen. Fahrplan: [V1-Roadmap](docs/tasks/000-v1-roadmap.md).

## Produktgrenzen

Öffentliche mandantenfähige, rein lesende Energieanalyse für private Anlagenbesitzer; erster Provider EKD AMPERE.IQ. Interne V1-Grenze: kein Billing und keine Werbung; kein öffentliches Kosten- oder Werbeversprechen. Keine Zahlungen, Abos, KI, MCP, Anlagensteuerung oder Simulationen; keine vorsorglichen Billing-/Ad-Module. Proprietär, keine Open-Source-Lizenz hinzufügen. Drittanbieter-Lizenzen prüfen.

## Architektur

Go, modularer Monolith; Vue 3 Composition API/script setup, TypeScript strict, Vite, SPA ohne SSR. REST/OpenAPI Contract First mit generierten Clients; PostgreSQL, pgx/sqlc, River. shadcn-vue/Tailwind; SSE für Browser-Livedaten. Dynamische versionierte deklarative KPI-Engine, keine KPI-spezifischen Switches oder Formeln im Frontend. DE und EN vollständig ab V1.

Vue-Build per go:embed im Go Single Binary; Multi-stage Docker ohne Node zur Laufzeit; Railway mit eigener Datenbank im gemeinsamen PostgreSQL (siehe [ADR-003](docs/adr/003-railway-shared-postgres.md)). Worker zuerst im Serverprozess mit kontrolliertem Shutdown, später separat startbar. Kein Redis/Kubernetes. Hilfsbibliotheken und sämtliche Versionen per ADR begründet wählen und pinnen; Empfehlungen sind keine beschlossenen Abhängigkeiten.

## Provider und Sicherheit

Keine EKD-Endpunkte, Einheiten, Vorzeichen, Frequenzen oder Identitäten erfinden. Die Kandidaten-Endpunkte sind durch Spec 0.64.6 und den übergebenen Live-Bericht belegt; 60 Requests/h pro Account sind laut Spec dokumentiert, live nicht ausgereizt. [TASK-001](docs/tasks/001-provider-discovery.md) dokumentiert Evidenz, synthetische Fixtures und offene Details. Eine stabile Kunden-ID ist NICHT belegt; [ADR-008](docs/adr/008-kontoanker-anlagen-uuid.md) ersetzt sie durch den angenommenen Anlagen-UUID-Kontoanker (Option b+c). Vor öffentlichem 1.0.0 blockierend bleiben EKD-Nutzungsbedingungen/Drittanbieter-Erlaubnis und die EKD-Rückfrage zur UUID bei Eigentümerwechsel.

Identität über eindeutig einem Konto zugeordnete (provider, externalInstallationUuid), interne Konto-UUID bei eindeutigem Anlagenanker stabil, gemäß ADR-008. Gleiche UUIDs allein erlauben mit unbekanntem Key keinen Zugriff auf gespeicherte Kontodaten (einschließlich Einstellungen): dafür bestätigter Keywechsel aus einer bereits autorisierten laufenden Sitzung und erneute Scope-Prüfung; sonst isoliertes LIVE, kein Auto-Merge. Jede Query, jeder Cache und Job an Mandant und nachgewiesene Anlagenberechtigung binden; bei unklarer Berechtigung Zugriff verweigern. Kein Merge über E-Mail, Namen oder Keyhash. Admin separat autorisieren. Negative Cross-Tenant-Tests verpflichtend.

Vor Auth-Implementierung gilt [ADR-007](docs/adr/007-threat-model-auth.md) (angenommen vorbehaltlich Orchestrator-Review). Threat Model: Keydiebstahl, IDOR, Session-Fixation, CSRF, XSS, Leaks, Widerrufsraces. Keys nur per HTTPS POST; niemals URL, Logs, Telemetrie, Browser-Storage oder Bundle. Opaque Sessions mit gehashten IDs, Ablauf/Rotation und Secure/HttpOnly/SameSite-Cookies; CSRF-Schutz und Login-Limits. Private Antworten no-store. Verschlüsselte persistierte Credentials mit authentifizierter Verschlüsselung, Nonce und Keyversion; Master-Key außerhalb der DB. Keine Kundendaten in Prompts/Fixtures. EKD-Live-Contract-Tests nur separat markiert und opt-in mit EKD_LIVE_TESTS=1; Testkey ausschließlich aus /home/leonnonnast/.config/ekd_board/test.env (EKD_TEST_API_KEY), maximal zehn Requests pro Lauf, niemals ausgeben oder persistieren. Kein Zugriff auf raw/ der Übergabe.

LIVE ist Standard: nur bedarfsgerechte Abrufe, keine persistenten Keys oder Energiedaten, temporäre serverseitige Credentials mit TTL. SYNC ausschließlich nach separatem versioniertem Opt-in mit Zweck, Umfang, Frequenz, Retention und Widerruf. Logout beendet Session, nicht Sync. Widerruf stoppt Jobs, löscht Credentials und verhindert laufende Commits durch Consent-Generation/Fencing. Ungültige Keys pausieren Sync; Ersatz nur nach Identitäts-/Scope-Prüfung. Berechtigungen revalidieren.

## Daten und KPI

UTC speichern, IANA-Zeitzone für lokale Grenzen, halb offene Intervalle [start,end). Unbekannt ist niemals null Watt; fehlende Werte bleiben null mit Status. Native Energieintervalle bevorzugen; Integration nur mit expliziter Methode und maximaler Lücke. Keine Zählerdifferenz über Resets. Keine Doppelzählung von Geräten. Geld als Decimal oder skalierten Integer.

Coverage aus gültiger gemeinsamer Dauer; Status complete/partial/unavailable/invalid. Quoten aus aggregierten Zählern/Nennern statt Mittelwert von Tagesquoten. Reproduzierbare Auswertung mit explizitem Zeitraum, Zeitzone, Datenstand und Definitionsversion/hash. DSL mit AST-, Typ-, Einheitenprüfung, DAG, Testvektoren und Ressourcenlimits; keine beliebige Codeausführung, I/O oder implizite Uhrzeit. Semantikänderung erhöht Version; atomare Aktivierung und Rollback.

Idempotente Imports; ein aktiver Job pro Mandant/Anlage/Datenstrom, DB-Leases, Watermark atomar mit Daten. Pro Kontoanker über alle Keys/Tabs/Jobs koordiniertes Rate-Limit gemäß [ADR-009](docs/adr/009-ekd-abrufbudget.md): höchstens 50/h eigener Abrufe über vier 15-Minuten-Buckets in PostgreSQL; 10/h Provider-Reserve, kein zusätzliches Hintergrundbudget. Live-Richtwert 2 min nur bei sichtbarer Nachfrage, bei mehreren Anlagen/Budgetknappheit langsamer. Scope-Prüfungen, Retries und 304 zählen mit. Vor Kontoauflösung kurzlebiger prozesslokaler Key-Fingerprint-Zähler ohne Persistenz. 429 pausiert bis zur nächsten Viertelstundengrenze plus Jitter (gültiges Retry-After zusätzlich beachten); begrenztes Backoff, 401/403 pausieren. River-Payloads nur Referenzen. SSE snapshot/update/status/heartbeat, monotone Stream-IDs, Reconnect-Snapshot, begrenzte Puffer, Scope-Prüfung während Verbindung. Keine Hintergrundabfragen ohne aktive Live-Nachfrage.

## Code und Verifikation

Fachlogik unabhängig von HTTP/DB/Vue/EKD; kleine Interfaces an I/O-Grenzen. Go: gofmt, Fehler wrapping/klassifizieren, context und Timeouts an I/O, keine globalen veränderlichen Zustände; kontrollierte Goroutines. SQL explizit/parametrisiert, Constraints und Transaktionen, versionierte Migrationen. Vue ohne unbegründetes any, Server-State nicht in Pinia duplizieren. Konfiguration validieren; .env.example ohne Secrets. Neue Dependencies begründen und Lizenz prüfen.

Tests passend zum geänderten Bereich: KPI/Mapping/Identität/Tarifwechsel; Parser/Intervalle/Resets fuzztesten; echte PostgreSQL-Integration, simuliertes EKD, autorisierte Live-Contracts separat. E2E für Login, Live, Sync, Widerruf, Export/Löschung. DST 23/25h, Nullnenner, Datenlücken, Richtungswechsel, fehlende Geräte prüfen. 1000 W über 30 min = 0,5 kWh; 2/10 = 20 %. Keine Gates umgehen oder fehlgeschlagene Tests deaktivieren.

CI-Pflichtbefehle (Toolchain in P1 eingerichtet, siehe README und ADR-005): gofmt-Prüfung, go vet ./..., golangci-lint run, go test -race ./..., govulncheck ./...; web: npm ci, npm run typecheck, npm run lint, npm run test:unit, npm run build. Zusätzlich OpenAPI/Schema-Lint, Codegenerierung ohne Diff, Migrationstest, Secret-/Dependency-/Lizenzprüfung und betroffene Contract-/E2E-Prüfungen. Build-/Testbefehle und CI-Workflow sind in P1 eingerichtet; lokale Nachweise siehe docs/tasks/002-p1-foundation-landing.md. Einen GitHub-CI-Lauf oder Deployment nur mit tatsächlichem Nachweis als bestanden ausweisen.

## Orchestrierung (ADR-002)

Claude orchestriert, Codex implementiert. Claude zerlegt Arbeit in Tasks unter docs/tasks/, schreibt ADR/TRD, startet Codex (`codex exec`) je Task mit klarem Umfang, prüft Ergebnis (Diff, Gates, Deploy) und gibt frei. Codex setzt Code, Tests, Migrationen, Contracts und betroffene Doku um, trifft keine stillen Architekturentscheidungen und legt neue Entscheidungen als ADR an. Rückfragen an den Nutzer nur bei echten Blockern (z. B. Zugangsdaten); sonst begründet entscheiden und im ADR festhalten.

Dokumentation: ADRs unter docs/adr/NNN-titel.md (Kontext, Entscheidung, Alternativen, Konsequenzen, Status), TRDs unter docs/trd/NNN-titel.md (Anforderungen mit IDs, Akzeptanz, Nachweise), Tasks unter docs/tasks/ mit Status. Jede wesentliche Technologie-, Versions-, DSL-, Sicherheits- oder Betriebsentscheidung bekommt ein ADR.

Commits: Conventional Commits, Identität `Leon Nonnast <leonnonnast@outlook.de>` (globale Git-Konfiguration, keine Overrides), CHANGELOG je Änderung.

## Definition of Done und Arbeitsweise

Kleine prüfbare Feature-Branches/PRs, nachvollziehbare Commits. G01 Architektur/Scope/ADR; G02 Verträge/Codegen/Fixtures/DSL; G03 Format/Lint/Typen/Build; G04 Sicherheit/Tenant/Auth/Lizenzen; G05 betroffene Tests; G06 aktuelle Dokumentation sind verpflichtend soweit betroffen. G07 blockiert Veröffentlichung: Staging-Smoke, Migration/Restore, Datenschutz, Freigabe und Rollback. Auth/SQL/KPI benötigen Review; Main schützen und CI-Gates einrichten. Main wird automatisch nach Railway deployt (ADR-003); daher nur grüne, geprüfte Stände auf main. Keine Secrets im Repo. Versionen 0.x bis zum öffentlichen 1.0.0.

DoD: stabile User-ID bei zwei Keys und parallelen Logins; fremde/reduzierte Scopes sicher; Live ohne Persistenz, Sync nur mit Consent und fenced Widerruf; deduplizierte Imports; korrekte Einheiten, gemeinsame Coverage, Version/Datenstand und Nullzustände; dynamische Definition ohne Go-Build samt Ablehnung ungültiger Ausdrücke und Rollback; sichere SSE-Reconnects/Tabs/Scope-Entzüge und River-Jobs; Export/Löschung; DE/EN, mobile/Desktop/Tastatur, WCAG 2.2 AA als Ziel; PWA nur mit öffentlichen statischen Offline-Assets; Single Binary und Railway nachgewiesen; relevante Gates grün.

README, ADRs, Changelog, Contracts, Betrieb und DE/EN-Handbuch im selben PR aktuell halten. Annahmen und Blocker offen dokumentieren. Keine Commits, Pushes oder Deployments als erfolgt melden, wenn nur Dateien vorbereitet wurden.

P3-T3-Implementierungsnachweis: [TASK-009](docs/tasks/009-auth-login.md), [ADR-018](docs/adr/018-auth-sitzungen.md). Server-Auth/Session/Scope implementiert; Kontoanker gemäß angenommenem ADR-008 unverändert. Kein Frontendformular oder Sync/SSE-Anschluss durch diesen Task.

P3-T4-Implementierungsnachweis: [TASK-010](docs/tasks/010-auth-oberflaeche.md), [ADR-011](docs/adr/011-qr-und-auth-browserpruefung.md). Browser-Anmeldung unter `/app/anmelden`, Anleitung im Hilfesheet; `/app/jetzt` bestätigt bis P4 ausschließlich die Verbindung. `make web-check` prüft auch QR und i18n-Verbotswörter; E2E nutzt eigenes HTTPS, echte Auth und disposable PostgreSQL mit Provider-Simulator.

P4-T1-Implementierungsnachweis: [TASK-011](docs/tasks/011-live-sse.md), [ADR-019](docs/adr/019-live-sse-koordinator.md). Bedarfsgesteuerte SSE-/Refresh-Routen mit Einzelpoller, gemeinsamem Budget, Event-Fencing und kontrolliertem Shutdown. Browser-Dashboard separat. R04 nutzt weiterhin den angenommenen Anlagen-UUID-Kontoanker nach ADR-008 (b+c).

P4-T3-Implementierungsnachweis: [TASK-013](docs/tasks/013-jetzt-dashboard.md), [ADR-021](docs/adr/021-jetzt-native-tageswerte.md). Jetzt-Dashboard mit sichtbarkeitsgebundenem SSE, Backend-Flusskategorien, nativen Tageswerten samt Qualität, S06-Detail-Sheet und kontogebundener Darstellung. Keine persistierten LIVE-Messwerte, neue Migration oder Abhängigkeit; P5 ersetzt die vorläufige native Intervallsumme.

P4-T4-Implementierungsnachweis: [TASK-014](docs/tasks/014-demo-hilfe-pwa.md), [ADR-022](docs/adr/022-oeffentliche-demo-offline.md). Öffentliche Jetzt-Demo `/beispiel`, Hilfe `/hilfe` und statische PWA-Positivliste. `make demo-data` erzeugt synthetisches JSON aus dem Simulator, in `generate-check` enthalten. Keine privaten API-/App-/SSE-/Exportantworten im Service-Worker-Cache, keine Demo-API-Aufrufe oder Cookies.

P5-T2-Implementierungsnachweis: [TASK-016](docs/tasks/016-kpi-engine-registry.md), [ADR-023](docs/adr/023-kpi-engine-registry.md). `internal/kpi` mit Schema-/CEL-/Einheiten-/DAG-Prüfung, gemeinsamer Intervall-Coverage, Integration und Kalendergrenzen; separate PostgreSQL-Registry mit unveränderlichen Generationen, atomarer Aktivierung/Rollback und Shell-CLI. Begrenzter ausführbarer Kern gemäß ADR-023; nicht implementierte Ausbau-Funktionen werden abgelehnt. Keine Freigabe evidenzpflichtiger Herkunftskennzahlen, kein API-/UI-Anschluss oder persistiertes LIVE-Bundle.

P5-T3-Implementierungsnachweis: [TASK-017](docs/tasks/017-kpi-katalog-api.md), [ADR-024](docs/adr/024-kpi-katalog-live-api.md). 28 eingebettete/importierbare DE/EN-Definitionen, Nacht-/Durchschnitts-/exakter Tarifkern, autorisierte LIVE-KPI-/Series-Routen für day/week/month/year und API-basierte Fazit-Sätze. Keine Migration/Dependency/Pflichtvariable; keine private LIVE-Persistenz. E09/B04 benötigen unverändert fachliche Evidenz; E10/Ersparnis/„gelohnt“ disabled. B06/B07 ohne belegte Voraussetzungen offen, Tarifverwaltung und Sync-DB-Adapter separat.


P6-T1-Implementierungsnachweis: [TASK-018](docs/tasks/018-verlauf.md), [ADR-025](docs/adr/025-verlauf-native-intervalle.md). Verlauf mit Zeitnavigation, nativen ECharts-Reihen/Tabellen, Backend-Karten/Erklärungen und seriellen Vergleichen; ECharts aus dem öffentlichen Vorabladen ausgeschlossen. Keine Migration/Dependency/Pflichtvariable, keine LIVE-Persistenz; Batterie-/Herkunftsevidenz bleibt unverändert offen.

P6-T2-Implementierungsnachweis: [TASK-019](docs/tasks/019-tarife-geld-einstellungen.md), [ADR-026](docs/adr/026-tarife-und-einstellungen.md). Zeitgültige kontogebundene Tarife (Migration 5, btree_gist), Namen/Präferenzen, Geldansicht und Monatskarte mit F6-Rücksprung. Keine neue Pflichtvariable, keine LIVE-Persistenz oder Ersparnisfreigabe. Export-/Löschoberfläche separat.


P6-T3-Implementierungsnachweis: [TASK-020](docs/tasks/020-startseite-vertiefung.md), [ADR-027](docs/adr/027-startseite-und-batteriebeobachtungen.md). Gespeicherte DOM-Kartenreihenfolge mit Ziehen/Knöpfen und Reset, aktueller Netzrichtungssatz, bedarfsgeladene Monats-Batteriebeobachtung mit Tageskalender und erweiterte Schwellen aus aktiven Definitionen. Kein Tagesfanout oder neue Pflichtvariable; B06/B07 und unbestätigter B04-Mittelwert bleiben gesperrt.


P7-T1-Teilnachweis R02/R04/R05, U37/U39: [ADR-013](docs/adr/013-sync-einwilligung.md), [TASK-021](docs/tasks/021-sync-einwilligung.md). Versionierte DE/EN-Consent-API, AES-256-GCM-Credentials/Rotations-CLI, Migration 6 und transaktionaler Widerruf mit Generation/DB-Fencing. Keine neue Pflichtvariable oder Provideränderung. S11/Angebot, Importworker und Fortschritt (U36/U38) bleiben separat; keine laufende Synchronisation behauptet.


P7-T2-Implementierungsnachweis R05/D06/U38/U39/U62: [TASK-022](docs/tasks/022-sync-importworker.md). River 0.51.2 im Server und `--worker-only`, Migration 7/River-Tabellen, native Tagesimporte mit Monatscursor, DB-Lease und atomarem Consent-/Watermark-Fencing. Gemeinsames niedrig priorisiertes Konto-Budget, Fehlerpausen, bestätigter Keywechsel, autorisierter Status und DB-/heute-Live-Datenquelle. Keine neue Pflichtvariable oder Oberfläche; S11/Fortschrittsdarstellung bleibt P7-T3. Review und G07 separat.


P7-T3-Implementierungsnachweis: [TASK-023](docs/tasks/023-aufbewahren-oberflaeche.md), [ADR-029](docs/adr/029-aufbewahren-oberflaeche.md). Kontogebundenes Angebot ab zweiter Anmeldung und 90-Tage-Ablehnung, S11 mit versionierten Angaben, Monatsfortschritt/Widerruf, Logout-Hinweis und bestätigter Keywechsel samt Ablaufband. Bedarfsgebundene Sync-Beobachtungen (O01@1, Kernel 3) und längere Batterie-Rückblicke. Keine Migration, Abhängigkeit oder neue Pflichtvariable; Review/G07 und externe 1.0.0-Blocker bleiben offen.


P8-T1: [Mehr, Export und Kontolöschung](docs/tasks/024-mehr-export-loeschen.md), [ADR-030](docs/adr/030-export-und-kontoloeschung.md). Tenant-/vollscopegebundener ZIP-Export mit CSV DE/EN/Maschinenformat und fünf Minuten Gültigkeit, zweistufige Kontolöschung mit Job-/Consent-Fencing, vollständigem Online-Löschen und anonymen Audit-Ereignissen. Migration 8; keine neue Pflichtvariable oder Abhängigkeit. Tatsächliche Backupfrist, Review und G07 bleiben offen.


Betriebsreife: [TASK-025](docs/tasks/025-betriebsreife.md), [ADR-031](docs/adr/031-betriebsreife-und-metriken.md). `/metrics` mit neuem Pflichtsecret METRICS_TOKEN in Produktion/Staging, globaler API-Schutz und Recovery, PROVIDER=sim außerhalb Produktion, --migrate-only und disposable Restore-/Container-Proben. Keine neue Migration/Dependency oder Railway-Änderung. Erststart-Login 429 service_starting statt EKD-Zuschreibung. Reale Retention/Staging/G07 separat.
