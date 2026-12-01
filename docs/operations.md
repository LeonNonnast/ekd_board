# Betrieb

Stand 01.12.2026. Aktueller Betriebsumfang: Auth, Live/SSE, KPI, Sync, Export/Löschung und Betriebsmetriken. Grundlage ADR-003/005 und TRD-003 D01–D10. Lokale Nachweise stehen im [P1-Task](tasks/002-p1-foundation-landing.md). Kein Produktionsdeploy in diesem Auftrag.

## Konfiguration

| Variable | Lokal | Produktion |
|---|---|---|
| APP_ENV | development, test oder staging | production explizit in Dockerfile |
| METRICS_TOKEN | optional; leer liefert /metrics 401 | erforderlich, unabhängige Base64-32-Byte-Zufallsbytes |
| PROVIDER | ekd (Default), sim für synthetische Tests | ausschließlich ekd; sim verhindert Start |
| CREDENTIAL_MASTER_KEY_VERSION | positive 32-Bit-Zahl, Default 1 | aktuelle Verschlüsselungsversion |
| CREDENTIAL_NEXT_MASTER_KEY | nur Rotations-CLI | neues unabhängiges 32-Byte-Secret, danach entfernen |
| PORT | 8080 | Railway-Port, 1–65535 |
| DATABASE_URL | optional; ohne DB Readiness 503 | erforderlich, postgres(ql)://, sslmode=require oder verify-full |
| SESSION_SECRET | aktiviert Auth bei DB + HTTPS-Origin | erforderlich, Base64 von 32 Zufallsbytes; Credential-Verifier v1 |
| CREDENTIAL_MASTER_KEY | optional, für Sync benötigt | erforderlich, unabhängige Base64-32-Byte-Zufallsbytes |
| PUBLIC_BASE_URL | http://localhost:PORT | erforderlich, HTTPS-Origin ohne Userinfo, Pfad, Query oder Fragment |
| TRUSTED_PROXY_CIDRS | optional, leeres Feld vertraut keinem Forwarded-Header | verifizierte Netze des HTTPS-Ingress; keine pauschalen Netze |
| TEST_DATABASE_URL | ausschließlich disposable Test-DB | niemals am Produktivservice setzen |

Kein `.env`-Autoload, keine Secret-Defaults. Produktionssecrets außerhalb von Git durch Orchestrator in Railway erzeugen; nicht in Tickets, Logs oder CLI-Ausgaben kopieren. LIVE-Anmeldung ist serverseitig verfügbar; bei separater Einwilligung ist der Sync-Importworker angeschlossen; S11-Oberfläche ist angeschlossen. Der Start bricht bei ungültiger Konfiguration bzw. nicht erreichbarer konfigurierter DB ab. DB-Details werden nicht geloggt. DB-Verbindungsbudget: 5 pro Prozess; bei mehreren Instanzen Gesamtbudget beachten.

## Start und Migrationen

Go startet vor HTTP innerhalb von 60 Sekunden `goose.Up` mit eingebetteten SQL-Migrationen und PostgreSQL-Session-Advisory-Lock. Parallele Prozesse serialisieren die Migration. Version 1 erzeugt nur `application_meta`; dazu goose-Versionstabelle. Migration 2 ergänzt Budgetzähler, Kontosperren und Wiederanlauf-Schutz gemäß ADR-017; keine Keys oder Energiedaten. Bei gescheiterter Migration kein Listener; Railway startet gemäß ON_FAILURE erneut. Keine fremden/neueren Migrationen automatisch herunterstufen. Schreibrechte der Rolle nur für eigene Datenbank `ekd_board`, keine Rechte auf andere Projektdatenbanken. Schema-/SQL-Review vor Merge erforderlich.

`/healthz` prüft ausschließlich den Prozess; `/readyz` pingt die DB und verlangt exakt die erwartete Migrationsversion (Timeout 2 s). Readiness ist 503 bei fehlender/ausgefallener DB oder Versionskonflikt, ohne Fehlerdetails im HTTP-Body. Railway verwendet wie beauftragt Liveness `/healthz`. Monitoring muss zusätzlich `/readyz` auswerten. Kein Provider-Polling in P1.

SIGTERM/SIGINT beendet den Listener kontrolliert, stoppt HTTP und River parallel innerhalb von 8 s und schließt anschließend den DB-Pool. SSE-Koordinator wird vor HTTP-Shutdown geschlossen; laufendes Provider-I/O abgebrochen, Poller beendet. River ist seit P7-T2 angeschlossen. Server: Headerlimit 1 MiB, Header-Timeout 5 s, Read/Write 15/30 s, Idle 60 s. Endliche `/v1/`-Anfragen haben eine gemeinsame 25-s-Frist für alle Provider-/DB-Schritte, damit Fehlerantworten vor dem Schreibtimeout übertragen werden können. SSE verlässt gezielt die endliche Frist: Schreibdeadline 100 ms je Event (Review-Alternative zum sitzungsweisen Fencing; globale Auth-Sperre bleibt während der Ausgabe gehalten, bei stale plus Heartbeat-Status bis zu zwei Schreibfristen), Heartbeat alle 20 Sekunden.

## Docker und Railway

`docker build -t energy-dashboard:p1 .` baut Node → Vue-dist → Go Single Binary → Alpine non-root UID 10001. Node liegt ausschließlich im Builder, Runtime enthält CA-Zertifikate und IANA-tzdata sowie Drittanbieterhinweise. Keine Secrets als Buildargs. Build ignoriert `.env` und `.git`.

Bereits provisionierte Ziele laut ADR-003: Projekt `ekd-board`, production/web, Branch main, Port 8080, eigene DB/Rolle `ekd_board` im gemeinsamen PostgreSQL mit TLS über TCP-Proxy. Öffentliches Ziel: `energy-dashboard.nonnast.dev`. `railway.json` konfiguriert Dockerfile-Builder, `/healthz`, 90 s Health-Budget und fünf ON_FAILURE-Retries.

Vor einem vom Orchestrator ausgeführten Push: Diff/SQL/ADR reviewen, grüne CI verlangen, Produktionsvariablen vollständig setzen, Rechtstexte prüfen. GitHub-Branchschutz/Required Checks müssen im Repository eingerichtet sein. YAML allein verhindert keinen Direktpush; Railway-Autodeploy wartet nicht automatisch auf GitHub Actions. Ohne Branchschutz wäre ein ungeprüfter Main-Push sofort öffentlich. Nach Deploy `/healthz`, `/readyz`, Landing und `/app/login`, lokale Assets, TLS/Securityheader und JSON-Logs prüfen. D09/echter Railway-Deploy bleibt hier ungetestet.

## Rollback

Orchestrator redeployt die vorherige bekannte grüne Railway-Version (Artefakt/Commit festhalten). Vorher DB-Schema-Kompatibilität prüfen: der aktuelle Server erwartet genau Goose-Version 8 und verwaltet River-Migrationen separat, ein altes Binary kann bei neuerer DB Readiness verweigern. Migrationen nicht automatisch down ausführen. Bei inkompatiblen Änderungen Maintenance/Restore planen; kein automatisches Löschen von Daten. Anschließend Health/Ready und Smoke erneut prüfen. Railway-Rollback in diesem Auftrag nicht ausgeführt.

## Backup und Restore

Eigene DB `ekd_board` im gemeinsamen Service sichern, keine Vollcluster-Rücksicherung über fremde Projekte. Mit kompatiblem PostgreSQL-18-Client verschlüsselte `pg_dump --format=custom --no-owner --no-acl`-Backups in getrenntem Zugriffskontext; Verbindung und Zugangsdaten über Secret-Mechanismus, niemals im Repo. Backup vor jeder schemaändernden Veröffentlichung. Verantwortlicher, Zeitplan, Verschlüsselung, Aufbewahrung, EU-Region und Löschfristen sind vor G07 durch den Betreiber festzulegen; P1 erfindet keine Betriebszusagen.

Restore zuerst in eine **separate leere Testdatenbank** mit eigener Rolle: `pg_restore --no-owner --no-acl --single-transaction`; Herkunft, Integrität, Migrationstabelle, `application_meta` und Readiness mit Testservice prüfen. Niemals `--clean` gegen gemeinsamen Cluster oder fremde Datenbank. Erst nach dokumentierter Freigabe Datenbankumschaltung und kontrollierter Service-Neustart. RPO/RTO aus einem echten Restoreversuch messen; noch kein Produktions-Backup/Restore nachgewiesen.

## Schlüsselrotation und Logging

SESSION_SECRET ist ein stabiler Kontinuitäts-Verifier-Schlüssel: Wechsel verliert bisherige Verifierkontinuität und ist keine routinemäßige Rotation. LIVE-Prozessschlüssel sind flüchtig und wechseln bei Neustart. Persistierte SYNC-Credentials ausschließlich mit dem unten dokumentierten `credentials rotate-master` umschlüsseln. Master-Key und Version außerhalb der DB getrennt vom Backup sichern, nie ohne Wiederherstellungsplan überschreiben. METRICS_TOKEN unabhängig über Secret-Verwaltung austauschen, Dienst neu starten und Scraper umstellen; das alte Token wird sofort ungültig.

JSON-slog enthält Request-ID, HTTP-Methode und Dauer, keine Pfade, Querystrings, IP-Adressen, Bodies oder Cookies. Eingehende Request-IDs werden ersetzt. Reverse-Proxy-/Railway-Logs haben eigene Datenschutz-/Retentionseinstellungen, die vor Veröffentlichung zu prüfen sind. Keine Analytics-/Trackingdienste.

## Auth-Voraussetzung für P3

[ADR-007](adr/007-threat-model-auth.md) legt Auth-/Sitzungsschutz fest (angenommen vorbehaltlich Orchestrator-Review); Implementierung siehe ADR-018. Vor deren Betrieb sind Prozess-Credential-Speicher, externe versionierte Verschlüsselungs-/Verifier-Secrets, eine einzelne Serverreplik, vertrauenswürdige Proxygrenzen und die kanonische HTTPS-Origin zu prüfen. Sitzungen: 12 h Leerlauf, 7 Tage absolut; Prozessneustart verlangt erneute Anmeldung. Kein Web-Admin in V1; CLI mit Server-Zugang, `/metrics` separat per Env-Bearer-Token. Log-/Backupfristen und Railway-Vertrags-/Transferbedingungen mit der tatsächlichen Konfiguration abgleichen und Rechtstexte aktuell halten. [Review-/Gate-Nachweis TASK-004](tasks/004-threat-model.md).

## V1-API-Vertrag

Build-Voraussetzung für API-Gates: `make api-tools` installiert den separaten gesperrten npm-Toolgraph. `make openapi-lint generate-check` prüft eigene Spec und Generatreproduktion; die EKD-Fremdspec ist davon getrennt. `make generate` ist bei Vertragsänderungen auszuführen. P2-T4-Endpunkte liefern 501 (Transportfehler 400), no-store und Request-ID ohne interne Fehlertexte. Noch keine Sitzungs-/Provider-/Sync-Funktionen; kein zusätzlicher Betriebsdienst, keine Migration. Siehe ADR-010 und TASK-006. Vor Freigabe müssen P3-Guards samt Tenant-/CSRF-Negativtests die dokumentierten Security-Regeln tatsächlich durchsetzen.


## Abrufbudget ab Migration 2

`provider_budget` und `provider_budget_state` gemeinsam mit `provider_budget_guard` sichern; sie enthalten nur Konto-UUIDs, Zähler und Pausenzeiten. Readiness erwartet aktuell Version 8. Bei erstmaliger Migration gilt eine Stunde Abrufpause. Normale Neustarts behalten Budgets und 429-Pausen. Nach Verlust, veraltetem Restore oder manueller Bereinigung der Budgetdaten vor Start aller Server/Worker in der eigenen Datenbank setzen:

```sql
UPDATE provider_budget_guard
SET recovery_until = greatest(recovery_until, CURRENT_TIMESTAMP + interval '1 hour')
WHERE singleton = true;
```

Fehlt die Guard-Zeile, Abrufe gesperrt lassen und diese kontrolliert mit mindestens einer Stunde Pause wiederherstellen. Nach einem fehlgeschlagenen Schreiben einer 429-Sperre bleibt die Store-Instanz gesperrt. Vor ihrem Neustart die obige Wiederanlaufpause setzen. Counters/Sperren niemals bei laufendem Versand zurücksetzen. Rollback von Migration 2 entfernt Budgetmetadaten; vor Wiederinbetriebnahme erneut Migration und Wiederanlaufpause durchlaufen. Rollback auf P1-Binary benötigt Schemaabgleich, da dessen Readiness Version 1 erwartet. Der lokale Integrationstest prüft Down/Up in einem isolierten Testschema, kein Produktionsrestore.

Ein gemeinsamer `budget.Store`, `budget.Prelogin` und `cached.Cache` pro Serverprozess; `Store` nutzt den vorhandenen Pool. Vorauflösungs-Limiter und private Caches sind prozesslokal: weiterhin genau eine Serverreplik. Fingerprints und Cacheinhalte nicht loggen oder sichern. Konto-UUIDs ausschließlich aus dem autorisierten Resolver übernehmen. Vor jedem Vorauflösungsversuch `Prelogin.Reserve`, nach erfolgreicher Kontoauflösung `Reconcile` **vor weiteren Providerabrufen**; der Reserve-Aufruf muss tatsächlich vor dem Versuch erfolgen. Bei fehlgeschlagener Nachbuchung keinen Providerzugriff freigeben. Konto-Löschung muss `provider_budget_state` mitlöschen (Zähler per FK-Cascade).

Cache-Clients an Session/isolierten Kontext und Scope-Generation binden. `Authorize` bei jedem Zugriff prüft die aktuelle eigene Berechtigung; derselbe Kontext darf niemals unterschiedliche Credentials/Sitzungen ohne gemeinsame bestätigte Berechtigung vertreten. Bei Logout/Entzug/Keywechsel Autorisierung sperren und sämtliche betroffenen Clients widerrufen. Der spätere Live-Koordinator darf nur bei sichtbarer Nachfrage abrufen; dieses Paket erzeugt selbst keine Nachfrage/Poller. `Store.Status`/Reservierung liefern die verbleibende Wartezeit für den API-Countdown. Auth/SSE sind durch P4-T1, Worker durch P7-T2 angeschlossen.

## Auth ab Migration 3

Migration 3 ergänzt Konten/Anlagenanker, Credential-Verifier, Sitzungen, leere Präferenzen/Anlageneinstellungen und Audit-Ereignisse. Keine LIVE-Keys oder Messwerte in PostgreSQL. Historischer Stand dieses Abschnitts: Migration 3; aktuell Version 8. Rollback entfernt diese Metadaten unwiederbringlich und verlangt Wiederanmeldung; nur nach geprüftem Backup/Restore und passendem Binary durchführen. Budgettabellen bleiben beim einzelnen Down von 3 erhalten. Kontolöschung (P8) muss zusätzlich die zugehörigen Budgetzustände entfernen.

Genau eine Replik. `SESSION_SECRET` stabil außerhalb der DB halten und weder loggen noch ausgeben; Verlust/Wechsel sperrt Kontinuität bisheriger Verifier. Nicht mit dem SYNC-Master-Key gleichsetzen. LIVE verwendet einen bei jedem Start frisch erzeugten AES-GCM-Prozessschlüssel. Neustart beendet damit alle LIVE-Zugänge; DB-Sitzungen allein reichen nicht. Memory-Store und Hooks beim Shutdown schließen. Keine Heap-/Core-Dumps mit Kundendaten veröffentlichen.

Auth verlangt HTTPS an der kanonischen PUBLIC_BASE_URL. Railway terminiert TLS: vor Aktivierung die tatsächlichen Ingress-Peer-Netze prüfen und in TRUSTED_PROXY_CIDRS eng konfigurieren; sonst werden Forwarded-Header ignoriert und Anmeldeversuche ohne direktes TLS abgewiesen. Keine Annahme dokumentierter/überprüfter Railway-Netze in diesem Task. Origin muss exakt stimmen, unsafe Methoden brauchen zusätzlich X-CSRF-Protection: 1. Browser senden X-User-Activity: 1 nur bei bewussten Aktionen für die Idle-Verlängerung; reine Abfragen verlängern nicht. Cookie ist immer Secure, auch lokal; lokale Auth daher über explizites HTTPS testen. Öffentliche Landingpage bleibt ohne Secret/DB startbar.

Body-/Cookie-/Header-/IP-/Provider-Fehlerdaten nicht in Requestlogs aufnehmen. Login-Limits nur HMAC-IP-Buckets im Prozess. 429 liefert Retry-After und retryAfterSeconds; neue DB bleibt entsprechend Migration 2 zunächst eine Stunde für Providerabrufe gesperrt. Keine Nachfrage durch Hintergrundpolling erzeugen. P4 schließt Streams an Widerrufshooks an; Serverrouten für Energiedaten bleiben bis dahin 501 hinter Auth/Scope-Prüfung.

Lokale Nachweise, Grenzen und ausstehendes Review: [TASK-009](tasks/009-auth-login.md), [ADR-018](adr/018-auth-sitzungen.md). Keine Produktionskonfiguration in dieser Änderung geändert.

## Browser-Anmeldung P3-T4

Kanonischer Pfad `/app/anmelden`; `/app/login` ist ein SPA-Alias. Deep Links `/app/anlagen` und `/app/jetzt` prüfen Sitzungen erneut. Ohne gültigen Zugang zur Neuanmeldung mit neutralem Hinweis; keine private Offlineablage. QR statisch für `https://energy-dashboard.nonnast.dev/app/anmelden`, Domainänderungen erfordern Regeneration gemäß ADR-011. `make web-check` prüft seine Bytegleichheit. Der separate E2E-Server darf ausschließlich disposable Testdatenbanken verwenden und ist kein Deployment-Artefakt. Vor Browser-E2E `make build` ausführen; das Script baut den Testserver gegen die aktuellen eingebetteten Assets. Produktionsbetrieb benötigt weiterhin den HTTPS-/Proxy-Nachweis aus ADR-018.

## Live-SSE ab P4-T1

GET `/v1/installations/{id}/live/events` benötigt die bestehende HTTPS-Sitzung, POST `/v1/installations/{id}/live/refresh` zusätzlich exakte Origin und CSRF-Marker. Keine URL-Credentials. SSE nicht puffern/cachen, Content-Type text/event-stream; X-Accel-Buffering: no als Proxyhinweis. 20-s-Heartbeat liegt unter dem geforderten 30-s-Inaktivitätsziel. Railway-Proxy-/Staging-Smoke ist noch nachzuweisen. Request-Logging erst am Streamende, ausschließlich bestehende sichere Metadaten.

Eine Verbindung zählt als Nachfrage. Browser müssen beim Verbergen/pagehide schließen und beim sichtbaren Reconnect einen neuen Snapshot akzeptieren; Last-Event-ID löst kein Replay aus. Ein Poller je Konto/Anlage, indikativ zwei Minuten mal Anzahl aktiver Anlagen. Refresh teilt die zweiminütige Cache-TTL; 429/Budgetpause lässt sich damit nicht umgehen. Keine automatischen HTTP-Retries, nach Ausfällen nächster geplanter/angeforderter Versuch. Acht Events Sendepuffer; Überlauf oder Schreibtimeout trennt den Empfänger. SIGTERM stoppt Nachfrage vor HTTP-Shutdown. [ADR-019](adr/019-live-sse-koordinator.md), [TASK-011](tasks/011-live-sse.md).

P4-T3-Implementierungsnachweis: [TASK-013](tasks/013-jetzt-dashboard.md), [ADR-021](adr/021-jetzt-native-tageswerte.md). Jetzt/S06 mit sichtbarkeitsgebundenem SSE, nativen Tagesreihen und Qualität, Flussliste, Abrufalter, Batterie/Geräten sowie kontogebundener Darstellung. Keine neue Migration oder Abhängigkeit; keine persistierten LIVE-Messwerte. Lokale Nachweise und verbleibende Freigaben stehen im Task.

## Öffentlicher Offline-Cache (P4-T4)

`sw.js` wird pro Web-Build mit Inhaltsversion und exakter statischer Positivliste erzeugt. Manifest/SW liegen an der Origin-Wurzel und werden revalidiert. HTTPS erforderlich. Nur Landing, Hilfe, Beispiel und öffentliche Assets werden vorgehalten; App/API/SSE/Exporte bleiben online und außerhalb von Cache Storage. Keine Runtime-Schreibvorgänge. Alte eigene Cacheversionen werden beim Aktivieren entfernt. Bei Fehlern in der Installation bleibt der bisherige Worker erhalten. Rollback: vorheriges vollständiges Binary ausliefern, dessen SW installiert seine eigene Inhaltsversion. Nach Deployment neues Browserprofil und bereits kontrolliertes Profil auf Online-/Offline-Verhalten prüfen.

## KPI-Registry (P5-T2)

Nur für autorisierte Betreiber mit Shell-/Datenbankzugang. Vor Änderungen Backup/Restore und die ausgewählte Datenbank prüfen. Migration 4 wird wie bisher durch `db.Open` unter dem Migrations-Lock ausgeführt, auch beim CLI-Start. Sie persistiert ausschließlich Definitionen und Registry-Metadaten. Keine zusätzliche Pflichtvariable; ausschließlich vorhandenes `DATABASE_URL`. Keine Railway-Variablenänderung erforderlich.

```sh
./bin/server kpi import contracts/kpi/examples --dry-run
./bin/server kpi import contracts/kpi/examples
./bin/server kpi list
./bin/server kpi activate E01@1
./bin/server kpi list
# Erst nach einer späteren erfolgreichen Aktivierung einer neuen E01-Version:
./bin/server kpi rollback E01
```

Import liest deterministisch reguläre `.yaml`-/`.yml`-Dateien direkt aus dem Verzeichnis, ohne Symlinks oder Rekursion. Grenzen: 64 KiB je Datei, 256 Dateien/8 MiB. Alle Vektoren müssen stimmen. Identischer Inhalt ist idempotent; geänderter Inhalt verlangt eine neue höhere Version. dry-run prüft auch bestehende Versionskonflikte, schreibt aber keinen bleibenden Datensatz. YAML kann sich nicht aktivieren. Disabled und fachlich nicht freigegebene evidenzpflichtige Kandidaten werden bei Aktivierung abgelehnt; E09 wird durch den obigen Import daher nicht freigeschaltet.

Die JSON-Ausgabe einer Aktivierung/eines Rollbacks nennt die neue, vorherige und gegebenenfalls zurückgeholte Generation sowie das vollständige resultierende Manifest. `affected` nennt alle geänderten IDs, `removed` ausdrücklich auch entfernte IDs. Rollback einer ID setzt das gesamte vorherige Manifest dieser Änderung zurück, einschließlich anderer IDs/Dependencies. Einen Rollback deshalb als Änderung aller ausgegebenen Definitionen behandeln. Fehlt eine zuvor aktive Version, bleibt die Registry unverändert. Bei einem konkurrierenden Wechsel wird ein Konflikt gemeldet; `list` erneut lesen und den gewünschten Befehl neu ausführen. Fehler ändern den aktiven Zeiger nicht. Bereits laufende Auswertungen behalten ihre gepinnte Generation.

Programmatischer Anschluss: `kpiregistry.New(db).Snapshot(ctx)` pro neuem Bundle, dann `snapshot.Catalog.Evaluate` mit der Version aus `snapshot.Manifest`. Fehler beim Snapshot nicht durch alte oder gemischte Definitionen ersetzen. Private Daten müssen zuvor an Konto/Anlage/Scope gebunden worden sein. Das Bundle während der Auswertung nicht verändern. Evidenz im Auswertungskontext muss zu Anlage, Zeitraum und Messsemantik passen; Vektorbestätigungen sind ausschließlich synthetische Tests. Kein Persistieren von LIVE-Bundles durch die Registry.

[ADR-023](adr/023-kpi-engine-registry.md), [TASK-016](tasks/016-kpi-engine-registry.md). Der API-/Live-Anschluss ist nicht Bestandteil dieses Tasks.

## KPI-Startkatalog und LIVE-API (P5-T3)

Der Server kompiliert `kpi/definitions/*.yaml` beim Auth-Start und nutzt ihn ausschließlich bei der initialen leeren Registry (Generation 1). Kein automatischer DB-Import. Ein aktives eigenes Manifest ersetzt den Startbestand vollständig; bei DB-/Compilefehlern keine stille Ersatzgeneration. Deshalb alle gewünschten Definitionen importieren und den vollständigen gewünschten Katalog aktivieren, bevor ein eigenes Manifest als Betriebsstand freigegeben wird. Evidenzpflichtige Kandidaten und disabled Definitionen bleiben bei der Aktivierung blockiert.

Mit einer **disposable lokalen Testdatenbank**: `DATABASE_URL=… ./bin/server kpi import kpi/definitions --dry-run`. Dies prüft alle Vektoren und DB-Konflikte und rollt den Import zurück; es erfolgt kein Webserverstart. Die Beispiele unter `contracts/kpi/examples` sind keine früher aktivierten Produktdefinitionen; nach deren manuellem Import auftretende ID/Versionskonflikte benötigen neue versionierte Definitionen, kein Überschreiben. Keine neue Pflichtvariable oder Railway-Änderung. Tages-/Wochen-/Monats-/Jahresabfragen teilen den bestehenden Kontoabrufrahmen; Geld ohne autorisierten Tarifbestand bleibt unbekannt. Details: [ADR-024](adr/024-kpi-katalog-live-api.md).


P6-T1 Verlauf: keine neue Umgebungsvariable, Migration oder Betreiberaktion. ECharts wird erst beim Aufruf von `/app/verlauf` geladen; der öffentliche Service Worker lädt den Chart-Chunk nicht vor. Datenabrufe einschließlich Vergleichen und nutzerinitiierter Datentag-Suche verwenden unverändert das gemeinsame Kontobudget. [ADR-025](adr/025-verlauf-native-intervalle.md).

## Tarife und Einstellungen (P6-T2)

Migration 5 installiert bei Bedarf PostgreSQL `btree_gist` im Schema `public`. Die Migrationsrolle benötigt dafür die erforderliche Datenbankberechtigung; alternativ Extension vorab durch die Administration installieren. Keine Railway-Variable ändern. Rollback entfernt nur die Tariftabelle; die gemeinsam nutzbare Extension bleibt installiert. Ein Rollback von Migration 5 verwirft gespeicherte Tarife: vorher Backup/Restore-Nachweis und Betriebsfreigabe gemäß G07. Aktueller Server erwartet Version 8. Keine zusätzliche Pflichtvariable oder neue Credential-Persistenz.

`tariff` enthält konto-/anlagengebundene Preise in Hundertstel-Cent und halb offene Gültigkeit. Ein vollständiger PUT ersetzt atomar; 409 `tariff_overlap` erhält den vorherigen Bestand. Settings/Präferenzen sind von LIVE-Messdaten getrennte personenbezogene Kontodaten. Sie bleiben bei Logout erhalten und sind bei späterem Export/Löschen (P8) einzuschließen; bis dahin erfolgt die Betroffenenanfrage über die im Datenschutz genannte Kontaktadresse. FK-Cascades umfassen Tarif- und Einstellungsdatensätze bei Kontolöschung. Keine Messdaten im Tarifbestand.


## Startseite und Beobachtungen (P6-T3)

Keine neue Pflichtvariable, Migration oder Abhängigkeit; Railway-Konfiguration bleibt unverändert. Der bestehende autorisierte RAM-Cache und das gemeinsame Konto-Abrufbudget gelten auch für SOC-Monatsdaten. Öffnen der Batterie-Beobachtung fordert einen Monatsabruf an, keine Tagesfanouts. Erweitertes Nachtfenster wird als gepaarte lokale Minuten in den vorhandenen Anlagen-Settings gespeichert; fehlende Paare nutzen aktive Definitionsvorgaben. Rollback: vorheriges Binary wiederherstellen, zuvor neue Nacht-Overrides auf Standard zurücksetzen (ältere Settings-Validatoren kennen diese IDs nicht). Gespeicherte neue Karten-IDs werden von älteren Darstellungen ignoriert. Keine dauerhaften LIVE-Messwerte. [ADR-027](adr/027-startseite-und-batteriebeobachtungen.md).

## Aufbewahren-Grundlage / Migration 6 (P7-T1)

[ADR-013](adr/013-sync-einwilligung.md) legt Einwilligung 1.0 fest. Schema-Version 6 ergänzt Consent-Nachweise, verschlüsselte Credentials, Energieintervalle, SoC und Import-Leases. Nach separater Einwilligung startet seit P7-T2 der Importworker; S11 ist seit P7-T3 angeschlossen. LIVE speichert auch mit diesen Tabellen keine Messwerte oder Credentials ohne gesondertes Opt-in. Migration-Down entfernt alle sechs fachlichen Tabellen und den Master-Versionsmarker unwiederbringlich; Backup/Restore und passendes Binary gemäß G07 erforderlich.

Keine neue Pflichtvariable. `CREDENTIAL_MASTER_KEY` ist in Produktion bereits erforderlich (Base64, exakt 32 Zufallsbytes). Optional `CREDENTIAL_MASTER_KEY_VERSION` als positive 32-Bit-Zahl, Standard `1`. Ohne Master-Key sind Starts der Aufbewahrung gesperrt; Lesen/Widerruf bleiben möglich. `CREDENTIAL_NEXT_MASTER_KEY` wird nur für die Rotation benötigt. Keine Secrets als CLI-Argumente, keine Ausgabe/Logs oder Shell-History mit Literalwerten. Keine Railway-Variablen ohne Orchestrator ändern.

Rotation durch autorisierten Betreiber: Datenbank/Backup prüfen; Server und alle Worker stoppen; aktuellen Schlüssel und Version sowie nächsten unabhängigen Schlüssel per Secret-Mechanismus injizieren; `server credentials rotate-master 2` (bei Version 1) ausführen. Die CLI schreibt atomar neue Envelopes/Nonces und den Versionsmarker. Bei Fehler bleibt alles auf der alten Version. Anschließend außerhalb dieses Tasks über den Orchestrator `CREDENTIAL_MASTER_KEY` und `CREDENTIAL_MASTER_KEY_VERSION` auf die neue Kombination setzen, temporäre nächste Variable entfernen und erst dann neu starten. Alte Instanzen können nach Rotation keine neuen Envelopes persistieren. Vor Rückwechsel nur alten Env-Key zu setzen reicht nicht: DB und Master müssen zusammenpassen. Vorherigen Schlüssel bis zum geprüften Recovery der verschlüsselten Backups geschützt verwahren, danach nach Schlüsselrichtlinie vernichten. Keine Schlüssel in Backups neben den Daten.

Widerruf löscht Credentials und Sync-State in derselben Transaktion; standardmäßig auch Messwerte. Explizites Behalten plant die Löschung nach 6 Tagen 23 Stunden, spätestens sieben Tage nach Widerruf im störungsfreien Betrieb. Wartung beim Prozessstart und stündlich mit 30-s-Timeout; Shutdown cancelt und wartet auf die Wartung. Fehler loggen nur „sync retention cleanup failed“. Vor S11-Freigabe Alarmierung für diesen Fehler, Fristüberwachung, Last-/Wiederanlaufprüfung und Behandlung mehrtägiger Ausfälle nachweisen. Laufende Imports müssen `syncconsent.Fence` innerhalb des Daten-/Watermark-Commits verwenden; Trigger sichern Generation und Consent-Scope zusätzlich ab. Wiederhergestellte Backups dürfen widerrufene Credentials/alte Jobs nicht reaktivieren: Lösch-/Widerrufsabgleich vor Netzwerkfreigabe, keine Providerverbindung während Restore.

Vor produktivem S11 müssen tatsächliche Backup-/Logfristen, Railway-Vertrags-/Transferbedingungen, Datenschutzerklärung und Restoreverfahren dokumentiert und geprüft sein. Die sieben Tage betreffen Online-Messwerte nach Widerruf; keine unbelegte Zusage über Backupverfall. Consent-Ereignisse dienen separat als Nachweis, werden nicht als Energiedaten behandelt und müssen in das Export-/Kontolöschkonzept einbezogen werden. Dieser Task stellt keine juristische Prüfung oder G07-Freigabe dar.


## Historienworker P7-T2

Siehe ADR-028 und TASK-022. Start mit konfigurierter Datenbank, Sitzungsschlüssel und Credential-Master-Key aktiviert River im Serverprozess. `server --worker-only` startet dieselben Imports/Retention-Wartung ohne HTTP; keine neue Pflichtvariable. Beim getrennten Betrieb beide Prozesse auf dieselbe DB und Schlüsselversion konfigurieren; fünf DB-Verbindungen je Prozess einplanen. Der erste Start legt River-Tabellen und Migration 7 mit Sperren an. Keine Railway-Variablen durch Implementierung ändern.

Jobs enthalten nur Referenzen, maximal zwei Ausführungsslots pro Prozess. Ein DB-Lease pro Konto/Anlage/History schützt über alle Prozesse hinweg. Monatlicher Suchhorizont: laufender und zwölf vorherige Monate, neueste abgeschlossene Tage zuerst; kein Provider-Retentionversprechen. Abrufe inklusive Scope/NOW benötigen 3–5 Requests pro Backfilltag und 4–8 pro Inkrement (gestern/heute), sämtlich niedrigste Priorität im gemeinsamen Konto-Budget. Zusätzliche Worker erhöhen das Budget nicht. Abbruch lässt Cursor und Daten atomar unverändert; abgelaufene Leases werden erneut übernommen. SIGTERM stoppt HTTP/SSE/Worker mit gemeinsamer 8-s-Frist; worker-only stoppt River mit 5-s-Frist.

GET `/v1/sync-status` liefert authentifiziert/no-store Monatsfortschritt, Pausengrund, letzten Erfolg, nächsten Versuch und eine ungefähre Restdauer aus beobachtetem Durchsatz. Vor Fortschritt/bei Pause ist die Dauer null. `completedRequests` zählt nur Requests erfolgreich abgeschlossener Imports, kein Ersatz für den vollständigen Budgetzähler. 401/403 pausieren das Credential, 404 die Anlage; keine automatische Entsperrung ohne bestätigten Keywechsel. 429 und fehlendes Restbudget planen neu; sonstige transiente Fehler exponentiell 1–60 min. River-interne Logs sind zum Schutz von Argumenten/DB-Details deaktiviert; Start-/Shutdownfehler bleiben sanitisiert sichtbar. Statuskontrolle und Alarmierung vor G07 nachweisen.

Bestätigter Keywechsel braucht die laufende autorisierte Sitzung und frische passende Scopes beider Keys. Er verschlüsselt das Credential neu, erhöht die Generation und verwirft alte Cursor/Leases; alte Jobs können nicht mit alter Generation committen. Widerruf löscht auch Monatscursor. Restore vor Netzwerkfreigabe um Queue-/Lease-/Consent-Abgleich erweitern. Binary-Rollback allein ist nach Migration 7/River-Tabellen kein geprüfter Rückweg: Migrationen/Backup und bisherige Retention-/Widerrufssperren gemeinsam prüfen. River-Migrationen haben einen separaten Versionsstand; Goose-Down allein entfernt sie nicht. Unveränderte MPL-Komponenten sind mit Lizenz und Quellenlinks in `docs/licenses/THIRD_PARTY_NOTICES.txt` aufgeführt; bei Binary-/Imageweitergabe diese Hinweise mitgeben.

## Aufbewahren-Oberfläche (P7-T3)

S11 unter `/app/aufbewahren`, bestätigter Keywechsel unter `/app/schluessel`. Keine eigene Pflichtvariable oder Migration durch P7-T3. Vor Aktivierung weiterhin vorhandenen Master-Key/Worker und ADR-013/G07-Lösch-/Restore-Nachweise prüfen. Es wurden keine Railway-Variablen geändert. Kein Recovery nach Verlust/Entzug des bisherigen autorisierten Zugangs eingeführt; Schlüssel rechtzeitig vor Ablauf aus laufender Sitzung wechseln.

Der eingebettete Startkatalog enthält O01@1 (Kernel 3). Bei einer expliziten Registry-Aktivierung müssen Betrieb/Review die neue Definition zusätzlich mit dem bestehenden CLI importieren und aktivieren; Manifest und Hash kontrollieren, vorherige Aktivierung für Rollback festhalten. Vorher bleibt die Beobachtung ohne Befund. Keine anderen Kennzahlen automatisch umschalten. Neue Definitionen mit `observedWindow` dürfen nicht auf einem älteren Kernel gestartet werden.

Der Angebotszähler liegt im bestehenden JSONB-Präferenzdatensatz, wird bei erfolgreicher autorisierter Anmeldung erhöht und ist über PUT nicht überschreibbar. Ablehnung wird auf 90 Tage Serverzeit gesetzt; veraltete Tabs können sie nicht löschen. Kein Counter-/Angebotsinhalt in öffentlichen Caches. Statuspolling alle 30 Sekunden, ohne Fortsetzung im versteckten Tab; keine Providerabfrage durch Status oder Planung.

## Export und vollständige Kontolöschung (P8-T1)

[ADR-030](adr/030-export-und-kontoloeschung.md), Schema-Version 8. Keine neue Pflichtvariable, keine Änderung an Railway-Variablen. Budgetzustände erhalten einen Konto-FK; verwaiste Zustände werden bei Migration entfernt. Audit-Ereignisse werden beim Löschen durch Entfernen der Konto-ID anonymisiert. Down verwirft diese anonymen Ereignisse; Rückweg nur mit passendem Binary und geprüftem Backup/Restore.

Exportspeicher: maximal vier Archive im RAM, jeweils höchstens 32 MiB unkomprimierter Inhalt, eines pro Konto. Zugriff fünf Minuten, mit laufender autorisierter Sitzung und vollständigem Scope. Bei erneutem Export wird das alte Kontoarchiv verworfen. Ablaufbereinigung erfolgt bei Rechteaufrufen oder Prozessende. Keine Exporte auf Datenträger, in DB, Logs oder Service-Worker-Cache. Größen-/Kapazitätsfehler liefern 503, keine Teilarchive. Größere Datenauskünfte über den Verantwortlichen bearbeiten; nicht das Limit zur Laufzeit umgehen.

Kontolöschung ist online sofort transaktional: Jobs abbrechen/entfernen, Consent-Fence entfernen, Daten und Anker per FK löschen; danach Prozess-Credentials, Streams und Caches invalidieren. Aktive Importjobs überwachen Consent/Lease sekündlich; ein laufender Providerrequest kann bis zur nächsten erfolgreichen Prüfung bzw. deren 2-s-Timeout nachlaufen, aber keinen neuen Datencommit ausführen. Löschinventar und Rückkehr alter Worker werden in `make postgres-test` geprüft.

**Backup-Löschfrist: weiterhin nicht betrieblich nachgewiesen.** Keine numerische Frist zugesagt. Oberfläche und Abschlussmeldung nennen diese Grenze und den Verantwortlichen. Für vollständige U42-/G07-Abnahme muss der Betreiber die tatsächliche Railway-/eigene Backup-Retention dokumentieren, nachweisen und die Texte abgleichen. Nach Restore gelöschte Konten und widerrufene Einwilligungen vor Netzwerkfreigabe abgleichen; kein wiederhergestelltes Credential/Queue-Element ungeprüft aktivieren. Der technische Online-Löschpfad ersetzt dieses Betriebskonzept nicht.


## Betriebsmetriken und Schutzgrenzen (ADR-031)

GET `/metrics` nur per HTTPS und `Authorization: Bearer <METRICS_TOKEN>`; keine Query-Parameter oder Nutzer-Cookies als Ersatz. 401 ohne gültiges Token, 405 für andere Methoden, 503 bei DB-Fehler/Timeout. Antworten einschließlich Fehler sind no-store und tragen CSP, Permissions-Policy, Request-ID sowie in Produktion/Staging HSTS. Token über Secret-Verwaltung bereitstellen, nicht als Shell-Literal oder in Tickets. In Produktion und Staging ist es eine **neue Pflichtvariable**; bestehende Deployments benötigen sie vor dem nächsten Start. Kein Railway-Secret wurde hier gesetzt.

| Metrik | Bedeutung / Betriebsprüfung |
|---|---|
| energy_api_requests_total{status} | API-Abschlüsse nach HTTP-Klasse; 5xx-Anteil beobachten |
| energy_api_duration_seconds | Histogramm mit 10 ms bis 60 s und +Inf; SSE umfasst Streamlebenszeit |
| energy_api_429_total | exakte Zahl aller API-429, einschließlich globalem Schutz |
| energy_ekd_calls_total{endpoint,status} | Adapterversuche nach fester Endpunktklasse und begrenzten HTTP-Statuscodes; 304 und 429 separat, Transportfehler Status 0 |
| energy_sse_connections | offene SSE-Anfragen einschließlich Autorisierung; keine Benutzerlabels |
| energy_budget_used / energy_budget_capacity | Summe der vier aktuellen 15-min-Buckets / 50 mal Zahl erfasster Kontoanker; nur bei Kapazität > 0 dividieren |
| energy_job_lag_seconds | Alter des ältesten fälligen wartenden River-Jobs, 0 ohne Rückstau |
| energy_database_bytes | aktuelle DB-Größe, ohne WAL oder Backups |
| energy_database_configured | 0 nur beim lokalen Betrieb ohne DB |

Scrapeintervall mindestens 15 s, Collectorfrist 2 s. Kein Provider-I/O und keine neue Hintergrundabfrage. Keine personenbezogenen Labels, keine Rohpfade, keine IPs. Zähler resetten beim Neustart; Auswertung als Rate/Increase mit Resetbehandlung. Bei Scrape-503, Readiness-503, wiederholten 5xx, anhaltenden EKD-429, zunehmendem Job-Lag oder DB-Wachstum Betriebsprüfung auslösen. Konkrete Alarmgrenzen nach Staging-Baseline festlegen; kein eingerichtetes externes Monitoring behauptet. R07-Coverage-/Kostenbeobachtung bleibt separat.

Genau eine HTTP-Replik: globaler `/v1`-Token-Bucket 100/s, Burst 300 vor Auth/DB; 429 `api_rate_limited`, Retry-After 1 s. Login bleibt zusätzlich auf 5/10 min je IP und 30/min global begrenzt. Requestbody maximal 1 MiB, Login 4 KiB; HTTP-Header maximal 1 MiB. Panic vor Ausgabe: JSON 500 mit Request-ID; nach Ausgabe: Streamabbruch. Kein Panicwert/Stack/Body im Log. HSTS/Origin setzen gültige TLS-Terminierung und passende TRUSTED_PROXY_CIDRS voraus.

Erststart-/Restore-Schutzfrist ist **unser** Budgetschutz: Login liefert `service_starting` mit Retry-After und DE/EN-Countdown. Tatsächliche EKD-/Budgetbegrenzung bleibt `provider_rate_limited`. Die Schutzfrist nicht für Produktiv-Smokes verkürzen.

## Staging im gemeinsamen PostgreSQL

Der Orchestrator legt im Railway-Projekt `ekd-board` die Umgebung `staging` mit eigenem Webservice und eigener HTTPS-Domain an. Im bestehenden PostgreSQL-Service eigene DB **ekd_board_staging** mit eigener Login-Rolle gleichen Namens (NOSUPERUSER/NOCREATEDB/NOCREATEROLE, Owner nur dieser DB, PUBLIC-Zugriff entziehen). Keine neuen Postgres-/Redis-/Kubernetes-Services. Produktions-URL, Secrets und Daten niemals übernehmen.

Konfiguration: APP_ENV=staging, PROVIDER=sim, DATABASE_URL ausschließlich auf diese DB mit TLS, eigene PUBLIC_BASE_URL, SESSION_SECRET, CREDENTIAL_MASTER_KEY, METRICS_TOKEN und verifizierte Proxy-Netze. Staging validiert Secrets/TLS wie Produktion; Produktion verweigert sim. Zugriff auf die Staging-URL betrieblich beschränken; Simulator akzeptiert syntaktisch passende synthetische Schlüssel und liefert feste synthetische Anlagen, keine realen Berechtigungen. Keine echten Schlüssel dort eingeben. Uhrzeit des Simulators bleibt für den Prozess fest; Szenarien reproduzierbar prüfen.

Reihenfolge: Variablen durch Orchestrator setzen, geprüften Commit deployen, Migrationen/Ready prüfen, anfängliche Schutzstunde abwarten, Login/SSE über Railway-Edge prüfen, Einwilligung/Import/Widerruf/Export/Löschen und Token-401/200 prüfen, vorheriges kompatibles Artefakt redeployen und Smoke wiederholen. Proxy-Pufferung/Reconnect/SIGTERM anhand echter Streams prüfen. Zeitpunkt, Commit/Image, Goose-/River-Version, Backup-ID und Ergebnisse im Freigabenachweis festhalten. Keine Railway-Umgebung wurde in diesem Task angelegt oder deployt.

## Restore-Probe, Aufbewahrung und Wiederanlauf

`bash scripts/restore-test.sh` baut das aktuelle Binary und startet ausschließlich disposable `postgres:18.3-alpine3.23`. Es führt `--migrate-only` aus, schreibt synthetische Prüfdaten, erstellt einen Custom-Dump, stellt ihn in eine frische DB wieder her, vergleicht Schema und Prüfdaten, führt Migrationen zweimal aus und prüft Health/Ready ohne Auth/Worker. Dateien mit umask 077 werden beim Ende gelöscht. Das Skript nimmt keine Produktiv-URL oder bestehendes Backup entgegen. Der lokale Nachweis ersetzt keinen Restore eines realen verschlüsselten Betriebsbackups.

Produktiver Ablauf für die eigene DB (nicht den Cluster):

1. HTTP/Worker stoppen, Provider-Netzwerk sperren. Backup vor Schemawechsel sowie regelmäßig über autorisierten PostgreSQL-18-Client: `pg_dump --format=custom --no-owner --no-acl`; Secret-Verbindung nur außerhalb des Repos bereitstellen. Dump verschlüsseln, Prüfsumme, Zeitpunkt, Schema-/Artefaktversion und gesondert gesicherte Schlüsselversion erfassen.
2. In neue eigene DB/Rolle mit eingeschränktem Zugriff `pg_restore --exit-on-error --no-owner --no-acl --single-transaction` ausführen. Kein `--clean` am gemeinsamen Cluster. Passendes Binary mit `server --migrate-only` bei weiterhin gesperrtem Providerzugriff starten; dies startet keinen Importworker.
3. Löschungen/Widerrufe seit Backup mit separat gesicherten Betriebsvorgängen abgleichen. Ohne vollständigen Abgleich keine Netzwerkfreigabe. Alte Sessions und Queue/Leases dürfen keine alten Rechte/Credentials reaktivieren. Gelöschte Konten erneut löschen, widerrufene Consents/Credentials und zugehörige Jobs entfernen; Verfahren durch Operator/SQL-Review freigeben. Budgetschutz mindestens bis eine Stunde nach Wiederanlauf verlängern (SQL im Budgetabschnitt). Kein blinder Start eines wiederhergestellten Workers.
4. Daten-/Constraint-/Versionsprüfung, Readiness in isolierter Umgebung, gemessene Restorezeit und maximalen Datenverlust protokollieren (RTO/RPO). Erst nach Review DB-URL umschalten, aktuelle Schlüsselversion prüfen, dann kontrolliert HTTP/Worker/Provider freigeben und Smoke durchführen. Bei Fehler alte Umgebung gesperrt erhalten und Analyse durchführen.

| Daten | Technischer Stand / Löschfrist |
|---|---|
| LIVE-Credentials/-Messwerte | nur RAM/TTL; Logout, Ablauf oder Prozessende entfernt Zugang; keine dauerhafte LIVE-Energiespeicherung |
| Konto, Einstellungen, Tarife, Sessions | DB; Kontolöschung online transaktional, keine automatische Kontoretention zugesagt |
| SYNC-Schlüssel | AEAD in DB nur mit Einwilligung; Widerruf entfernt sie sofort und fenced laufende Commits |
| SYNC-Messwerte | Consent 1.0: solange aktiv; beim Widerruf standardmäßig sofort gelöscht, bei explizitem Behalten höchstens 7 Tage; stündliche Bereinigung; Kontolöschung sofort online |
| Exportarchive | nur RAM, Zugriff 5 min, max. 4 Archive à 32 MiB; kein Datenträgerbackup |
| Dumps, Railway-Backups, Server-/Proxy-Logs | tatsächliche Retention **nicht nachgewiesen**, vor G07 vom Betreiber mit Konfiguration/Vertrag und Löschablauf zu belegen |

Keinen Backupverfall in Tagen versprechen, solange Railway-/eigene Backup-/Replikatfristen unbelegt sind. Verantwortlich: Leon Nonnast / Orchestrator für Betrieb. Vor G07 Sicherungsrhythmus, verschlüsselte Ablage, Zugriffsrollen, nachweisbare automatische Ablauf-/Löschfrist aller Kopien, Logretention und Lösch-/Widerrufsabgleich verbindlich festhalten, praktisch prüfen und Datenschutztexte abgleichen. Bis dahin bleibt dieser Betriebsnachweis offen. Backups nicht routinemäßig zur Einzelkontolöschung verändern; nach Restore aktuelle Löschvorgänge anwenden und geschützte Kopien nach belegter Frist auslaufen lassen.

Rollback: vorherigen grünen Commit/Artefakt und vollständiges KPI-Manifest vor Release festhalten. Bei kompatiblem Schema Railway-Redeploy durch Orchestrator, danach Ready/Auth/SSE/Metriken prüfen. Aktuell erwartet das Binary Goose 8; River separat prüfen. Bei inkompatiblem Schema kein automatisches Down: neue DB aus geprüftem Backup mit obigem Abgleich wiederherstellen und erst dann umschalten. Credential-Key-Rotation lässt sich nicht durch bloßen Binary-Rollback zurücknehmen; DB und Master-Version müssen zusammenpassen.
