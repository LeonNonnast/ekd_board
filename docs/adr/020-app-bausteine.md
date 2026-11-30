# ADR-020: Lokale App-Bausteine und Darstellungstokens

Status: implementiert im beauftragten P4-T2-Umfang, 30.11.2026; Orchestrator-Review ausstehend. Grundlage: ADR-005/006/015 und TRD-004 U01/U04/U05/U15/U17/U18/U44–U47/U51/U53–U58.

## Kontext

Spätere Ansichten benötigen dieselben ehrlichen Zahlenzustände, Navigation, Statushinweise und zugänglichen Erklärfenster. Berechnungen und Berechtigungsprüfung verbleiben auf dem Server. Unfertige Ziele dürfen nicht in der Produktnavigation erscheinen.

## Entscheidung

Lokale Vue-Komponenten in `web/src/components/app/`, ohne neue Abhängigkeit oder CLI. `AppShell` erhält freigegebene Ziele (Standard ausschließlich Jetzt), Anlagen und Darstellungspräferenz über Props. Vier mögliche Ziele mit SVG-Icon und Text; Navigation unter 768 px unten, darüber links. Auswahl/Umbenennen/Reconnect sind Events für die aufrufende Seite. Hilfeslot mit vorhandener AuthHelp als Standard oben rechts. Konto-Persistenz der Darstellung schließt die spätere Einstellungsseite an; die Bausteine schreiben keinen Browser-Speicher.

`StatusBand` wählt genau einen Zustand in folgender Priorität: offline → Hersteller nicht erreichbar → Abrufpause → veraltet → Schlüssel läuft ab → Aufbewahren pausiert. Das gewichtet die unmittelbar fehlende Verbindung vor Folgeproblemen. Nur ein Wechsel des ausgewählten Zustands wird höflich angesagt, niemals ein Countdown-Tick. Der serverseitige Wiederaufnahmezeitpunkt steuert die aufgerundete Minutenzahl (Minimum 0), kein Frontend-Abrufbudget und kein Erfolgsversprechen. Veraltet/Schlüsselablauf stammen vom Aufrufer, nicht aus erfundenen Zeitgrenzen. Offline basiert auf Browser-Ereignissen und ist nur ein Verbindungshinweis, kein Nachweis der Erreichbarkeit von EKD. Reconnect-Event fordert den verantwortlichen Datencontroller zum Neuversuch auf. Messwerte und Abrufzeit verbleiben in dessen flüchtigem, scopegebundenem Zustand; kein Offline-Cache. Der Baustein erzeugt keine Messwerte oder Zeitstempel.

`Value` nutzt ausschließlich serverseitigen Qualitätsstatus. Nicht endliche, fehlende, ungültige oder nicht verfügbare Werte ergeben „– kein Messwert“. Teilwerte bekommen Symbol und „mindestens“. Formatierung nach U04 mit Intl und positiven Beträgen, Richtung ausschließlich als Beschreibung vom Aufrufer. Keine Einheitenumrechnung, Energieintegration, Formel oder Qualitätsableitung im Browser.

`Explainer` zeigt drei Abschnitte mit bereits lokalisierten Backend-Feldern als Text, kein HTML. Native `dialog.showModal()` liefert den inerten Hintergrund; eine explizite Tab-Schleife hält den Fokus auf dem einzigen bedienbaren Element (Schließen; Backend-Felder sind reiner Text), Escape/Schließen/Wischen schließen und geben den Fokus zurück. Mobile Sheet, ab Tablet ein rechts ausgerichtetes Erklärfenster. Eindeutige IDs über Vue `useId`. `ErrorCard` verwendet die vorhandene zentrale Fehlerabbildung und SupportDetails (nur Code, geprüfte Anfragenummer und Uhrzeit); primäre Aktion als Event. Keine pauschale assertive-Ansage außerhalb des Loginablaufs.

Skelettgrößen (`app-size-value/card/flow`) werden von Lade- und Zielcontainer gemeinsam verwendet; intrinsische Mindesthöhen statt fixer Höhe ermöglichen 200 % Schrift. Nach 3 s Ladehinweis, nach 15 s Abbrechen/Erneut als Events. Keine Fantasiewerte oder Animation. Die bestehenden globalen Reduced-Motion-Regeln bleiben wirksam.

`tokens.json` ist die Farb-/Musterquelle. `lint:contrast` prüft Text und Sekundärtext gegen beide Flächen mit 4,5:1 sowie alle Grafikrollen mit 3:1 in hell/dunkel, und vergleicht generiertes CSS byteweise. Erzeugung: `npm run lint:contrast -- --write`. Auto folgt ausschließlich dem Betriebssystem, explizite Themes überschreiben es. SVG-Strichmuster sind getrennte Rollen; Charts müssen sie zusammen mit Beschriftungen verwenden.

`/app/_bausteine` wird ausschließlich bei Vite DEV oder explizitem Modus `test` importiert. Produktions-Build enthält weder Route noch Storyboard-Chunk. Das E2E-Startskript baut ausdrücklich `--mode test`, bevor es den Go-TLS-Simulator einbettet. Kein privater API-Abruf auf der Storyboard-Seite.

## Alternativen

Neue UI-/Fokusbibliothek: unnötiger Dependency-/Lizenzumfang; native Dialogfunktion deckt die kleine Anforderung ab. Immer sichtbare zukünftige Navigation: widerspricht Nutzervorgabe. Persistenz von Theme/Messdaten im localStorage: widerspricht Kontohoheit bzw. LIVE-Regeln.

## Konsequenzen

Keine API-/SQL-/Provideränderung. Seitencontroller bleiben für Scope-Fencing, letzte Abrufzeit, SSE-Neuverbindung nach drei Fehlschlägen, Konto-Persistenz und Aktionen verantwortlich. Keine Freischaltung von Verlauf/Geld/Mehr in der vorhandenen Ankunftsseite. Nachweise und Grenzen: [TASK-012](../tasks/012-app-bausteine.md). Manuelle Screenreader- und Usability-Prüfung bleibt Teil der V1-Abnahme.
