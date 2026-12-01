# ADR-029: Freiwilliges Aufbewahren und rückblickende Beobachtungen

Status: im beauftragten P7-T3-Umfang umgesetzt, 01.12.2026; Orchestrator-/Auth-/SQL-/KPI-Review und G07-Freigabe ausstehend. Grundlage: ADR-006/008/009/013/018/023/028, TRD-001 R04 und TRD-004 U22/U36–U40/U43/U60/U61.

## Kontext

Einwilligung, Importworker und bestätigter Keywechsel existieren. Die Oberfläche soll Aufbewahren freiwillig anbieten, den tatsächlichen Zustand erklären und den Widerruf unmittelbar erreichbar machen. Identität und bisherige Rechteprüfungen dürfen dadurch nicht abgeschwächt werden.

## Entscheidung

`/app/aufbewahren` ist S11, `/app/schluessel` der ausdrücklich bestätigte Keywechsel aus der laufenden Sitzung. Einwilligungstexte kommen ausschließlich aus der versionierten API, mit explizitem Accept-Language. Vorher/Nachher sind am Desktop nebeneinander, auf schmalen Geräten untereinander. Die Zustimmung ist nicht vorausgewählt, beide Aktionen haben dieselbe Gestaltung. Monatsfortschritt und Pausen stammen aus `/sync-status`; Statusabrufe erfolgen nur bei sichtbarer Seite. Beenden zeigt die vorausgewählte sofortige Messwertlöschung samt Folge. Abmelden lässt Consent und Worker unverändert und erklärt das bei aktivem Aufbewahren.

Der servereigene `preferences.value.loginCount` zählt erfolgreiche autorisierte Anmeldungen atomar in derselben Transaktion wie die neue Sitzung. Bestätigter Keywechsel zählt nicht als erneute Anmeldung. Kein Zähler im Browser-Storage, kein Zählen durch GET oder isoliertes LIVE. Kein neues relationales Schema: JSONB-Präferenzen sind dafür bereits vorhanden. Die OpenAPI-Eigenschaft ist readOnly. Auch der SQL-Präferenzschreibpfad übernimmt den Zähler aus der aktuellen Zeile, damit ein anderer Prozess keinen zwischenzeitlichen Login zurücksetzt. PUT übernimmt den bisherigen Zähler und lässt eine bestehende 90-Tage-Ablehnung nicht durch veraltete Tabs verkürzen. Eine neue Ablehnung setzt die Frist auf Serverzeit plus 90 × 24 Stunden; die Clientuhr bestimmt nicht die persistierte Frist. Die Karte erscheint ab Zähler 2; ein anlassbezogener Hinweis bei Woche/Monat/Jahr/Vergleich und der dauerhafte Einstieg unter Mehr sind unabhängig davon erreichbar. Ablehnung blendet Karte und Verlaufshinweis aus, nicht den freiwilligen Einstieg unter Mehr.

Vor Einwilligung liefert `/sync-status` bei deaktiviertem Aufbewahren einen ausdrücklich als Planung bezeichneten Aufwand: gleicher Suchhorizont wie der Worker, abgeschlossene lokale Tage im laufenden und zwölf vorherigen Monaten, alle berechtigten Anlagen, bis zu fünf Requests pro Tag (Scope, Inventar, drei mögliche Historienströme). 44 Requests/h bleiben nach Live-Reserve; gegenwärtiger Verbrauch und Konto-Sperre werden berücksichtigt. Das ist der Fall mit allen Datenarten, keine Zusage vorhandener Geräte, Provider-Historie oder Abschlussfrist. Während des Imports gilt weiterhin die beobachtete Restzeitschätzung aus ADR-028, ohne Fortschritt bzw. bei Pause unbekannt. Keine zusätzlichen Provideraufrufe für die Planung.

Das Schlüsselablaufdatum kommt aus `/me`, nie aus einem geschätzten Sechsmonatsabstand. Ab 14 Tagen wird auf den Wechsel verlinkt. Fremde, disjunkte Anlagenrechte beim explizit bestätigten Wechsel liefern den bereits vereinbarten Code `account_mismatch` und den Konflikttext. Reduzierte/überlappende Scopes behalten den Kontinuitätsschutz. Der alte Zugang wird weiter frisch geprüft; bei bereits ungültigem Alt-Key gibt es keinen neuen Recovery-Pfad. Frühzeitiger Wechsel bleibt daher nötig (ADR-008/018). Dies ist keine Freigabe zur Übernahme durch gleiche Anlagen-UUIDs allein.

### Beobachtetes Einspeisefenster

U22 bekommt mit aktivem Aufbewahren eine bedarfsgeladene Beobachtung des letzten abgeschlossenen Monats. Keine Behauptung über Sonnenschein, Energieherkunft, Geräte-Eignung oder Zukunft. Neue versionierte Definition `O01@1`, Katalog nun 29 Definitionen. `observedWindow(energy, 7.0, 0.6)` ist ein begrenztes, generisches DSL-Primitiv (Kernelversion 3, DSL bleibt `cel-kpi/v1`). Es liefert einen Stundenbereich `h/range`, keinen Frontend-Rechenweg:

- Vollständige lokale Stunden je Kalendertag; native Intervalle werden nicht aufgeteilt. Die doppelte Stunde im Herbst zählt auf demselben lokalen Tag zusammen, die fehlende Frühlingsstunde erzeugt keine Messung.
- Je Uhrzeit mindestens sieben vollständig gemeldete Tage. Auswahl des höchsten Anteils von Stunden mit positiver Einspeisung, mindestens 60 Prozent; bei Gleichstand die früheste Uhrzeit. Beide Grenzen stehen als überprüfte Konstanten in der versionierten Formel. Mindestens 95 Prozent Intervallabdeckung entsprechend der Definition. Kein Befund bleibt unavailable.
- Ausschließlich abgeschlossene Beobachtung, explizite Zeitzone/Zeitraum/Datenstand/Definitionsversion und Hash. Begrenzung auf höchstens 367 × 24 Stunden und die bestehenden AST-, Speicher-, Laufzeit- und Arbeitslimits; kein I/O im Kern. Bestehende Definitionen bleiben unverändert, positive/negative Testvektoren werden beim Import ausgeführt.

Die Batterie-Beobachtung erlaubt mit aktivem Aufbewahren Monatsnavigation bis zwölf Monate zurück; je Benutzeraktion ein Monatsabruf, keine Tagesfanouts. B04-Mittelwert und B06/B07 bleiben ohne fachliche Evidenz gesperrt.

## Alternativen

Ein zusätzlicher Anmeldezähler im Browser wäre manipulierbar und nicht kontogebunden. Ein neues Tabellenfeld ist für den vorhandenen Präferenzspeicher unnötig. Ein Popup oder vorausgewähltes Opt-in widerspricht U36/U37. Zeitfenster aus Frontend-Rechnung würden die dynamische KPI-Architektur umgehen. Wetter- oder Zukunftsaussagen sind durch die Messwerte nicht belegt.

## Konsequenzen und Nachweise

Keine Migration, neue Abhängigkeit oder neue Pflichtvariable; keine Railway-Änderung. Aufbewahren benötigt weiterhin den vorhandenen `CREDENTIAL_MASTER_KEY` und den vorhandenen Worker. Neue Definitionen müssen bei explizit verwaltetem Registry-Manifest zusätzlich importiert/aktiviert werden; der eingebettete Startkatalog enthält O01. Rollback entfernt die UI-/Definitions-Erweiterung, widerruft aber keine bereits erteilte Einwilligung und löscht keine Nutzerdaten. Widerruf bleibt über die bestehende API möglich.

Das ausschließlich mit Build-Tag `e2e` verfügbare HTTPS-Testprogramm nutzt nun den echten Worker mit synthetischen Credentials und disposable PostgreSQL. Sein zusätzlicher authentifizierter Test-Endpunkt liefert ausschließlich kontogebundene Bestandszähler, um Löschung und ausbleibende spätere Commits nachzuweisen. Kein Produktionsendpunkt. Der Simulator kennt eine ausdrücklich synthetische Keywechsel-Variante mit gleichem Scope; das ist keine EKD-Evidenz.

Prüfungen: [TASK-023](../tasks/023-aufbewahren-oberflaeche.md). Öffentliche Aktivierung setzt weiterhin die Betriebsnachweise aus ADR-013/G07 voraus (insbesondere Löschbetrieb und Restore-/Widerrufsabgleich). Keine Betriebs-, Rechts- oder Deploymentfreigabe durch diesen Implementierungslauf.
