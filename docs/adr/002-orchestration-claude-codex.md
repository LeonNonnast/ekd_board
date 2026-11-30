# ADR-002: Orchestrierung durch Claude, Implementierung durch Codex

Status: angenommen, 30.11.2026 (Nutzervorgabe).

## Kontext

Die V1 soll vollständig und weitgehend ohne Rückfragen umgesetzt werden. Der Nutzer will Planung/Steuerung und Umsetzung trennen: Claude Code orchestriert, Codex CLI implementiert.

## Entscheidung

- **Claude (Orchestrator):** pflegt ADRs, TRDs und die Roadmap, zerlegt Phasen in Tasks (`docs/tasks/`), startet je Task einen Codex-Lauf (`codex exec`, Arbeitsverzeichnis = Repo), prüft danach Diff, Gates (Format, Lint, Typen, Tests, Build) und Deployment, korrigiert über Folgeläufe und pusht nach `main`.
- **Codex (Implementierer):** setzt genau den beauftragten Task um, inklusive Tests, Migrationen, OpenAPI-Contract, Codegenerierung, Doku und CHANGELOG. Neue technische Entscheidungen legt Codex als ADR an, statt sie still zu treffen. Codex deployt nicht und setzt keine Secrets.
- **Rückfragen** an den Nutzer nur bei echten Blockern (z. B. fehlender EKD-Testzugang). Sonst wird begründet entschieden und dokumentiert.
- **Reihenfolge:** Phasen laut [Roadmap](../tasks/000-v1-roadmap.md). Jede Phase endet mit grünen Gates und einem Deploy von `main`.

## Alternativen

- Claude implementiert selbst: schneller pro Schritt, aber widerspricht der Nutzervorgabe und mischt Review mit Umsetzung.
- Codex ohne Orchestrator: kein unabhängiges Review, keine Steuerung über Phasen.

## Konsequenzen

Jeder Task braucht einen eigenständigen, präzisen Auftrag. Review und Gates liegen beim Orchestrator. Die Historie zeigt pro Task nachvollziehbare Commits.
