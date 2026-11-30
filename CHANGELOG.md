---
live_file: "unresolved: Hippocampus nicht verbunden; Live-Datensatz noch anzulegen"
---

# Changelog

## Unreleased

- fix: öffentliche DE/EN-Landingtexte nach ADR-015, Sie-Anrede und lokalisierte Metadaten; Anmelde-Links entfernt und `/app/login` auf `/` umgeleitet.
- fix: vollständiges Impressum und Datenschutz für die aktuelle Website, konsistente Abstände und 48-px-Touch-Ziele; Copy-Guard und Browserprüfungen für Sprache, Rechtsseiten und Mobilgeräte.
- docs: angenommene ADR-006/008/015 und TRD-004 übernommen; Kontoanker in AGENTS/TRD-001 auf Anlagen-UUIDs korrigiert, Landing-Anforderungen und Handbuch aktualisiert.


- feat: P1 Go-Foundation mit validierter Env-Konfiguration, JSON-Logs, Securityheadern, Health/DB-Readiness, PostgreSQL-Migrationen unter Advisory-Lock und kontrolliertem Shutdown.
- feat: eingebettete Vue-SPA mit DE/EN-Landingpage, GSAP/ScrollTrigger-Energiefluss nur auf der Landingroute, Light/Dark, reduzierter Bewegung, Login-Platzhalter und markierten Rechtstextentwürfen.
- build: exakt gepinnte Go-/Web-Toolchain, Single-Binary-Docker-Build ohne Node zur Laufzeit, Railway-Konfiguration, Make-Gates, CI, PostgreSQL-/Browser-/Container-Tests und geprüfte Drittanbieterhinweise.
- docs: ADR-005, Betriebsdoku, lokaler Einstieg, DE/EN-Kurzanleitung und P1-Verifikationsnachweis. Kein Push/Deploy; Review/Commit/CI/Railway/G07 bleiben offen.

- docs: ADR-002 (Orchestrierung Claude/Codex), ADR-003 (Railway + gemeinsames Postgres), ADR-004 (Landingpage), TRD-002/003, V1-Roadmap; Railway-Service, Domain und Datenbank provisioniert.

- Initiale Projektregeln und verknüpfte Architektur-, Anforderungs-, Infrastruktur-, Feature- und Task-Dokumentation aus der freigegebenen V1-Planung vom 30.11.2026.
- Provider-Discovery und Release-Nachweise bleiben offen; lokale P1-Implementierungsnachweise siehe docs/tasks/002-p1-foundation-landing.md.
