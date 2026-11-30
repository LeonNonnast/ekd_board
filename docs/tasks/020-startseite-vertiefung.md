# TASK-020 – P6-T3 Startseite und Vertiefungen

Status: lokal implementiert und geprüft, 01.12.2026; Orchestrator-/Sicherheits-/KPI-Review ausstehend. U29 bleibt bezüglich B06/B07 fachlich begrenzt.

Grundlage: TRD-004 U22/U23/U29/U31/U49/U62, ADR-006/009/024/026/027. Kein Commit, Push, Deployment oder EKD-Live-Zugriff durch diesen Task.

## Umsetzung

Kontogebundene Kartenreihenfolge, Drag-and-drop und Auf-/Ab-Knöpfe, Ein/Aus, Reset und unmittelbares Speichern; DOM-Reihenfolge entspricht der Darstellung. Unbekannte Geräte werden nicht als abwesend behauptet. Aktueller Netzrichtungssatz aus dem Backend ohne zusätzlichen Abruf. Muster bleiben hinter der fehlenden P7-Datenquelle verborgen.

Batterie-Beobachtungskarte auf Wunsch und als aufklappbarer Verlaufsabschnitt: ein ausdrücklich benannter abgeschlossener Kalendermonat, tägliche B05-Auswertung im Backend mit Punkt-/Text-/Tabellenansicht, vollständige Tage und Wochenschwelle. B04 wird im selben SOC-Bundle angefragt, ohne bestätigte Zeitsemantik nicht als Mittelwert ausgegeben. B06/B07 bleiben gemäß ADR-024 fachlich gesperrt. Geladen/entladen stehen weiterhin im vorhandenen Energieabschnitt des Verlaufs; die Beobachtungskarte löst dafür keinen zweiten Work-Abruf aus. Keine Aussage zu Batteriegesundheit, idealer Größe oder Kaufempfehlung.

Mehr → Meine Anlage → Erweitert: Batterie-Prozente und lokales Nachtfenster aus aktiven Definitionsvorgaben; gepaarte Validierung, Speichern und Reset. Bestehende Prozent-Einstellungen sind kompatibel, fehlende Paare nutzen weiterhin Definitionsvorgaben.

## Budgetrechnung gemäß ADR-009

Bei leerem Cache: Öffnen der Beobachtungen = **1 × history/stateOfCharge, period=month**, Resolution 15m; B05 und B04 benötigen denselben Kind-/Scope-Abruf. Tageskalender und Vollständigkeitszählung entstehen aus derselben Antwort, **0 zusätzliche Providerrequests** für bis zu 31 Tage. Definitions-/Settings-/Preferences-API lesen nur lokale Daten. Kein Abruf vor Öffnung, kein Polling, kein täglicher Fallback. Unbrauchbare oder nicht unterstützte Monatsdaten bleiben unbekannt. Ein erneutes Öffnen im selben Komponentenleben nutzt die geladene Antwort; autorisierte RAM-Caches und das Konto-Budget gelten bei erneuter Navigation wie bisher.

Ein-Anlagen-Planfall aus ADR-009: 30 Live + 12 Tagesdetail + 4 Scope + 2 Login/Aktion + **1 Monats-SOC = 49/h**, 1 Platz frei. Drei Anlagen: 30 Live + 9 Tagesdetail + 4 Scope + 2 Login/Aktion + **3 Monats-SOC = 48/h**, 2 frei. Weitere Tabs/Keys/Aktionen/Retries/304 erhalten **kein Zusatzbudget**; der bestehende atomare 50er-Zähler verzögert/stoppt sie. 10 Provider-Reserve werden nicht verplant. SOC-Monatsantwort darf native Auflösung haben; fehlende Tagesabdeckung zählt nicht als voller Tag. Kein 30-/31-Request-Fanout. P7-Retention-Angebot bleibt ein leerer Slot, bis Consent und Datenadapter vorhanden sind.

## Nachweise

Tests: synthetische Monats-SOC-Reihe für März/Oktober mit 23-/25-Stunden-Tagen und Lücke, Netzrichtungen einschließlich fehlender/widersprüchlicher Messungen, Schwellenpaare/Nachtgrenzen, Layout-Normalisierung; echte PostgreSQL-Tests für Konto-/Scope-Isolation. Browser: Logout/Login-Persistenz, Tastatur-/Ziehreihenfolge, Reset, ausgeblendete datengrundlagenlose Karten, Monatsrequest, Schwellenpersistenz und Axe; Screenshots 360/768/1280 px sowie iPhone/Pixel.

### Tatsächlich ausgeführte Gates

Alle Node-/Make-Läufe mit dem vorgegebenen Node-24-Pfad (v24.22.1). Keine System-/Railway-Konfiguration verändert.

- `make format-check lint vet test web-check`: bestanden; abschließend nach den letzten Ergänzungen erneut `make format-check lint vet test` bestanden. Go-Lint: 0 Befunde; Go-Race-Tests einschließlich März/Oktober, laufendem Tag mit vorausgefüllten Zukunftswerten und wirksamem Nacht-Override bestanden. ESLint: keine Fehler, Vue-Stilwarnungen bleiben.
- `make test && make web-check && make build`: abschließend **Exit 0**. 74 Web-Unit-Tests in 10 Dateien, Typprüfung, QR, i18n, Kontraste, Bundle-Trennung und Produktionsbuild bestanden. `bin/server` enthält wieder den Produktionsbuild nach E2E.
- `make postgres-test`: **Exit 0**, echte disposable PostgreSQL-Datenbank, Auth-/Scope-/Settings-/Registry-/Budget- und Migrationsprüfungen. Kein Zugriff auf eine Produktivdatenbank.
- `cd web && npm run lint:i18n && npm run test:e2e`: abschließend **82/82 bestanden** in einem vollständigen Standardlauf (4,3 Minuten, ein Worker, keine erhöhten Timeouts). Enthalten: Reihenfolge per Tastatur und Ziehen, tatsächliche DOM-Reihenfolge, Fokus, Reset, Logout/Login und anderes Konto, Speichern bei Serverfehlern, genau eine Monats-KPI-Anfrage, Schwellenpersistenz und Axe. Screenshots unter `web/test-results/depth-*/`: Hell/Dunkel bei 360/768/1280 px sowie iPhone 13/Pixel 7; visuell geprüft. Weitere bestehende E2E prüfen 200-%-Text, SSE-Nachfrage, Auth, Offline-Demo, Verlauf und Geld.
- `make openapi-lint`: bestanden. `make generate-check`: Reproduktion **bytegleich**, anschließend erwartetes **Exit 2** des Make-Aufrufs wegen des unveränderten `git diff --exit-code` für die gewollten uncommitteten Go-/TS-/Demo-Generatänderungen. Dieses Git-Gate ist ausdrücklich noch rot; nach gemeinsamem Orchestrator-Commit erneut ausführen. Kein Gate umgangen und kein Commit versucht.
- `make vuln`: keine Schwachstellen. `npm ci` meldet 0 Schwachstellen im Web-Graphen. `python3 scripts/licenses.py && git diff --exit-code -- docs/licenses`: bestanden, 401 Lizenzdatensätze, keine Notice-/Dependency-Änderung. Änderungsbezogener Credential-Mustercheck über 33 Dateien ohne Befund (synthetische Simulator-Schlüssel explizit ausgenommen); `git diff --check` ohne Befund.

Der erste neue E2E-Lauf deckte einen irreführenden Strompreis-Bestätigungstext im Schwellenformular auf; dieser lautet jetzt schlicht „Gespeichert.“. Der erste Gesamtlauf deckte eine leere Statusmeldung der Anpassung auf, die bestehende Live-Tests als Ladezustand erkannten. Die Meldung wird nur bei Inhalt erzeugt; anschließend besteht der vollständige Lauf. Keine Tests deaktiviert oder Assertions gelockert. Die neue Engine-Prüfung benötigt wie die Produktion eine explizite Konfigurationsversion für Overrides; der synthetische Kontext enthält sie.

Bekannte Build-Warnung: separater ECharts-/History-Chunk über 500 kB; Start/PWA bleiben davon getrennt. Node meldet weiterhin DEP0169. Kein GitHub-CI-, Staging-, Deployment- oder G07-Nachweis behauptet.

## Offene Grenzen

B06/B07 benötigen unverändert fachliche Evidenz; keine erfundene Sonnenuntergangs-/Abendzählung. Der sichtbare Zeitraum ist ein Kalendermonat statt rollierender 30 Tage, um bei einem belegten Monatsabruf zu bleiben. Kein aktiviertes Aufbewahren-Angebot vor P7. G07 und externe 1.0.0-Blocker (EKD-Nutzungsbedingungen, UUID-Eigentümerwechsel) bleiben offen.
