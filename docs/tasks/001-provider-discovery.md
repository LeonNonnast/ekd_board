---
live_file: "unresolved: Hippocampus nicht verbunden; Live-Datensatz noch anzulegen"
---

# TASK-001: EKD-Vertrag und Identitätsvoraussetzungen nachweisen

Status: offen. Feature: [FEAT-001](../features/001-live.md). Entscheidung: [ADR-001](../adr/001-v1-baseline.md). Anforderungen: [TRD-001 R01](../trd/001-v1.md).

## Ergebnis und Umfang

Separat reviewbarer Discovery-Commit mit versionierter Provider-Spezifikation, anonymisierten Beispielantworten und daraus abgeleiteten Contract-Tests unter contracts/providers/ und tests/fixtures/. Noch keine Auth-/Provider-Produktimplementierung. Kein echtes Kundenmaterial/Key im Repository oder Prompt.

## Akzeptanz

- Dokumentationsbefunde und autorisierte Live-Befunde getrennt mit Datum/Quelle erfasst; fehlende Evidenz ausdrücklich offen.
- Stabile authentifizierte Kunden-ID und Rechte je Key belegt oder als Release-Blocker festgehalten; keine improvisierte Ersatzidentität.
- Alle Kandidaten aus R01 auf tatsächliche Existenz/Semantik geprüft; Energie/Leistung, Einheiten/Vorzeichen, Zeit/Lücken/Resets, Geräte und Gesamtverbrauch dokumentiert.
- Auth/Scopes, Mehranlagen, Historie/Pagination/Retention/Korrekturen und kontoweite Limits/Retry-After geprüft; Sync-Frequenz nicht aus 60/h ableiten.
- Nutzungsrechte zur Anmeldung und Drittanbieter-Verarbeitung mit belastbarer Quelle oder offenem Freigabebedarf dokumentiert.
- Anonymisierte Fixtures und Contract-Teststrategie samt Testkonto-Voraussetzung und reproduzierbaren Befehlen vorhanden; keine unbelegten KPIs freigegeben.

## Test und Review

Aktuell keine Tests ausführbar und keine Provider-Evidenz vorhanden. Testnachweise nach Durchführung hier verlinken; Quellen-/Fixture-/Secret-Review im PR. Voraussetzungen: zugängliche Provider-Dokumentation und für Live-Nachweise autorisierter Testzugang. Keine Zugangsdaten im Chat anfordern. Nachfolger: Threat Model, Toolchain-/DSL-ADRs und Foundation-Tasks; deren Details erst bei Zerlegung anlegen.
