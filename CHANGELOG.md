---
live_file: "unresolved: Hippocampus nicht verbunden; Live-Datensatz noch anzulegen"
---

# Changelog

## 01.12.2026 – P8-T2 Betriebsreife

- Container-Smoke verwendet `grep` statt `rg`; keine Ripgrep-Abhängigkeit auf Host oder CI-Runner.
- Geschützte Prometheus-Metriken ohne private Labels; METRICS_TOKEN neu verpflichtend in Produktion/Staging. API-Limit, Größenlimit und Panic-Recovery mit Request-ID.
- Simulator-Staging per PROVIDER=sim, produktive Sperre des Simulators; Migrations-CLI, PostgreSQL-18-Restoreprobe und Login-/SSE-/Metrik-Container-Smoke. Docker baut eingebetteten KPI-Katalog samt Schema mit.
- Erststartschutz erhält eigenen Fehlercode service_starting und DE/EN-Countdown; Contract/Generat aktualisiert. Betrieb/Retention/Rotation/Rollback dokumentiert, tatsächliche Railway-Nachweise bleiben offen.

## 01.12.2026 – P8-T1 Mehr, Export und Löschen

- „Meine Daten“ unter Mehr mit ZIP-Vorbereitung, kurz gültigem Download und zweistufiger Kontolöschung; DE/EN, mobile Bottom-Sheets und Abschlussmeldung.
- Vollscope-/tenantgebundener Export mit lokalisierten und maschinenlesbaren CSV, Consent-Historie, nativen Messwerten, Definitionsstand und LIESMICH; keine Credentials.
- Migration 8 sichert Budgetlöschung gegen verspätete Antworten und entfernt Audit-Kontobezüge. Transaktionaler Jobabbruch, Consent-/Commit-Fencing, Sitzungs-/Cachebereinigung und Abbruch laufenden Provider-I/O.
- Generisches Tenant-Löschinventar, Cross-Tenant-/Archivtests und Playwright/axe. Keine neue Dependency oder Pflichtvariable; tatsächliche Backupfrist und G07 bleiben offen. ADR-030/TASK-024.

## 01.12.2026 – P7-T3 Freiwilliges Aufbewahren

- Kontogebundenes Angebot ab zweiter Anmeldung, Ablehnung für 90 Tage mit Serverzeit und Schutz vor veralteten Tabs; dauerhafter Einstieg unter Mehr und anlassbezogener Verlaufshinweis.
- S11 mit versionierten DE/EN-Angaben, gleichgewichtiger Wahl und nicht vorausgewählter Zustimmung; Monatsfortschritt, Planung, Pausenband und Beenden mit vorausgewählter Löschung. Abmelden erklärt das fortlaufende Aufbewahren.
- Mein Schlüssel mit belegtem Ablaufdatum, 14-Tage-Band und bestätigtem Wechsel aus laufender Sitzung; fremde Scopes liefern den vereinbarten Konflikttext.
- Beobachtetes Einspeisefenster O01@1 über generischen begrenzten DSL-Kern (Kernel 3), längere Batterie-Rückblicke nur bei aktivem Sync. Keine Wetter-/Zukunftsaussage oder Freigabe unbelegter Batterie-Kennzahlen.
- E2E mit echtem Worker/PostgreSQL/Simulator, mobile Screenshots/axe; keine Migration, neue Abhängigkeit oder neue Pflichtvariable. ADR-029/TASK-023; keine Betriebs- oder Deploymentfreigabe.

## 01.12.2026 – P7-T2 Historienimport

- River-Worker im Server und per `--worker-only`, Migration 7/River-Tabellen, Monatsbackfill und stündliche Tagesüberlappung mit DB-Leases und atomarem Consent-/Watermark-Fencing.
- Gemeinsames Konto-Budget mit niedriger Importpriorität, Fehlerpausen/Backoff, bestätigter Credential-Wechsel und autorisierter Monatsstatus mit beobachteter Restzeit.
- KPI-/Series-Datenquelle liest abgeschlossene Tage bei aktivem Sync aus PostgreSQL und heute live; Datenstand bleibt im Erklärfenster. River-MPL-Lizenz/Quellenhinweise ergänzt; keine neue Pflichtvariable oder Oberfläche. ADR-028/TASK-022.

## 01.12.2026 – P7-T1 Einwilligung und Schlüsselablage

- Versionierte DE/EN-Einwilligung mit vollständigem Textnachweis und Hash, getrennt von Anmeldung/Logout.
- Migration 6: AES-256-GCM-Credentials, native Energieintervalle/SoC, Consent-Generation und Importzustand; transaktionaler Widerruf mit sofortiger Credential-Löschung und Datenlöschung als Standard.
- DB-Fencing auch für konkurrierende Importe, verzögerter Löschpfad bei explizitem Behalten und atomare Master-Key-Rotations-CLI. Keine neue Pflichtvariable oder Dependency; S11/Importworker separat.

## 01.12.2026 – P6-T3 Startseite und Vertiefungen

- Karten ein-/ausblenden, mit Ziehen oder Knöpfen sortieren und zurücksetzen; Reihenfolge bleibt kontogebunden erhalten.
- Aktuelle Netzrichtung aus dem Backend; Batterie-Beobachtungen mit Monatsabruf, täglichem Füllstandsbereich und Kalender-/Text-/Tabellenansicht. Unbelegte Abend-/Sonnenuntergangsaussagen bleiben gesperrt.
- Batterie- und Nachtschwellen unter erweiterten Anlageneinstellungen, Vorgaben aus aktiven Definitionen und Reset. Keine Migration, Abhängigkeit oder neue Pflichtvariable.

## 30.11.2026 – P6-T2 Strompreise und Geld

- Kontogebundene zeitgültige Strompreise, Ganzzahl-Speicherung und PostgreSQL-Sperre gegen Überschneidungen; Anschluss an die exakte KPI-Rechnung.
- Geldseite mit Vergütung/Netzkosten, Preisaufschlüsselung, Monatsbalken und benannten Lücken; keine unbelegte Ersparnis. Jetzt-Karte mit Rücksprung nach dem Speichern.
- Anlagen umbenennen, Sprache/Darstellung und Hinweise im Konto erhalten, auch nach Abmelden; DE/EN-Handbuch und Datenschutz ergänzt.
- Migration 5 benötigt btree_gist; keine neue Pflichtvariable oder Go-/npm-Abhängigkeit.

## 30.11.2026 – P4-T4 Beispiel-Anlage und Hilfe

- Öffentliche Jetzt-Demo mit Simulator-JSON, Tag mit Lücke/Nacht und gemeinsamem Dashboard; reproduzierbar per `make demo-data`.
- Öffentliche Hilfe DE/EN mit druckbarer Anleitung, FAQ, Phishing-Hinweisen und Glossar; Links ab Landing und Anmeldung.
- Manifest und eigener Service Worker mit statischer öffentlicher Positivliste; private API-/App-/Exportantworten ausgeschlossen.

## 30.11.2026 – P4-T3 Jetzt-Dashboard

- feat: Jetzt mit backendbasiertem Live-Satz, Energiefluss und Liste, Detail-Sheet, Abrufalter und Aktualisieren; EventSource nur bei sichtbarem Online-Tab, Backoff und Sitzungsschutz.
- feat: native Tagesenergie mit Qualität/Intervall-Coverage, bedienbarer Tagesgrafik und Tabelle; Batterie und belegte Geräte mit Tagesenergie. Konto-Persistenz der einmaligen Erklärung, Darstellungs-Presets und Kartenauswahl.
- test: echte Auth/PostgreSQL/SSE im Simulator-E2E, mehrere Geräteprofile, Nacht/Lücken/Alter/Abrufpause/Offline, Sichtbarkeitszähler und ein gemeinsamer Upstream-Abruf für zwei Tabs. ADR-021/TASK-013 dokumentieren Entscheidungen und lokale Nachweise.

## Unreleased

- fix(verlauf): Wischgesten aus Diagramm, Zoom und Zeitabschnitt-Regler wechseln den Zeitraum nicht mehr. Native Touch-Regressionen auf iPhone 13 und Pixel 7 prüfen Reglerauswahl, unveränderte URL und weiterhin möglichen Seitenwechsel außerhalb des Diagramms.
- feat(verlauf): Zeitnavigation und Kalender, API-Fazit, native ECharts-Kurven/Balken mit Mustern und Lücken, Tastatur-/Touch-Auswahl und paginierte Tabellen; vorhandene Energie-/Batterie-/Gerätekarten mit Backend-Erklärungen und Detailzahlen.
- feat(verlauf): Vorzeitraum-/Vorjahresvergleich mit seriellen Abrufen und Lückenvorbehalt, begrenzte Suche nach verfügbarem Tag; ECharts ausschließlich im lazy History-Chunk und aus der Service-Worker-Vorablade-Liste ausgeschlossen. DE/EN, Simulator-E2E und Abbruch-/Scope-Fencing. ADR-025/TASK-018; keine Migration, neue Abhängigkeit oder Pflichtvariable.

- feat(kpi): eingebetteter DE/EN-Startkatalog mit 28 vektor-geprüften Definitionen, Nacht-/Durchschnitts-/Gerätebeobachtungen und rationaler zeitgültiger Tarifrechnung. E10/Ersparnis/„gelohnt“ gesperrt; ungeklärte Messgrenzen bleiben unverfügbar.
- feat(api): lokalisierte KPI-Definitionen, autorisierte LIVE-KPI-Auswertung und native Tages-/Wochen-/Monats-/Jahresreihen mit Version/Hash und backendbasiertem Fazit. Gemeinsames Budget/Cache, atomare Registry-Snapshots, Cross-Tenant-/Fixture-/DST-Tests; Dashboard formatiert API-Sätze ohne Formeln. ADR-024/TASK-017.
- test(i18n): bestehende DE/EN-Verbotsprüfung auf öffentliche YAML-Erklärtexte erweitert. Keine neue Migration, Pflichtvariable oder Railway-Änderung.

- feat(kpi): isolierte CEL-Engine mit striktem YAML/JSON-Schema, Einheiten-/DAG-Prüfung, gemeinsamer nativer Coverage, expliziter Integration, DST-Kalendergrenzen, Herkunftsmetadaten und Ressourcenlimits. Parser-/Auswertungs-Fuzztests und fachliche Grenzfälle.
- feat(kpi): Migration 4 für unveränderliche Definitionen und vollständige Registry-Generationen; atomare Aktivierung/Rollback und Shell-CLI im Server-Binary, ohne HTTP-Editor. Echte PostgreSQL-Tests einschließlich Formelwechsel ohne Go-Build und paralleler Snapshots. ADR-023/TASK-016; kein Katalog-/UI-Anschluss.
- build(kpi): geprüfte CEL-/Schema-/YAML-Pins und Lizenzinventur je Modulversion; Auth-sqlc auf die eigenen Migrationen begrenzt. Keine neue Pflichtvariable oder Railway-Änderung.

- docs(kpi): ADR-012 entscheidet begrenztes CEL mit Einheitenprüfung, Zeitreihen-/Qualitätsregeln, versionierten Schwellen und atomarer CLI-Registry. JSON-Schema und DE/EN-Beispiele E01/E09/B05; gemessener temporärer Spike archiviert und entfernt. E10/Ersparnis bleiben bis zur gesonderten Herkunftsbestätigung gesperrt; Engine/CLI folgen P5-T2.

- fix(landing): Hotfix der Live-Seite (32fa20b) zusammengeführt; Inhalte waren in P2-T2 bereits übernommen: Texte nach ADR-015, keine Status-/Preisversprechen, vollständige Rechtstexte, `/app/login` bis zur echten Anmeldung umgeleitet.
- feat: lokale App-Bausteine für Navigation, priorisierte Statusbänder, ehrliche Zahlen, Erklärfenster, Fehler, Ladezustände und Themes. DE/EN, Kontrast-/Tokenprüfung und Entwicklungs-/Test-Storyboard mit Komponenten-/Browserprüfungen; ADR-020/TASK-012. Keine neue Dependency oder öffentliche Funktion.

- fix: Live-Streams unterscheiden Widerruf, Shutdown und langsame Empfänger; keine falsche Abmeldung bei Deployment oder weiterhin freigegebener Anlage. Schlüsselbezogene Abruffehler bleiben sitzungsgebunden, Scope-Budgetpausen behalten retryAt, Poll-Abbruch meldet Nichtverfügbarkeit. SSE-Schreibdeadline unter Auth-Fencing auf 100 ms reduziert; Regressionen und ADR-019 ergänzt.

- feat: bedarfsgesteuerter Live-Poller je Konto/Anlage, autorisierte SSE-Snapshots/Updates/Status/20-s-Heartbeats und gebündelter Refresh mit bestehendem Budget/Cache; unmittelbarer Logout, Scope-/Event-Fencing, begrenzte Puffer und Shutdown. Ehrliche Watt-/Null-/Abrufzeit-Payloads sowie konservative serverseitige Flusskategorien. OpenAPI/Go/TS aktualisiert, Fake-Uhr-/Race-/PostgreSQL-TLS-Tests; ADR-019/TASK-011. Kein Browser-Dashboard oder Deployment.

- fix: Auth-Anfragefrist 25 s bei 30 s Server-Schreibtimeout; Login-Timeout beim bestätigten Keywechsel liefert 503 und erhält die bisherige Sitzung. Logout löscht Cookie und DB-Sitzung auch ohne LIVE-Prozessschlüssel; Regressionstests ergänzt.

- fix: Scope-Prüfung erhält LIVE-Sitzungen bei EKD-Ausfall und Budgetpause; Provider-I/O und Handler blockieren keine fremden Sitzungen mehr. Erneute Sitzungs-/Scope-Prüfung verhindert veraltete Updates, Keyfreigaben und private Ausgaben nach Logout/Rotation.

- Serverseitige EKD-Anmeldung ohne Registrierung, Kontoanker unter PostgreSQL-Advisory-Locks, Kontinuitätsschutz und isoliertes LIVE ohne Kontenzusammenführung.
- Migration 3/sqlc für Konten, Anlagen, Sitzungen, Verifier und leere Einstellungen; opaque sichere Cookies, CSRF-/Scope-/Login-Limits und Widerrufshooks.
- LIVE-Key mit AES-GCM nur im Prozessspeicher, TTL/Logout/Neustart; Simulator- und echte PostgreSQL-Sicherheitstests, Betriebsdokumentation. Keine UI-Freischaltung oder Deployment.

- feat: ADR-009-Abrufbudget mit atomaren PostgreSQL-Viertelstundenzählern, priorisierten Reserven, HMAC-Vorauflösung/Nachbuchung und persistenter 429-Pause; scopegebundener LRU-RAM-Cache mit Singleflight/ETag, Widerruf und Deep-Copy. Migration 2, sqlc 1.31.1 samt Drift-/Lizenzprüfung und Race-/PostgreSQL-Tests. ADR-017/TASK-008; noch kein Auth-/SSE-/Routenanschluss.

- feat: providerunabhängige Leseschnittstelle mit EKD-Adapter und deterministischem Simulator (sechs Profile), UTC-/DST-Intervallen, Null-/Qualitätszuständen, ETag und redigierten Fehlern; Fixture-/Fuzz-/Race-Tests und separat geschützter Live-Vertragstest. ADR-016 und TASK-007. Noch kein Anschluss an Serverrouten, Budget oder Auth.

- feat: vollständiger V1-OpenAPI-3.0.3-Vertrag mit 20 Operationen, typisierten SSE-Ereignissen, Qualitäts-/Coveragewerten, Konto-/Consent-/Export-Schemas und zentralen Fehlercodes; gepinnte Go-/TS-Codegenerierung, strikte 501-Stubs und API-Gates in CI. ADR-010 und CSRF-Header-Ergänzung, Lizenzinventur der Toolgraphs. Keine Auth-/Provider-Fachlogik.

- docs: angenommenen Anlagen-Kontoanker ADR-008 transaktional und mit Kontinuitätsschutz präzisiert; ADR-009 für Abrufbudget, Prioritäten, Scope-Prüfungen, Caches und Backfill-Rechnung ergänzt; AGENTS/TRD/Providervertrag abgeglichen, P2-T3-Nachweis dokumentiert. Keine Laufzeitänderung.

- fix: Energiefluss-Beschriftungen der Landingpage an die Überschrift angeglichen: „Sonne“ und „Batterie“ (DE), „Sun“ (EN).

- fix: Landing-Szenen und Positionierung DE/EN gemäß ADR-015, Titel/Meta und zugehörige TRDs angeglichen; Trackingfreiheitszusage aus Datenschutz entfernt und Textregressionstests ergänzt.

- fix: öffentliche DE/EN-Texte in Sie-Anrede ohne Kosten-/Werbeversprechen und Entwicklungsstatus; unfertige Funktionen/Anmelde-CTAs ausgeblendet, `/app/login` zeigt die Landingpage. Anbieter-/Datenschutzangaben ergänzt, mobile Abstände und Safe Areas vereinheitlicht; Browserprüfungen mit Screenshots für 360/768/1280 px, iPhone und Pixel.
- docs: ADR-007 mit Auth-Threat-Model, Maßnahmen/Testzuordnung, Sitzungsfristen, CSRF- und Kontinuitätsentscheidungen; Review-Checkliste TASK-004. Nutzerkorrekturen zu Smartphone, Info-Sheets und Dashboard-Presets in ADR/TRD übernommen. Noch keine Auth-Implementierung.


- fix: sechs rückwärts laufende Jahres-Fixture-Intervalle auf den synthetischen Jahresbeginn 2014/2015 korrigiert; alle EKD-Fixtures auf gültige und lückenlose Zeitintervalle geprüft.

- docs: EKD-Spec 0.64.6 byte-identisch verankert, Discovery-Befunde nach Quellen getrennt, 25 vollständig synthetisierte Antwort-Fixtures übernommen; keine neuen Live-Aufrufe.
- docs: angenommene UX-Leitlinien ADR-006/TRD-004 und Kontoanker ADR-008 Option (b)+(c), Agentenregeln/R01/R04/L02, Discovery-Abschluss mit externen Blockern und Roadmap P2–P9 konsolidiert; Provider-Validierung mit ADR-014 gepinnt.

- feat: P1 Go-Foundation mit validierter Env-Konfiguration, JSON-Logs, Securityheadern, Health/DB-Readiness, PostgreSQL-Migrationen unter Advisory-Lock und kontrolliertem Shutdown.
- feat: eingebettete Vue-SPA mit DE/EN-Landingpage, GSAP/ScrollTrigger-Energiefluss nur auf der Landingroute, Light/Dark, reduzierter Bewegung, Login-Platzhalter und markierten Rechtstextentwürfen.
- build: exakt gepinnte Go-/Web-Toolchain, Single-Binary-Docker-Build ohne Node zur Laufzeit, Railway-Konfiguration, Make-Gates, CI, PostgreSQL-/Browser-/Container-Tests und geprüfte Drittanbieterhinweise.
- docs: ADR-005, Betriebsdoku, lokaler Einstieg, DE/EN-Kurzanleitung und P1-Verifikationsnachweis. Kein Push/Deploy; Review/Commit/CI/Railway/G07 bleiben offen.

- docs: ADR-002 (Orchestrierung Claude/Codex), ADR-003 (Railway + gemeinsames Postgres), ADR-004 (Landingpage), TRD-002/003, V1-Roadmap; Railway-Service, Domain und Datenbank provisioniert.

- Initiale Projektregeln und verknüpfte Architektur-, Anforderungs-, Infrastruktur-, Feature- und Task-Dokumentation aus der freigegebenen V1-Planung vom 30.11.2026.
- Provider-Discovery und Release-Nachweise bleiben offen; lokale P1-Implementierungsnachweise siehe docs/tasks/002-p1-foundation-landing.md.

## 30.11.2026 – P3-T4 Anmeldung im Browser

- Landing-CTA „Anlage verbinden“, Kurz-FAQ und DE/EN-Anmeldung mit Passwort-Manager, Einfügen, Sichtbarkeitsschalter und Hilfesheet.
- Belegter App-Menüpfad, statischer öffentlicher Anmelde-QR ohne Laufzeitbibliothek, Verarbeitung/Phishing-Hinweis auf Wunsch.
- Direkte Ankunft bei einer Anlage, Auswahl bei mehreren; zentrale Fehlerübersetzung, Supportdetails, serverseitige Wartezeiten, Fortschritt und Abbruch.
- Schlüssel vor dem Request aus dem Feld entfernt; Login außerhalb der Query-/Mutation-Caches. Serverantworten in TanStack Query, keine Browserpersistenz.
- CI/`make web-check` mit Verbotswort-/Übersetzungs- und QR-Prüfung; HTTPS-E2E gegen Simulator mit echter Auth/PostgreSQL sowie axe und Geräte-Screenshots. ADR-011 und TASK-010 dokumentieren Grenzen/Nachweise.
