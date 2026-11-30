# ADR-027: Startseitenlayout und begrenzte Batteriebeobachtungen

Status: im Auftrag P6-T3 umgesetzt, 01.12.2026; Orchestrator-, Sicherheits- und KPI-Review ausstehend. Ergänzt ADR-006/009/024/026.

## Kontext

U49 verlangt gespeicherte Kartenreihenfolge mit gleichwertiger Tastaturbedienung. U22 darf nur den aktuellen Zustand beschreiben. Für U29 fehlen weiterhin bestätigte Sonnenuntergangsdaten (B06) und zeitliche Füllstandssemantik (B07/B04). Diese Evidenz darf eine neue Darstellung nicht ersetzen.

## Entscheidung

- Das vorhandene `preferences.homeLayout`-Array bestimmt Ein/Aus und tatsächliche DOM-Reihenfolge. Unbekannte alte Karten werden im Browser ignoriert, neue Karten angehängt. Doppelte IDs werden bei neuen Schreibzugriffen abgewiesen. Ziehen und explizite Auf-/Ab-Knöpfe verwenden denselben Pfad. Änderungen speichern sofort im autorisierten Konto; Fehler erhalten den zuletzt bestätigten Stand. Reset setzt das Array auf leer. Keine Messwerte im Browser-Storage.
- Standardreihenfolge: Heute, aktueller Überschuss, Batterie, Monat, Geräte; Batterie-Beobachtungen zusätzlich auf Wunsch bzw. im ausführlichen/Analyse-Preset. Karten ohne Messwerte bleiben aus der Startseite heraus und werden in der Anpassung mit Grund deaktiviert. Fehlende Werte beweisen keine Geräteabwesenheit.
- `flow.moment` stammt aus den beiden vollständigen gemeldeten Netzrichtungen. Einspeisung heißt Überschuss, Bezug heißt Netzbezug; widersprüchliche oder unvollständige Messungen bleiben unbekannt. Keine Behauptung, dass eingespeister Strom zwingend Solarstrom ist. Keine neue Providerabfrage und keine Prognose. Das Datenmuster-Angebot bleibt bis zum ausdrücklich autorisierten P7-Datenadapter unsichtbar.
- Batterie-Beobachtungen werden erst beim Öffnen geladen: der letzte abgeschlossene **Kalendermonat**, ausdrücklich mit Monatsname angezeigt, nicht fälschlich als rollierende 30 Tage. B05/B04 teilen genau eine SOC-Monatsanfrage. Das Backend wertet B05 pro lokalem Tag aus demselben flüchtigen Bundle aus, höchstens 31 Tage. DST ergibt 23/25 Stunden. Punktkalender, tägliche Textlabels und Tabelle zeigen gemeldete Grenzen und Qualität, keine Vollladezeit oder Sonnenuntergangsannahme. Die Anzahl vollständiger Tage kommt aus dem Backend. Unter sieben vollständigen Tagen wird keine Einschätzung angeboten. B04 bleibt ohne Zeit-Evidenz unbekannt; B06/B07 und Kauf-/Gesundheitsaussagen bleiben gesperrt.
- Kein automatischer Tages-Fanout, kein Wiederholungspolling der Monatsreihe. Kann der Provider keine brauchbaren Monatswerte liefern, bleiben die Ergebnisse unbekannt. Der P7-Aufbewahren-Slot ist vorhanden, aber zeigt keine unfertige Funktion an.
- Die öffentliche Definitionsantwort enthält die aktiven Definitionsschwellen. Die erweiterte Anlagenoberfläche nutzt B05-/E08-Vorgaben statt Browserkonstanten. Bestehende Prozentpaare bleiben kompatibel; zusätzlich sind gepaarte ganzzahlige Nachtminuten `nightStartMinute/nightEndMinute` (0..1439, verschieden) erlaubt. Fehlende Paare verwenden die jeweilige aktive Definition. Die Auswertung erhält die kontogebundenen Overrides mit Konfigurationshash. Reset löscht Overrides. Keine Anlagensteuerung.

## Alternativen

CSS-Reihenfolge verworfen, weil Tastatur und Screenreader sonst anders lesen. Einzelne Tagesrequests für einen ganzen Monat würden den Live-Betrieb verdrängen. Sonnenuntergang aus Solarleistungsnullen oder Abendfüllung aus unbestätigten Intervallen wäre unbelegt. Schwellen im Browser zu duplizieren widerspräche den versionierten Vorgaben.

## Konsequenzen

Keine Abhängigkeit, Migration, Pflichtvariable oder Railway-Änderung. Vorhandene Settings-/Preferences-Transaktionen und Scope-/Antwort-Fences bleiben wirksam. Der Auftrag ist bezüglich B06/B07 fachlich begrenzt; diese Lücke wird ausdrücklich dokumentiert, nicht durch erfundene Beobachtungen geschlossen. Budgetrechnung und lokale Gates: [TASK-020](../tasks/020-startseite-vertiefung.md).
