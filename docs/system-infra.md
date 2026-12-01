---
live_file: "unresolved: Hippocampus nicht verbunden; Live-Datensatz noch anzulegen"
---

# Systeminfrastruktur

Stand: 30.11.2026. Repository https://github.com/LeonNonnast/ekd_board.

## Provisioniert (30.11.2026, nachgewiesen)

- Railway-Projekt `ekd-board` (ID 5fdd4be5-f085-49c1-9e10-3a0f4a47d812), Environment `production`, Service `web` aus `LeonNonnast/ekd_board@main`, Auto-Deploy, Zielport 8080.
- Domains: `web-production-293d14a5.up.railway.app`; `energy-dashboard.nonnast.dev` (CNAME `bbmlxay0.up.railway.app`, TXT `_railway-verify.energy-dashboard`; DNS vom Nutzer gesetzt).
- Datenbank `ekd_board` mit Rolle `ekd_board` (ohne Superuser-Rechte) im gemeinsamen Postgres 18 (Projekt `databases`, Service `postgres`), Zugriff über TCP-Proxy mit TLS; Login getestet. `DATABASE_URL` nur als Railway-Variable am Service `web`.
- Details und Begründung: [ADR-003](adr/003-railway-shared-postgres.md), Anforderungen: [TRD-003](trd/003-deployment-operations.md).

Zielarchitektur: Vue SPA → Go REST/Auth/Analytics → generische KPI-Engine und EKD-Provider; PostgreSQL für tenantgebundene Persistenz und River; Worker im Go-Prozess. Versionierte YAML-Definitionen, verschlüsselte Sync-Credentials. Maßgebliche Entscheidung: [ADR-001](adr/001-v1-baseline.md); Anforderungen: [TRD-001](trd/001-v1.md).

In P1 lokal nachgewiesene Auslieferung: eingebettete Vue-Assets im Go Single Binary, Multi-stage Docker ohne Runtime-Node, non-root mit CA/tzdata; Railway-Konfiguration für die eigene Datenbank vorbereitet. Go 1.27.4, Node 24.22.3 LTS; konkrete Versionen/Lizenzen in ADR-005. Umgebungen/Region/Versionen/Kosten/Retention/Backup/Restore/Secrets-Rotation/Proxyparameter offen. LIVE persistiert keine Energie-/Keydaten; SYNC erst nach Consent.

Deployment-Nachweise je Phase: versioniertes Artefakt in Nichtproduktion, Health/Logs/Persistenz, Migration, Wiederherstellung, Rollback und Übergabe nachweisen. Noch kein Deployment-Goal angelegt; Produktivsetzung benötigt separate Freigabe. Lokale P1-Build-/Test-/Container-Nachweise liegen vor; Railway-Deploy, GitHub-CI, Branchschutz, Staging/Restore und G07 sind weiterhin offen.

Änderungsprotokoll: 30.11.2026 – initialer dokumentierter Ist-Stand; Querverweise manuell zu prüfen. Nächste Evidenz: [TASK-001](tasks/001-provider-discovery.md).

P1: öffentliche DE/EN-Landingpage, Login-Platzhalter, Rechtstextentwürfe; Health/Ready, Env-Validierung, goose-Migrationen mit Advisory-Lock, strukturierte Logs und Securityheader implementiert. Keine Auth-/Tenant-/Provider-/Syncdaten. Lokale Verifikation und Grenzen: [P1-Task](tasks/002-p1-foundation-landing.md). Betriebsabläufe: [operations.md](operations.md). In dieser Session keine Railway-Änderungen, keine Secrets gesetzt und kein Push/Deploy. Commit-Erstellung durch schreibgeschütztes `.git` blockiert.

## P2-T4 Produktvertrag (30.11.2026)

20 V1-Operationen in `api/openapi.yaml`, OpenAPI 3.0.3, Go strict/chi und TS generiert. HTTP-Routen als 501-Stubs angebunden; keine Auth-/Provider-/Datenfunktionen. CI um Spec-Lint, Vertragsinvarianten und diff-freie Generierung ergänzt. Toolchain und ergänzender CSRF-Header: [ADR-010](adr/010-api-contract-codegen.md). Lokale Nachweise und Reviewgrenzen: [TASK-006](tasks/006-api-contract.md).

Provider-Lesepakete: `internal/provider`, EKD-Adapter und deterministischer Simulator gemäß [ADR-016](adr/016-provider-adapter-simulator.md), [TASK-007](tasks/007-provider-adapter-simulator.md). Noch kein HTTP-Routenanschluss, keine Credentials-/Messdatenpersistenz und keine Budget-/Auth-Implementierung durch diese Pakete.

P3-T2: `internal/budget` und `internal/provider/cached` implementieren den atomaren Kontozähler, Fingerprint-Vorauflösung, persistente 429-Pause und berechtigungsgebundenen RAM-Cache. Migration 2 und sqlc 1.31.1 aktiv; keine Routen-/Deploymentänderung. Integration und Grenzen: [ADR-017](adr/017-budget-und-ram-cache.md), [TASK-008](tasks/008-budget-cache.md).

## P3-T3 Anmeldung (30.11.2026)

Serverseitige Anmeldung/Logout, /me und Anlagenliste sind bei konfiguriertem HTTPS/Auth-Secret angeschlossen. Migration 3, stabile Kontoanker unter Advisory-Locks, getrennte Kontinuitätsfreigabe, Scope-/CSRF-Guards, Sessionrotation und verschlüsselter flüchtiger LIVE-Key. Kein Frontendformular, Sync oder SSE-Koordinator durch diesen Task. Proxy-Netze vor Betrieb verifizieren; eine Replik. [ADR-018](adr/018-auth-sitzungen.md), [TASK-009](tasks/009-auth-login.md). Kein Commit/Push/Deployment in dieser Änderung.

## P3-T4 Browser-Anmeldung (30.11.2026)

Landing-CTA, Anmeldung mit Hilfesheet/öffentlichem QR, Anlagenwahl und Ankunft ohne Messwerte. Keine DB-Migration oder Produktionskonfiguration geändert. Browser nutzt den generierten TS-Vertrag mit TanStack Query ausschließlich für Antwortdaten. `cmd/authe2e` ist nur mit Build-Tag `e2e` baubar; lokale Tests starten eigenes TLS und eine disposable PostgreSQL-Instanz mit Provider-Simulator. [ADR-011](adr/011-qr-und-auth-browserpruefung.md), [TASK-010](tasks/010-auth-oberflaeche.md). Kein Commit/Push/Deployment.

## P4-T1 Live-Server (30.11.2026)

SSE und manueller Refresh hinter Auth angeschlossen; ein bedarfsgesteuerter Poller je Konto/Anlage, RAM-Cache und PostgreSQL-Budget, Heartbeats und Event-Fencing. Keine neue Migration/Dependency. Eine Replik bleibt verbindlich. Keine neue sichtbare Browserseite und kein Deployment. [ADR-019](adr/019-live-sse-koordinator.md), [TASK-011](tasks/011-live-sse.md).

## P4-T2 App-Bausteine (30.11.2026)

Wiederverwendbare lokale Vue-Komponenten, Themes und Kontrastprüfung, Storyboard ausschließlich DEV/test. Keine Änderung der privaten API oder der Datenhaltung. [ADR-020](adr/020-app-bausteine.md), [TASK-012](tasks/012-app-bausteine.md).

P4-T3-Implementierungsnachweis: [TASK-013](tasks/013-jetzt-dashboard.md), [ADR-021](adr/021-jetzt-native-tageswerte.md). Jetzt/S06 mit sichtbarkeitsgebundenem SSE, nativen Tagesreihen und Qualität, Flussliste, Abrufalter, Batterie/Geräten sowie kontogebundener Darstellung. Keine neue Migration oder Abhängigkeit; keine persistierten LIVE-Messwerte. Lokale Nachweise und verbleibende Freigaben stehen im Task.

P4-T4 ergänzt `/beispiel`, `/hilfe`, Manifest und einen eigenen öffentlichen Service Worker gemäß [ADR-022](adr/022-oeffentliche-demo-offline.md). Demo-Daten entstehen offline aus dem Simulator (`make demo-data`). Kein Schemawechsel oder zusätzliche Laufzeitabhängigkeit. Nachweise: [TASK-014](tasks/014-demo-hilfe-pwa.md).

## Proxy-Vertrauen in Produktion (30.11.2026)

Railway terminiert TLS an der Edge und verbindet aus `100.64.0.0/10` zum Container. Ohne vertrauenswürdigen Peer lehnte der Server Anmeldungen als `csrf_rejected` ab. Gesetzt: Railway-Variable `TRUSTED_PROXY_CIDRS=100.64.0.0/10` (Service `web`, kein Secret). Begründung: Die Edge überschreibt `X-Forwarded-*` je Anfrage; im Projekt `ekd-board` läuft nur `web`, ohne TCP-Proxy, sodass außer der Edge keine anderen Peers aus diesem Netz den Dienst erreichen. Railway veröffentlicht den Bereich nicht als stabilen Vertrag; bei Änderung schlägt die Anmeldung kontrolliert mit 403 fehl (kein Sicherheitsverlust). Prüfen beim Hinzufügen weiterer Services oder TCP-Proxys im Projekt. Smoke-Test: POST `/v1/auth/login` mit ungültigem Key liefert keinen `csrf_rejected` mehr.

KPI-Berechnung P5-T2: `internal/kpi` ist isoliert und I/O-frei; `internal/kpiregistry` hält globale öffentliche Definitionen und vollständige Aktivierungsmanifeste. Migration 4 und Shell-CLI im Server-Binary, ohne neue Variable oder HTTP-Route. [ADR-023](adr/023-kpi-engine-registry.md), [TASK-016](tasks/016-kpi-engine-registry.md). Noch kein Austausch der vorläufigen P4-Tagesauswertung.

P5-T3 lokal: eingebetteter Startkatalog und LIVE-Analytics über bestehende Auth/Budget/RAM-Cache-Pfade. Registry-Snapshots wählen Berechnungen; private Energiedaten bleiben im LIVE-Prozessspeicher. Keine Migration, neue Pflichtvariable oder Railway-Änderung. [ADR-024](adr/024-kpi-katalog-live-api.md), [TASK-017](tasks/017-kpi-katalog-api.md).


P6-T1 lokal: `/app/verlauf` nutzt die vorhandene LIVE-KPI-/Series-API, ohne neuen Serverhandler, Migration oder Pflichtvariable. ECharts im separaten, vom PWA-Precache ausgeschlossenen History-Chunk. [ADR-025](adr/025-verlauf-native-intervalle.md), [TASK-018](tasks/018-verlauf.md).

P6-T2: Migration 5 (Tariftabelle mit `btree_gist`-Exclusion-Constraint); bestehende Kontopräferenzen/Anlageneinstellungen an REST/UI angeschlossen. Neue Seiten Geld, Strompreise und Mehr; genaue Tarifbeträge aus vorhandenem KPI-Kern. Keine neue Pflichtvariable oder private LIVE-Persistenz. Lokale Nachweise: [TASK-019](tasks/019-tarife-geld-einstellungen.md).


P6-T3-Teilnachweis U22/U23/U29/U31/U49/U62: [TASK-020](tasks/020-startseite-vertiefung.md), [ADR-027](adr/027-startseite-und-batteriebeobachtungen.md). Kontogebundene Reihenfolge mit Ziehen/Knöpfen und Reset, Backend-Netzrichtung, Monats-Batteriebeobachtung ohne Tagesfanout sowie erweiterte Schwellen aus Definitionsvorgaben. B06/B07 bleiben fachlich gesperrt; kein P7-Muster-/Aufbewahren-Angebot.


P7-T1-Teilnachweis R02/R04/R05, U37/U39: [ADR-013](adr/013-sync-einwilligung.md), [TASK-021](tasks/021-sync-einwilligung.md). Versionierte DE/EN-Consent-API, AES-256-GCM-Credentials/Rotations-CLI, Migration 6 und transaktionaler Widerruf mit Generation/DB-Fencing. Keine neue Pflichtvariable oder Provideränderung. S11/Angebot, Importworker und Fortschritt (U36/U38) bleiben separat; keine laufende Synchronisation behauptet.


P7-T2-Implementierungsnachweis R05/D06/U38/U39/U62: [TASK-022](tasks/022-sync-importworker.md). River 0.51.2 im Server und `--worker-only`, Migration 7/River-Tabellen, native Tagesimporte mit Monatscursor, DB-Lease und atomarem Consent-/Watermark-Fencing. Gemeinsames niedrig priorisiertes Konto-Budget, Fehlerpausen, bestätigter Keywechsel, autorisierter Status und DB-/heute-Live-Datenquelle. Keine neue Pflichtvariable oder Oberfläche; S11/Fortschrittsdarstellung bleibt P7-T3. Review und G07 separat.


P7-T3-Implementierungsnachweis: [TASK-023](../docs/tasks/023-aufbewahren-oberflaeche.md), [ADR-029](../docs/adr/029-aufbewahren-oberflaeche.md). Kontogebundenes Angebot ab zweiter Anmeldung und 90-Tage-Ablehnung, S11 mit versionierten Angaben, Monatsfortschritt/Widerruf, Logout-Hinweis und bestätigter Keywechsel samt Ablaufband. Bedarfsgebundene Sync-Beobachtungen (O01@1, Kernel 3) und längere Batterie-Rückblicke. Keine Migration, Abhängigkeit oder neue Pflichtvariable; Review/G07 und externe 1.0.0-Blocker bleiben offen.


P8-T1: [Mehr, Export und Kontolöschung](tasks/024-mehr-export-loeschen.md), [ADR-030](adr/030-export-und-kontoloeschung.md). Tenant-/vollscopegebundener ZIP-Export mit CSV DE/EN/Maschinenformat und fünf Minuten Gültigkeit, zweistufige Kontolöschung mit Job-/Consent-Fencing, vollständigem Online-Löschen und anonymen Audit-Ereignissen. Migration 8; keine neue Pflichtvariable oder Abhängigkeit. Tatsächliche Backupfrist, Review und G07 bleiben offen.


## Betriebsreife (01.12.2026)

[TASK-025](tasks/025-betriebsreife.md), [ADR-031](adr/031-betriebsreife-und-metriken.md): geschütztes `/metrics`, API-Limit/Recovery, `--migrate-only`, Restoreprobe und erweiterter Container-Smoke. Neues Pflichtsecret METRICS_TOKEN für Produktion/Staging; PROVIDER standardmäßig ekd, Produktion verweigert sim. APP_ENV=staging mit sim und eigener DB/Rolle im gemeinsamen Postgres vorbereitet, nicht provisioniert. Docker-Build nimmt nun auch eingebetteten KPI-Katalog und Schema auf. Keine zusätzliche Infrastruktur, Migration oder Dependency. Railway-/GitHub-/Backupretention-/G07-Nachweise bleiben separat; keine Railway-Variablen geändert.
