---
live_file: "unresolved: Hippocampus nicht verbunden; Live-Datensatz noch anzulegen"
---

# FEAT-001: Eigene Anlage sicher im Live-Modus analysieren

Status: teilweise implementiert (Anmeldung, Kontoanker, Live-SSE-/Refresh-Server); Browser-Messwertansicht und Historie offen. Keine öffentliche Releasezusage.

## Nutzerwert

Ein Anlagenbesitzer meldet sich mit einem persönlichen EKD-Key an und sieht ausschließlich nachweislich autorisierte Anlagen sowie verfügbare aktuelle und historische Daten auf Anfrage.

## Abnahme

- Zwei Keys mit demselben eindeutig zugeordneten Anlagen-Kontoanker nach ADR-008 ergeben dieselbe interne Konto-UUID; gespeicherte Daten erfordern zusätzlich bestätigte Kontinuität, auch bei parallelen Erstlogins.
- Anlagenwahl und Live-Ansicht verwenden bestätigte Daten und zeigen Datenzeit/Qualität; fremde und reduzierte Scopes geben keine unberechtigten Daten frei.
- Kein Login-Opt-in für Sync, keine persistierten Live-Keys/Energiedaten, sichere Session und Logout.
- SSE mit Reconnect und Scope-Entzug funktioniert; UI/Hilfe/Fehler vollständig DE/EN und mobil bedienbar.

Abhängigkeiten: [ADR-001](../adr/001-v1-baseline.md), [TRD-001 R01/R04–R06](../trd/001-v1.md). Erster unabhängig reviewbarer Task: [TASK-001](../tasks/001-provider-discovery.md). Servernachweis: [TASK-011](../tasks/011-live-sse.md), [ADR-019](../adr/019-live-sse-koordinator.md). Feature erst mit vollständiger Abnahme erledigt.

P4-T3-Implementierungsnachweis: [TASK-013](../tasks/013-jetzt-dashboard.md), [ADR-021](../adr/021-jetzt-native-tageswerte.md). Jetzt/S06 mit sichtbarkeitsgebundenem SSE, nativen Tagesreihen und Qualität, Flussliste, Abrufalter, Batterie/Geräten sowie kontogebundener Darstellung. Keine neue Migration oder Abhängigkeit; keine persistierten LIVE-Messwerte. Lokale Nachweise und verbleibende Freigaben stehen im Task.
