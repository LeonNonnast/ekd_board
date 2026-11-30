# ADR-010: Produktvertrag, Codegenerierung und Spec-Lint

Status: angenommen für den beauftragten P2-T4-Umfang, 30.11.2026; Orchestrator-Review offen.

## Kontext

TRD-001 R05/R06 und TRD-004 U05/U44/§8 benötigen einen vollständigen eigenen V1-Vertrag vor der Fachimplementierung. Die unveränderte EKD-Spec und deren bekannte Lint-Befunde bleiben separat. Kein Providerzugriff, Auth- oder Datenmodell-Spike in dieser Änderung.

## Entscheidung

OpenAPI **3.0.3**: native Unterstützung durch den in ADR-005 gepinnten oapi-codegen **2.9.0**; 3.1 würde ohne Produktnutzen zusätzliche Konvertierung und abweichende Nullable-Semantik verlangen. `api/openapi.yaml` ist die Quelle, Go-Config und strenge Redocly-Config liegen daneben. Alle 20 Operationen sind unter `/v1` definiert.

- Go: oapi-codegen 2.9.0 (Apache-2.0), `models`, `chi-server`, `strict-server`, gesperrter Toolgraph in `tools/codegen/go.mod`/`go.sum`; generiert nach `internal/api/gen`. Runtime **1.9.1** (Apache-2.0), transitiv go-jsonmerge **2.0.0** (MIT), google/uuid **1.6.0** (BSD-3-Clause), in Produkt-go.mod/go.sum gepinnt. chi bleibt 5.5.0.
- TypeScript: **openapi-typescript 7.13.0** (MIT), nur Entwicklung, erzeugt `web/src/api/gen/schema.ts`. Kein zusätzlicher Fetch-Client vor der Anbindung; bestehender Browser-Fetch kann mit diesen Typen arbeiten. openapi-fetch bleibt ungewählte Alternative.
- Spec-Lint: **@redocly/cli 2.86.0** (MIT), recommended-Regeln plus Fehler für ungenutzte Komponenten und fehlende Operationsbeschreibung. Keine unterdrückten Befunde. Proprietärer Lizenzhinweis mit Impressums-URL, keine Open-Source-Lizenz für das Produkt. Version 1.34.5 aus ADR-014 wurde wegen anfänglicher Audit-Befunde im isolierten Toolgraph nicht übernommen.
- Invarianten: **js-yaml 4.3.2** (MIT) liest die Spec für URL-Credential-Verbot, vollständige Security-/CSRF-/no-store-Deklarationen und exakte Fehlercode-Gleichheit zu TRD-004 §8.1. npm-Tools liegen getrennt vom Frontend in `tools/openapi`, mit exakt gepinnten Direktversionen und vollständigem Lockfile. Sie werden nicht ausgeliefert.

Versionen/Lizenzen über Registry-Metadaten und mitgelieferte Lizenztexte geprüft. [Go-Generator-Konfiguration](https://github.com/oapi-codegen/oapi-codegen/blob/main/docs/configuration.md), [TS-CLI](https://openapi-ts.dev/cli), [Redocly-Regeln](https://redocly.com/docs/cli/rules/). Die Lizenzinventur umfasst auch die separaten Toolgraphs. argparse ist dort unverändert unter Python-2.0 enthalten: Nutzung und Weitergabe mit erhaltenen Hinweisen zulässig, kein Copyleft auf Anwendungscode; der mitgelieferte vollständige Lizenztext wird bewahrt. Bei type-fest (MIT OR CC0-1.0) wird MIT gewählt; beide mitgelieferten Texte bleiben erhalten.

Geldwerte und Tarife als Dezimalstrings in ct bzw. ct/kWh. Andere Werte number|null mit expliziter Einheit, quality und gemeinsamer Coverage. UTC mit Z, lokale Grenzen Europe/Berlin, halb offene Intervalle. SSE: `event`/`id`/JSON-`data` mit vier diskriminierten Eventschemas; das text/event-stream-Schema beschreibt jeweils JSON-data, nicht Framingbytes. Reconnect liefert immer Snapshot; sichtbarer Client öffnet und schließt die Verbindung als Nachfrage-Lease. Keine zusätzliche Hintergrundroute.

CSRF gemäß Auftrag: fester `X-CSRF-Protection: 1` zusätzlich zu ADR-007-Origin/Fetch-Prüfung, auch bei Login. Kein Double-Submit und kein Secret-Bootstrap. Bestätigter Keywechsel verwendet POST Login mit `confirmKeyChange=true` aus bereits autorisierter Sitzung und erneuter Scope-Prüfung; sonst kein Altdatenzugriff. Persistente Einstellungen sind für isoliertes LIVE gesperrt. Consent enthält versionierte, serverseitig angebotene Bedingungen; konkrete Frequenz/Retention entscheidet ADR-013 vor Sync-Implementierung, keine voreiligen Defaults.

## Alternativen

OpenAPI 3.1 oder manuelle Go-/TS-Typen erhöhen hier Abweichungsrisiken. Ein Laufzeit-Spec-Validator ist für inerte Stubs unnötig und wird vor P3 nicht eingeführt. Generator-Transportdekodierung allein ist keine vollständige Schema-/Security-Validierung; P3 muss die Guards und Eingabeprüfung implementieren.

## Konsequenzen

`make api-tools` installiert den gesperrten npm-Toolgraph. `make generate`, `make openapi-lint`, `make generate-check` sind CI-Gates. Generate-check vergleicht zusätzlich vor/nach byteweise, damit auch noch nicht gestagte neue Artefakte geprüft werden; danach `git diff --exit-code` für die Generatverzeichnisse. Kein Schreiben nach `.git`. Änderungen an bereits versionierten Generaten müssen vor einem sauberen Git-Diff-Check vom Orchestrator committet werden.

501-Stubs implementieren das gesamte strikte Go-Interface. Transportfehler liefern das einheitliche JSON-Fehlerschema ohne interne Meldungen; keine Daten-/Provideraktionen. UI-Funktionen bleiben unverändert. Fachliche Auth-/Tenant-/SSE-/KPI-Tests folgen mit der Implementierung, nicht durch diese Typen vorgetäuscht. Nachweis: [TASK-006](../tasks/006-api-contract.md).

## P3-T4: Browser-Transport

`web/src/api/client.ts` bindet die generierten P2-T4-Operationen/-Schemas an Same-Origin-fetch mit `no-store`, festen CSRF-Headern und unterbundenen Redirects. Keine zusätzliche Transportabhängigkeit. TanStack Vue Query 5.108.4 (bereits ADR-005) verwaltet nur Antwortdaten; Login läuft außerhalb von Query/Mutation-Caches. Der Schlüssel bleibt im lokalen DOM-Feld bis zum Absenden und wird vor dem ersten Request geleert. Fehler werden ausschließlich über `web/src/ux/states.ts` übersetzt. Neue Auth-Routen: `/app/anmelden`, Alias `/app/login`, `/app/anlagen`, `/app/jetzt` als Ankunft ohne Messwerte. QR-/Browser-Testwerkzeuge: ADR-011.
