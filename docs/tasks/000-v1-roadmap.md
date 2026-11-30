# V1-Roadmap

Stand 30.11.2026. Orchestrierung nach [ADR-002](../adr/002-orchestration-claude-codex.md): Claude startet je Phase einen Codex-Lauf, prüft Gates und Deploy.

| Phase | Inhalt | Status |
|---|---|---|
| P1 Foundation + Landing | Toolchain-ADR mit gepinnten Versionen, Go-Server, Vue-SPA, Landingpage (TRD-002), Dockerfile/railway.json (TRD-003), Health/Ready, Migrationen, CI, Betriebsdoku | lokal implementiert und geprüft; Review/Commit/CI/Railway-Nachweis offen ([P1](002-p1-foundation-landing.md)) |
| P2 Contract, Identität, Auth | OpenAPI-Contract + Codegen, Threat-Model-ADR, Datenmodell, Login per EKD-Key, opaque Sessions, CSRF, Rate-Limits, Mandantenbindung, Provider-Interface mit EKD-Adapter (aus Doku) und simuliertem Provider | offen |
| P3 Live | Anlagenwahl, Live-Energiefluss, SSE (snapshot/update/status/heartbeat), Historie auf Anfrage, kurzlebige tenantgebundene Caches, kontoweites Rate-Limit | offen |
| P4 Sync | Consent (versioniert), verschlüsselte Credentials, River-Jobs, Backfill/Inkrement, Leases, Watermark, Widerruf mit Fencing | offen |
| P5 KPI-Engine + Analytics | DSL-ADR, Parser/AST/Typ-/Einheitenprüfung, DAG, Registry mit Versionen/Rollback, KPI-Katalog E/B/V/C, Coverage/Qualität, Analyse-, Speicher-, Finanzansichten, Tarife | offen |
| P6 Export, Löschung, Admin, Härtung | Export, Kontolöschung, separater Admin, Security-Header, Metriken, PWA (nur statische Assets), DE/EN-Handbuch, E2E, Release-Doku | offen |

## Externe Blocker

- **EKD-Vertrag (TASK-001):** Ohne autorisierten Testzugang sind Endpunkte, Einheiten und die stabile Kunden-ID nicht live verifiziert. Implementierung gegen die öffentliche Doku (developer.ekd-solar.de) und den simulierten Provider; Live-Contract-Tests bleiben offen. Release 1.0.0 bleibt blockiert, bis die Kunden-ID bestätigt ist.
- **Rechtstexte:** Impressum/Datenschutz als Entwurf; inhaltliche Freigabe durch den Nutzer.
