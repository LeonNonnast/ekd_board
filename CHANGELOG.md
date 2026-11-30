---
live_file: "unresolved: Hippocampus nicht verbunden; Live-Datensatz noch anzulegen"
---

# Changelog

## Unreleased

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
