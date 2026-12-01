# ADR-003: Railway-Deployment von main mit Datenbank im gemeinsamen PostgreSQL

Status: angenommen, 30.11.2026. Konkretisiert ADR-001 (dort: „Railway mit separatem PostgreSQL“).

## Kontext

Der Nutzer will früh eine öffentliche URL, unter der der aktuelle Stand von `main` läuft. Alle privaten Projekte nutzen den gemeinsamen Postgres-Service `postgres` im Railway-Projekt `databases` (Postgres 18, SSL) mit je eigener Datenbank.

## Entscheidung

- Railway-Projekt `ekd-board`, Environment `production`, Service `web` aus `LeonNonnast/ekd_board`, Branch `main`, automatischer Deploy bei jedem Push.
- Domains: `energy-dashboard.nonnast.dev` (eigene Domain, CNAME auf Railway) und `web-production-293d14a5.up.railway.app`. Zielport 8080.
- Datenbank `ekd_board` mit eigener Login-Rolle `ekd_board` (NOSUPERUSER, NOCREATEDB, NOCREATEROLE, Owner nur der eigenen DB, `REVOKE ALL … FROM PUBLIC`). Nie Datenbank `railway` oder Rolle `postgres`.
- Verbindung projektübergreifend über den öffentlichen TCP-Proxy mit TLS (`sslmode=require`); `DATABASE_URL` ist nur als Railway-Variable gesetzt, nie im Repo.
- Build per Dockerfile im Repo-Root (Multi-stage: Node baut Vue, Go baut das Single Binary mit `go:embed`, Runtime ohne Node, non-root). Config-as-code in `railway.json` (Healthcheck `/healthz`, Restart on failure). Migrationen laufen beim Start kontrolliert vor dem Annehmen von Requests oder als `preDeployCommand`.
- Weitere Secrets (Session-/Verschlüsselungs-Master-Key) werden vom Orchestrator als Railway-Variablen erzeugt.

## Alternativen

- Eigenes Postgres-Plugin im Projekt: mehr Kosten und Betrieb, widerspricht dem bestehenden gemeinsamen DB-Pool.
- Getrennte Staging-Umgebung: für G07 vor öffentlichem 1.0.0 nötig, jetzt nicht.

## Konsequenzen

`main` ist effektiv die öffentliche Umgebung: nur geprüfte Stände pushen. Backup/Restore betrifft den gemeinsamen Service; die Datenbank `ekd_board` muss einzeln wiederherstellbar sein. Railway-Proxy-Timeouts für SSE sind zu testen. Private Netzwerke sind projektgebunden, daher öffentlicher TCP-Proxy.


Ergänzung 01.12.2026: [ADR-031](031-betriebsreife-und-metriken.md) konkretisiert Staging als eigene Railway-Umgebung mit eigener DB/Rolle `ekd_board_staging` im selben PostgreSQL-Service und Simulator. Keine zusätzliche Infrastruktur und keine Provisionierung durch diesen Implementierungstask.
