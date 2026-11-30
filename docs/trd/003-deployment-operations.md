# TRD-003: Deployment und Betrieb

Status: freigegeben 30.11.2026. Entscheidung: [ADR-003](../adr/003-railway-shared-postgres.md). Basis: [TRD-001 R07](001-v1.md).

## Anforderungen

- **D01** Ein Dockerfile im Repo-Root baut Vue + Go zu einem Single Binary; Runtime-Image ohne Node, non-root, mit CA-Zertifikaten und Zeitzonendaten.
- **D02** `railway.json`: Dockerfile-Builder, Healthcheck `/healthz`, Restart-Policy ON_FAILURE.
- **D03** Server lauscht auf `PORT` (Default 8080), `GET /healthz` (Liveness, ohne DB) und `GET /readyz` (DB erreichbar, Migrationen aktuell).
- **D04** Konfiguration aus Umgebungsvariablen, beim Start validiert; `.env.example` ohne Secrets. Pflicht in Produktion: `DATABASE_URL`, `APP_ENV`, `SESSION_SECRET`, `CREDENTIAL_MASTER_KEY`, `PUBLIC_BASE_URL`.
- **D05** Versionierte Migrationen werden beim Start mit Advisory-Lock angewendet (oder per Subcommand `migrate up`), idempotent.
- **D06** Graceful Shutdown bei SIGTERM: keine neuen Requests, SSE schließen, River-Worker stoppen, Timeout.
- **D07** Strukturierte JSON-Logs mit Request-ID, ohne Keys/Cookies/personenbezogene Daten; Security-Header (CSP, HSTS, X-Content-Type-Options, Referrer-Policy, Frame-Ancestors none).
- **D08** CI (GitHub Actions) mit den Gates aus AGENTS.md auf Push/PR; `main` wird nur mit grünen Gates deployt.
- **D09** Domain `energy-dashboard.nonnast.dev` mit TLS über Railway.
- **D10** Betriebsdoku `docs/operations.md`: Variablen, Deploy, Rollback (Railway-Redeploy der vorherigen Version), Backup/Restore der DB `ekd_board`, Schlüsselrotation.

## Akzeptanz

Deploy von `main` erreichbar unter D09, `/healthz` 200, `/readyz` 200 mit DB, Migrationen angewendet; CI grün.

Teilnachweis D06: P4-T1 schließt bei SIGTERM zuerst SSE-Koordinator/Poller und anschließend HTTP-Verbindungen. Fake-Uhr-/TLS-Nachweise in [TASK-011](../tasks/011-live-sse.md). Railway-Proxy-/Staging-Smoke und River-Shutdown bleiben gesonderte Nachweise.
