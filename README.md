# Energy Dashboard

Rein lesende Energieanalyse für private Anlagenbesitzer. Proprietär / Closed Source. Erster Provider: EKD AMPERE.IQ.

Stand 30.11.2026: P1 Foundation + Landing lokal implementiert und geprüft. Öffentliche DE/EN-Landingpage, SVG-Energiefluss, Light/Dark und reduzierte Bewegung; Rechtstexte enthalten Anbieterangaben und unterscheiden öffentlichen Seitenaufruf von angemeldeter Nutzung; Login-CTA und DE/EN-Anmeldeformular sind angeschlossen (P3-T4). Vollständiger V1-API-Contract mit Go-/TS-Typen und 501-Stubs; Provider-Schnittstelle mit separatem EKD-Adapter und deterministischem Simulator implementiert; serverseitige Anmeldung/Sitzungen mit PostgreSQL und verschlüsseltem LIVE-Speicher implementiert; Anlagenwahl und Jetzt-Dashboard mit bedarfsgesteuertem SSE, nativen Tageswerten und kontogebundenen Darstellungspräferenzen; LIVE-Kennzahlen mit versioniertem Katalog und nativen Tages-/Wochen-/Monats-/Jahresreihen; Sync-Importbackend mit separater Einwilligungsoberfläche, Monatsfortschritt und Widerruf. Dieser Arbeitsstand wurde hier nicht gepusht oder deployt; unabhängiges Review steht aus.

## Lokal starten

Voraussetzungen: Go **1.27.4** (automatischer Toolchain-Download bei aktiviertem GOTOOLCHAIN), Node **24.22.3 LTS**, npm, optional Docker für PostgreSQL/Containerprüfung. Exakte Versionen/Lizenzen: [ADR-005](docs/adr/005-toolchain-und-abhaengigkeiten.md).

```sh
cd web
npm ci
cd ..
make run
```

http://localhost:8080 liefert die Landingpage; `/app/anmelden` die Anmeldung, `/app/login` leitet dorthin weiter. Anmeldung benötigt HTTPS, Datenbank und SESSION_SECRET. Ohne DATABASE_URL ist `/healthz` 200 und `/readyz` absichtlich 503. Keine Env-Datei wird automatisch eingelesen. Für eine lokale DB DATABASE_URL in der aufrufenden Shell setzen; niemals die Produktivdatenbank für Tests verwenden. `.env.example` dokumentiert alle Variablen ohne Secrets. Secrets sind lokal nicht erforderlich.

Der Vite-Build schreibt `internal/webembed/dist`; diese Dateien werden in das Go-Binary eingebettet und nicht versioniert. Deshalb vor Go-Build/Tests auf frischem Checkout zuerst `npm ci` und `npm run build` in `web` ausführen. Optional `npm run dev` in `web` für Frontend-HMR; öffentliche Seiten benötigen keine API.

## Verifizierte Prüfungen

```sh
make api-tools                 # gesperrte API-Entwicklungswerkzeuge
make openapi-lint generate-check # Spec/Invarianten und bytegleiche Go-/TS-Generierung
make web-check                 # QR-Prüfung, npm ci, typecheck, lint, lint:i18n, Vitest, Build
make format-check vet lint test vuln
bash scripts/restore-test.sh    # Dump/Restore in frischer disposable PostgreSQL-18-DB
make postgres-test             # echte disposable PostgreSQL-18-DB, Race-Test
python3 scripts/licenses.py    # Lizenzen/Notices aktualisieren
make build
cd web
npx playwright install chromium
npm run test:e2e
cd ..
docker build -t energy-dashboard:p1 .
bash scripts/container-smoke.sh
```

Falls die lokale Docker-Konfiguration schreibgeschützt ist, funktionierte hier `DOCKER_CONFIG=/tmp/energy-docker-config docker build -t energy-dashboard:p1 .`. Details, Ergebnisse und verbleibende Freigaben: [P1-Nachweis](docs/tasks/002-p1-foundation-landing.md). `go test -race ./...` überspringt den echten DB-Test ausdrücklich, wenn TEST_DATABASE_URL fehlt. `make postgres-test` führt ihn aus. `make format` formatiert Go und Vue-Quellen. Go- und Web-Gates sind in GitHub Actions vorbereitet; kein erfolgreicher CI-Lauf wird vorgetäuscht.

P7-T1 ergänzt die serverseitige [Einwilligungs-/Verschlüsselungsgrundlage](docs/tasks/021-sync-einwilligung.md), Migration 6 und `server credentials rotate-master`. P7-T2 ergänzt den Importworker (TASK-022); S11 ist mit P7-T3 angeschlossen. LIVE bleibt Standard. Keine neue Pflichtvariable.

## Betrieb und Projektgrundlagen

- [Betrieb, Variablen, Railway, Rollback und Restore](docs/operations.md)
- [Systemstand](docs/system-infra.md), [Roadmap](docs/tasks/000-v1-roadmap.md), [Changelog](CHANGELOG.md)
- [AGENTS.md](AGENTS.md), [V1-Anforderungen](docs/trd/001-v1.md), [Architektur](docs/adr/001-v1-baseline.md)
- [Landingpage](docs/trd/002-landing-page.md), [Betriebsanforderungen](docs/trd/003-deployment-operations.md)
- [EKD-Vertrag und unveränderte Spec 0.64.6](contracts/providers/ekd/README.md), [synthetische Fixtures](tests/fixtures/ekd/README.md), [abgeschlossene Discovery mit offenen Blockern](docs/tasks/001-provider-discovery.md). Dokumentiert: 60 Requests/h pro Account; live nicht ausgereizt. Live-Befunde vom Orchestrator übernommen, hier kein neuer Providerzugriff.
- Verbindlich angenommen: [TRD-004 Nutzererlebnis](docs/trd/004-ux.md), [ADR-006 Laien zuerst](docs/adr/006-ux-laien-zuerst.md), [ADR-008 Anlagen-UUID-Kontoanker](docs/adr/008-kontoanker-anlagen-uuid.md) mit Option (b)+(c). Keine stabile Kunden-ID belegt; gespeicherte Daten benötigen Kontinuitätsnachweis.
- Vor öffentlichem 1.0.0 extern blockierend: EKD-Nutzungsbedingungen/Drittanbieter-Erlaubnis und EKD-Auskunft zur UUID bei Eigentümerwechsel. Technische Nachweise und G07 bleiben gemäß Roadmap zu erbringen.
- [ADR-009 Abrufbudget](docs/adr/009-ekd-abrufbudget.md): 50 eigene Abrufe/h je Kontoanker, gemeinsames Budget für Live/Verlauf/Sync und berechnete Backfill-Dauer. [P2-T3 Doku-/Gate-Nachweis](docs/tasks/005-kontoanker-abrufbudget.md); noch keine Implementierung.
- [Kurzanleitung DE/EN](docs/manual.md)

Hippocampus-Live-Verweise bleiben unresolved, solange der Dienst nicht verbunden ist. Drittanbieterhinweise unter `docs/licenses/`; keine Open-Source-Lizenz für den Anwendungscode.

Auth-Voraussetzung: [ADR-007 Threat Model](docs/adr/007-threat-model-auth.md), [Review und Nachweise](docs/tasks/004-threat-model.md). Interne V1-Grenze: kein Billing und keine Werbung; keine entsprechenden Nutzerversprechen.

## Produkt-API

[OpenAPI-Vertrag](api/openapi.yaml), [ADR-010](docs/adr/010-api-contract-codegen.md), [P2-T4-Nachweis](docs/tasks/006-api-contract.md). `make generate` erzeugt Go strict/chi-Servertypen und TypeScript-Typen. `make generate-check` generiert erneut, vergleicht byteweise und prüft Git-Diffs der Generatverzeichnisse. Vorher einmal `make api-tools` ausführen; Node gemäß ADR-005 verwenden. Der Go-Toolgraph ist separat gesperrt. Mit konfigurierter Auth sind Login, Logout, /me und die Anlagenliste angebunden. SSE/Refresh, native Zeitreihen, KPI-Katalog/-Auswertung und autorisierte Präferenzen sind ebenfalls angeschlossen (P4-T3/P5-T3). Weitere private Funktionen bleiben 501 hinter Sitzungs-/CSRF-/Scope-Prüfung; unbekannte/fremde Anlagen liefern 404. Ohne Auth-Konfiguration bleiben die inerten Contract-Stubs für lokale Foundation-Prüfungen verfügbar. Details und Nachweise: [TASK-009](docs/tasks/009-auth-login.md).

## Providerpakete

`internal/provider` enthält den Lesevertrag; `ekd.New(key)` und `sim.New(Config{...})` implementieren ihn. Kein automatischer Abruf und kein Serveranschluss. Aufrufende Dienste müssen Auth/Scope und das gemeinsame Abrufbudget vor jedem Versuch durchsetzen. Verhalten, sichere Live-Testausführung und lokale Nachweise: [ADR-016](docs/adr/016-provider-adapter-simulator.md), [TASK-007](docs/tasks/007-provider-adapter-simulator.md). Die öffentliche Demo `/beispiel` verwendet seit P4-T4 diesen Simulator.

Budget-/Cache-Paket (P3-T2): [ADR-017](docs/adr/017-budget-und-ram-cache.md), [TASK-008](docs/tasks/008-budget-cache.md). `make generate` erzeugt zusätzlich SQL-Abfragen mit sqlc 1.31.1; `make postgres-test` prüft Zählerkonkurrenz, 429-Wiederanlauf und Migrations-Rollback. Migration 2 legt Budgetmetadaten an und aktiviert zunächst eine Stunde Abrufpause. Noch kein Auth-/SSE-/Provideranschluss an öffentliche Routen.

Server-Auth P3-T3: [ADR-018](docs/adr/018-auth-sitzungen.md), [TASK-009](docs/tasks/009-auth-login.md). Migration 3, SESSION_SECRET als stabiler externer Verifier-Schlüssel, PUBLIC_BASE_URL mit HTTPS und verifizierte TRUSTED_PROXY_CIDRS bei TLS-Terminierung. LIVE-Prozessspeicher ist unabhängig vom SYNC-Master-Key; Neustart verlangt Neuanmeldung. Das Browserformular ist durch P3-T4 angeschlossen.


P3-T4: [Browser-Anmeldung und lokale Nachweise](docs/tasks/010-auth-oberflaeche.md), [ADR-011 QR/Browserprüfung](docs/adr/011-qr-und-auth-browserpruefung.md). E2E startet einen separaten TLS-Testserver samt disposable Docker-PostgreSQL und vorhandenem Provider-Simulator: nach `make build` → `cd web && npm run test:e2e`. Kein Live-Key oder laufender Produktserver erforderlich. Standardanmeldung nur Feld und Knopf; Anleitung/QR/Verarbeitung hinter „?“. Der Beispiel-Link führt seit P4-T4 zur nutzbaren Beispielansicht. `npm run lint:i18n` prüft vollständige DE/EN-Pfade und TRD-004 §7.2; eng begrenzte Ausnahmen gelten für den belegten App-Menütext und rechtlich benannte Cookies/Sitzungsdaten.

P4-T1: [Live-SSE und Refresh](docs/tasks/011-live-sse.md), [ADR-019](docs/adr/019-live-sse-koordinator.md). Mit Auth-Konfiguration liefern GET `/v1/installations/{id}/live/events` und POST `/v1/installations/{id}/live/refresh` Live-Beobachtungen über den gemeinsamen Konto-/Anlagen-Poller und das bestehende Budget. Abrufzeit statt erfundener Messzeit; fehlende Werte null und nur eindeutig belegbare Flusszuordnungen. Heartbeat 20 s, Ende bei Logout/Entzug, keine persistierten Energiedaten. Die Browseransicht zeigt weiterhin ausschließlich die Verbindung; kein Dashboard durch diesen Task.

App-Bausteine für Folgeseiten: [ADR-020](docs/adr/020-app-bausteine.md), [TASK-012](docs/tasks/012-app-bausteine.md). `make web-check` prüft zusätzlich Farbkontraste und Token-Drift; `/app/_bausteine` existiert nur in Entwicklung und explizitem Testbuild.

P4-T3: [Jetzt-Dashboard und Nachweise](docs/tasks/013-jetzt-dashboard.md), [ADR-021](docs/adr/021-jetzt-native-tageswerte.md). Live-Satz, Energiefluss und Tageszusammenfassung mit ehrlichem Abrufalter, Details als Sheet, Batterie/Geräte nur mit Daten und gespeicherter Darstellung. Keine Monats-/Geld-/Sync-Funktionen.

P4-T4: Öffentliche [Demo und Hilfe](docs/tasks/014-demo-hilfe-pwa.md) unter `/beispiel` und `/hilfe`, ohne Anmeldung oder Produkt-API-Abrufe. `make demo-data` erzeugt den synthetischen Tag mit Lücke und den Nachtzustand reproduzierbar; in `make generate-check` enthalten. Ein eigener Service Worker speichert ausschließlich öffentliche Seiten und Build-Assets für Offline-Nutzung; private App-/API-/Exportantworten sind ausgeschlossen. [ADR-022](docs/adr/022-oeffentliche-demo-offline.md).

KPI-Definitionsvertrag (P5-T1): [ADR-012](docs/adr/012-kpi-dsl.md), [Schema und synthetische DE/EN-Beispiele](contracts/kpi/README.md), [Spike-/Gate-Nachweis](docs/tasks/015-kpi-dsl-spike.md). DSL entschieden; produktive Engine, Registry-Migration und CLI folgen P5-T2.

## Versionierte Berechnungen

`internal/kpi` lädt YAML über das eingebettete [Schema](contracts/kpi/definition.schema.json), prüft CEL-Typen/Einheiten, gepinnte Abhängigkeiten und synthetische Testvektoren und wertet unveränderliche Series-Bundles aus. Gemeinsame vollständige Intervalle bestimmen Summen, Quoten und Coverage. Expliziter Zeitraum, IANA-Zeitzone, Datenstand und Definitionshash gehören zum Ergebnis. Kein Provider-/DB-/HTTP-Zugriff innerhalb der Engine. Ausführbarer Funktionssatz, Grenzen und fachliche Sperren: [ADR-023](docs/adr/023-kpi-engine-registry.md).

Migration 4 speichert ausschließlich öffentliche Berechnungsdefinitionen und deren Aktivierungshistorie. Administration im vorhandenen Server-Binary über autorisierten Shell-Zugang: `server kpi import <dir> [--dry-run]`, `server kpi activate <id>@<version>`, `server kpi rollback <id>`, `server kpi list`. `DATABASE_URL` ist dafür erforderlich; kein HTTP-Editor. Die Befehle starten keinen Webserver. Betrieb/Manifest-Rollback: [Betriebsdoku](docs/operations.md#kpi-registry-p5-t2). [TASK-016](docs/tasks/016-kpi-engine-registry.md) enthält lokale Gates und den Nachweis einer Formeländerung ohne Go-Build. Katalog/API-Anschluss bleibt P5-T3.

P5-T3: [Katalog und API-Nachweise](docs/tasks/017-kpi-katalog-api.md), [ADR-024](docs/adr/024-kpi-katalog-live-api.md). 28 eingebettete/importierbare DE/EN-Definitionen; KPI-/Series-Routen werten explizite LIVE-Anfragen über Budget/Cache und die Engine aus. Tag/Woche/Monat/Jahr, Fazit aus API-Werten, Version/Hash und rationale Tarifrechnung. Ohne autorisierten Tarifbestand bleiben Eurobeträge unbekannt; unbestätigte Messgrenzen bleiben gesperrt. Keine neue Migration oder Pflichtvariable. Details zur initialen Registry und vollständigen eigenen Manifest-Aktivierung: Betriebsdoku.


P6-T1: [Verlauf und Nachweise](docs/tasks/018-verlauf.md), [ADR-025](docs/adr/025-verlauf-native-intervalle.md). `/app/verlauf` mit Zeitnavigation, nativen Diagrammen/Tabellen, Backend-Erklärungen und seriellen Vergleichen. ECharts bleibt ausschließlich im Verlauf; keine neue Pflichtvariable oder private LIVE-Persistenz.

P6-T2: [Tarife, Geld und Einstellungen](docs/tasks/019-tarife-geld-einstellungen.md), [ADR-026](docs/adr/026-tarife-und-einstellungen.md). `/app/strompreise`, `/app/geld` und `/app/mehr`; zeitgültige Preise in Hundertstel-Cent, atomare Überlappungsprüfung und erhaltene Kontoeinstellungen. Migration 5 benötigt PostgreSQL `btree_gist` (Installation durch DB-Rolle oder vorab durch Betrieb). Keine neue Pflichtvariable; keine Ersparnis-/Amortisationsfreigabe.


P6-T3-Implementierungsnachweis: [TASK-020](docs/tasks/020-startseite-vertiefung.md), [ADR-027](docs/adr/027-startseite-und-batteriebeobachtungen.md). Gespeicherte DOM-Kartenreihenfolge mit Ziehen/Knöpfen und Reset, aktueller Netzrichtungssatz, bedarfsgeladene Monats-Batteriebeobachtung mit Tageskalender und erweiterte Schwellen aus aktiven Definitionen. Kein Tagesfanout oder neue Pflichtvariable; B06/B07 und unbestätigter B04-Mittelwert bleiben gesperrt.


P7-T2-Implementierungsnachweis R05/D06/U38/U39/U62: [TASK-022](docs/tasks/022-sync-importworker.md). River 0.51.2 im Server und `--worker-only`, Migration 7/River-Tabellen, native Tagesimporte mit Monatscursor, DB-Lease und atomarem Consent-/Watermark-Fencing. Gemeinsames niedrig priorisiertes Konto-Budget, Fehlerpausen, bestätigter Keywechsel, autorisierter Status und DB-/heute-Live-Datenquelle. Keine neue Pflichtvariable oder Oberfläche; S11/Fortschrittsdarstellung bleibt P7-T3. Review und G07 separat.


P7-T3-Implementierungsnachweis: [TASK-023](docs/tasks/023-aufbewahren-oberflaeche.md), [ADR-029](docs/adr/029-aufbewahren-oberflaeche.md). Kontogebundenes Angebot ab zweiter Anmeldung und 90-Tage-Ablehnung, S11 mit versionierten Angaben, Monatsfortschritt/Widerruf, Logout-Hinweis und bestätigter Keywechsel samt Ablaufband. Bedarfsgebundene Sync-Beobachtungen (O01@1, Kernel 3) und längere Batterie-Rückblicke. Keine Migration, Abhängigkeit oder neue Pflichtvariable; Review/G07 und externe 1.0.0-Blocker bleiben offen.


P8-T1: [Mehr, Export und Kontolöschung](docs/tasks/024-mehr-export-loeschen.md), [ADR-030](docs/adr/030-export-und-kontoloeschung.md). Tenant-/vollscopegebundener ZIP-Export mit CSV DE/EN/Maschinenformat und fünf Minuten Gültigkeit, zweistufige Kontolöschung mit Job-/Consent-Fencing, vollständigem Online-Löschen und anonymen Audit-Ereignissen. Migration 8; keine neue Pflichtvariable oder Abhängigkeit. Tatsächliche Backupfrist, Review und G07 bleiben offen.

Betriebsreife: [TASK-025](docs/tasks/025-betriebsreife.md), [ADR-031](docs/adr/031-betriebsreife-und-metriken.md). `/metrics` verlangt METRICS_TOKEN (neu erforderlich in Produktion/Staging); PROVIDER=sim ausschließlich außerhalb Produktion. `server --migrate-only` startet keine Worker/Providerzugriffe. Staging-/Restore-/Rotationsabläufe und unbelegte Backupfristen in [operations.md](docs/operations.md).
