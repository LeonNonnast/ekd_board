---
live_file: "unresolved: Hippocampus nicht verbunden; Live-Datensatz noch anzulegen"
---

# FEAT-001: Eigene Anlage sicher im Live-Modus analysieren

Status: geplant; Zielversion 0.1.0 als interner erster Slice, keine öffentliche Releasezusage.

## Nutzerwert

Ein Anlagenbesitzer meldet sich mit einem persönlichen EKD-Key an und sieht ausschließlich nachweislich autorisierte Anlagen sowie verfügbare aktuelle und historische Daten auf Anfrage.

## Abnahme

- Zwei autorisierte Keys desselben verifizierten Kunden ergeben dieselbe interne User-ID, auch bei parallelen Erstlogins.
- Anlagenwahl und Live-Ansicht verwenden bestätigte Daten und zeigen Datenzeit/Qualität; fremde und reduzierte Scopes geben keine unberechtigten Daten frei.
- Kein Login-Opt-in für Sync, keine persistierten Live-Keys/Energiedaten, sichere Session und Logout.
- SSE mit Reconnect und Scope-Entzug funktioniert; UI/Hilfe/Fehler vollständig DE/EN und mobil bedienbar.

Abhängigkeiten: [ADR-001](../adr/001-v1-baseline.md), [TRD-001 R01/R04–R06](../trd/001-v1.md). Erster unabhängig reviewbarer Task: [TASK-001](../tasks/001-provider-discovery.md). Weitere Implementierungstasks nach bestätigtem Vertrag und Threat Model ableiten. Feature erst mit vollständiger Abnahme erledigt.
