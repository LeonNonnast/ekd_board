---
live_file: "unresolved: Hippocampus nicht verbunden; Live-Datensatz noch anzulegen"
---

# ADR-001: Freigegebene V1-Architektur

Status: angenommen laut Nutzervorgabe vom 30.11.2026. Dies ist ein konsolidierter Nachweis der bereitgestellten Entscheidungen, keine nachträglich erfundene Nummerierung der erwähnten 17 Auswahlentscheidungen; deren einzelne Ursprungsliste liegt nicht vor.

## Kontext und Ausgangslage

Leeres Repository; weder Code noch Infrastruktur eingerichtet. Ziel sind mandantenfähige, deterministische Analysen unter kontrollierter Provider-Nutzung. Aktueller Stand: [Systeminfrastruktur](../system-infra.md).

## Entscheidung

Verbindlich sind Go, Vue 3/TypeScript strict/Vite SPA ohne SSR, modularer Monolith, REST/OpenAPI Contract First und Codegenerierung, PostgreSQL/pgx/sqlc, River, shadcn-vue/Tailwind, SSE, dynamische deklarative Formel-Engine und DE/EN. Go Single Binary mit eingebettetem Vue-Build, Multi-stage Docker ohne Node im Runtime-Image, Railway mit separatem PostgreSQL; Worker zunächst im Prozess, später separat startbar. Kein Redis/Kubernetes.

V1 rein lesend, intern ohne Billing und Werbung; kein öffentliches Kostenversprechen. LIVE standardmäßig ohne persistierte Energiedaten/Keys; persistenter SYNC nur nach explizitem Consent. Identität über Anlagen-UUID-Kontoanker und aktuellen Key-Scope gemäß angenommenem [ADR-008](008-kontoanker-anlagen-uuid.md); Auth gemäß [ADR-007](007-threat-model-auth.md).

## Begründung und Alternativen

Die Architektur wurde vom Nutzer verbindlich freigegeben. Eine vergleichende Auswahlbegründung für alle 17 ursprünglichen Entscheidungen wurde nicht mitgeliefert und wird nicht erfunden. Die gewählte Auslieferung bündelt Frontend und Backend; PostgreSQL trägt Persistenz und Jobs. Daraus folgen gemeinsame Prozessressourcen, externe Provider-Abhängigkeit und anspruchsvolle Tenant-/Consent-Grenzen.

## Technische Abhängigkeiten und offene Entscheidungen

EKD-Vertrag siehe Provider-Contract; Nutzungsrechte und UUID-Verhalten bei Eigentümerwechsel bleiben vor öffentlichem 1.0.0 offen. Versionen siehe ADR-005. Chi, Goose, oapi-codegen, Vue Router, Pinia, TanStack Vue Query, ECharts, vite-plugin-pwa und vue-i18n sind Empfehlungen, keine verbindliche Auswahl. DSL, Frequenzen, TTL, Retention und Qualitätsgrenzen durch weitere ADRs festlegen; die Baseline dabei nicht still ändern.

Verifikation und Folgearbeiten: [TRD-001](../trd/001-v1.md), [FEAT-001](../features/001-live.md), [TASK-001](../tasks/001-provider-discovery.md). Entscheidungshistorie: 30.11.2026 erstmals aus Nutzerspezifikation dokumentiert.
