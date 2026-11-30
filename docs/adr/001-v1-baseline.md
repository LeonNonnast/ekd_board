---
live_file: "unresolved: Hippocampus nicht verbunden; Live-Datensatz noch anzulegen"
---

# ADR-001: Freigegebene V1-Architektur

Status: angenommen laut Nutzervorgabe vom 30.11.2026. Dies ist ein konsolidierter Nachweis der bereitgestellten Entscheidungen, keine nachträglich erfundene Nummerierung der erwähnten 17 Auswahlentscheidungen; deren einzelne Ursprungsliste liegt nicht vor.

## Kontext und Ausgangslage

Leeres Repository; weder Code noch Infrastruktur eingerichtet. Ziel sind mandantenfähige, deterministische Analysen unter kontrollierter Provider-Nutzung. Aktueller Stand: [Systeminfrastruktur](../system-infra.md).

## Entscheidung

Verbindlich sind Go, Vue 3/TypeScript strict/Vite SPA ohne SSR, modularer Monolith, REST/OpenAPI Contract First und Codegenerierung, PostgreSQL/pgx/sqlc, River, shadcn-vue/Tailwind, SSE, dynamische deklarative Formel-Engine und DE/EN. Go Single Binary mit eingebettetem Vue-Build, Multi-stage Docker ohne Node im Runtime-Image, Railway mit separatem PostgreSQL; Worker zunächst im Prozess, später separat startbar. Kein Redis/Kubernetes.

V1 kostenlos, werbefrei und rein lesend. LIVE standardmäßig ohne persistierte Energiedaten/Keys; persistenter SYNC nur nach explizitem Consent. Identität aus verifizierter stabiler EKD-Kunden-ID und aktuellem Key-Scope.

## Begründung und Alternativen

Die Architektur wurde vom Nutzer verbindlich freigegeben. Eine vergleichende Auswahlbegründung für alle 17 ursprünglichen Entscheidungen wurde nicht mitgeliefert und wird nicht erfunden. Die gewählte Auslieferung bündelt Frontend und Backend; PostgreSQL trägt Persistenz und Jobs. Daraus folgen gemeinsame Prozessressourcen, externe Provider-Abhängigkeit und anspruchsvolle Tenant-/Consent-Grenzen.

## Technische Abhängigkeiten und offene Entscheidungen

EKD-Vertrag, Nutzungsrechte, Identität und Scopes unbestätigt. Konkrete Versionen fehlen. Chi, Goose, oapi-codegen, Vue Router, Pinia, TanStack Vue Query, ECharts, vite-plugin-pwa und vue-i18n sind Empfehlungen, keine verbindliche Auswahl. DSL, Frequenzen, TTL, Retention und Qualitätsgrenzen durch weitere ADRs festlegen; die Baseline dabei nicht still ändern.

Verifikation und Folgearbeiten: [TRD-001](../trd/001-v1.md), [FEAT-001](../features/001-live.md), [TASK-001](../tasks/001-provider-discovery.md). Entscheidungshistorie: 30.11.2026 erstmals aus Nutzerspezifikation dokumentiert.
