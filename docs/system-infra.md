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

Geplante Auslieferung: eingebettete Vue-Assets im Go Single Binary, Multi-stage Docker ohne Runtime-Node, Railway mit separatem PostgreSQL. Umgebungen/Region/Versionen/Kosten/Retention/Backup/Restore/Secrets-Rotation/Proxyparameter offen. LIVE persistiert keine Energie-/Keydaten; SYNC erst nach Consent.

Deployment-Nachweise je Phase: versioniertes Artefakt in Nichtproduktion, Health/Logs/Persistenz, Migration, Wiederherstellung, Rollback und Übergabe nachweisen. Noch kein Deployment-Goal angelegt; Produktivsetzung benötigt separate Freigabe. Es sind weder Betriebsnachweise noch Release-Gates bestanden.

Änderungsprotokoll: 30.11.2026 – initialer dokumentierter Ist-Stand; Querverweise manuell zu prüfen. Nächste Evidenz: [TASK-001](tasks/001-provider-discovery.md).
