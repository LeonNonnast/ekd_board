# TASK-018: P6-T1 Verlauf (S07)

Status: implementiert und lokal geprüft; Orchestrator-Review ausstehend. 30.11.2026. Auftrag: TRD-001 R06; TRD-004 U24–U28, U29 (Abschnitt), U30, U44, U50, U53–U56. Entscheidungen: [ADR-025](../adr/025-verlauf-native-intervalle.md).

## Umsetzung

- Autorisierte Route `/app/verlauf`, erreichbar über Jetzt-Navigation. Gemeinsamer Anlagencontroller, interne Anlagenwahl im History-State auch beim Navigationswechsel. Keine Messwerte in TanStack-/Browser-Storage. URL ausschließlich `period` und kanonisches lokales `date`.
- Tag/Woche/Monat/Jahr, Pfeile, zusätzliche Wischgeste und Kalender-Sheet. Zukunft gesperrt; ungültige Daten normalisiert. Native 23/25-Stunden-Tage ohne Sonderwarnung.
- Fazit ausschließlich API-Template/-Werte. Tag als native Stundenkurve, sonst native Energiebalken, Solarstrom/Verbraucht zuerst. Zusätzliche vorhandene Kanäle wählbar. Tokenfarben und Strichmuster/Decals, ARIA, Touch-/Tastaturregler, Diagrammzoom und Tabelle (48 Zeilen je Seite) mit tatsächlichen Intervallgrenzen.
- Fehlende Intervalle schraffiert, unbekannte Werte bleiben unbekannt, gemessene Null bleibt Null. Summen mit Backendqualität und „mindestens“. Energie-, Batterie- und Gerätekarten nur mit gültigem Summenwert; Erklär-Sheets verwenden lokalisierte Backendtexte, Version/Hash, Zeitraum, Zeitzone und Datenstand.
- Vorzeitraum/Vorjahr über separate, nacheinander geladene Series-Antworten; gestrichelte Vergleichslinien, API-Vergleichssatz und eingeschränkte Aussage bei Messlücken. Fehlende Hardware in beiden Zeiträumen zählt nicht als Vergleichslücke. Kein Prozentvergleich im Browser. „Genauer ansehen“ lädt verfügbare, nicht bereits als Summenkarte gezeigte KPI-Ergebnisse auf Nachfrage.
- Leere Zeiträume mit nutzerinitiierter Rückwärtssuche nach einem verfügbaren Tag, sieben Tage je Betätigung, keine Hintergrundsuche. Danach „Weitere Tage prüfen“. Jede Suche und jeder Vergleich unterliegt unverändert dem gemeinsamen Serverbudget.
- Request-Abbruch und Generation verhindern späte Übernahmen beim Zeitraumwechsel; Scope-/Sitzungsfehler leeren private Ergebnisse. Diagramm, ResizeObserver und Media-Listener werden entsorgt. Ein unbefüllter Retention-Slot bereitet ausschließlich die spätere P7-Integration vor.
- ECharts bleibt im dynamischen History-Chunk. Der Service Worker lädt den Chart-Chunk ebenfalls nicht vor. `npm run check:bundle`, eingebunden in `make web-check`, prüft den statischen Startimportgraphen sowie die SW-Liste anhand des tatsächlich gebauten ECharts-Runtimemarkers und meldet Byte-/gzip-Größen.

Keine neue Abhängigkeit, Migration, SQL-/Auth-Serveränderung oder Pflichtvariable. Keine Railway-Änderung, kein EKD-Live-Zugriff, keine Schlüsseldatei gelesen, kein Commit/Push/Deployment. ECharts 6.1.0/Apache-2.0 samt zrender-Hinweisen bereits durch ADR-005 und `docs/licenses/THIRD_PARTY_NOTICES.txt` abgedeckt.

## Verifikation

Node 24.22.1 über den verbindlichen Orchestrator-PATH; Go 1.27.4. Abschließende Befehle erfolgreich (Exit 0):

| Befehl | Nachweis |
|---|---|
| `make format-check lint vet test` | gofmt, Go-/Web-Lint, vet und Go-Race-Tests bestanden; nach abschließendem Produktionsbuild erneut geprüft |
| `make web-check` | npm ci, QR, Typecheck, Lint, DE/EN, Kontraste, 58 Unit-/Komponententests, Produktionsbuild und Bundlecheck bestanden |
| `cd web && npm run lint:i18n && npm run test:e2e` | abschließend 66 Tests bestanden, 3,3 min; echte Auth, eigener TLS-Server und disposable PostgreSQL |
| `make build` | Vue-Produktionsbuild und eingebettetes Go-Single-Binary erfolgreich |
| `cd web && npm run check:bundle` | nach Produktionsbuild erneut bestanden; ECharts außerhalb statischer Startimporte und SW-Precache |
| `make vuln` | keine Go-Schwachstellen gefunden |
| `git diff --check` | keine Whitespacefehler |

Produktionsartefakt: `History-BzXmg9XD.js` **568.341 Bytes**, gzip **191.740 Bytes**; Einstieg **226.796 Bytes**, gzip **79.770 Bytes**. ECharts-Runtimemarker ausschließlich im separaten, dynamisch geladenen Verlauf-Chunk. Vites Warnung für Chunks über 500 kB bleibt sichtbar; kein erhöhtes Warnlimit. E2E weist zusätzlich nach, dass Landing und Jetzt den History-Chunk nicht anfordern und die SW-Liste ihn nicht enthält. Vorhandene Vue-Formatwarnungen sind nicht als Fehler konfiguriert; keine Gate-Konfiguration abgeschwächt.

Bereits nachgewiesen: `make web-check` mit 58 Unit-/Komponententests, DE/EN, Kontrasten, Build und Bundlecheck; `make format-check lint vet test`; `make vuln` ohne Befund. Ein vollständiger E2E-Lauf mit 66 bestandenen Tests (3,1 min) prüfte die Integration einschließlich echter Auth und disposable PostgreSQL. Die anschließende visuelle Sichtung fand Ziffernumbrüche im Kalender bei 200 % Schrift; Schriftgröße berücksichtigende Mindestbreiten und ungeteilte Beschriftungen beheben diese. Die korrigierten Ansichten wurden in der abschließenden Gesamtrunde erneut geprüft und bei 360/768/1280 px visuell gesichtet.

Neue Browserfälle: 320/360/768/1280 px, iPhone 13 und Pixel 7; Hell/Dunkel, 100/200 % Schrift, Reduced Motion, Overflow, axe, Tastatur zur Tabelle, Kalender/Escape/Fokus-Rückgabe. Simulator-Lückentag, beide DST-Tage (29.03./25.10.2026), leerer historischer Tag, alle vier Zeiträume, API-Detailerklärungen, DE/EN, serieller Vergleich, fehlende Hardware ohne falschen Lückenvorbehalt, URL-Normalisierung, private Werte nach Scopefehler entfernt. Screenshots unter `web/test-results/history-*/` (ignoriert), einschließlich Überblick und Kalender im Geräteviewport.

Die ersten gezielten Läufe fanden die tatsächlich leere Kanalbestückung der Anlagenliste, einen fehlenden Tabellen-Übersetzungsschlüssel und einen beim Zeitraumwechsel nicht erneuerten Detail-Abbruchcontroller. Behoben und erneut geprüft. Ein erneuter vollständiger Zwischenlauf endete nach 42 bestandenen Tests mit Signal 143 und wird nicht als vollständiger Erfolg gewertet. Ein gezielter Zwischenlauf wurde nach bekanntem Übersetzungsfehler abgebrochen; ein parallel gestarteter Zwischenlauf traf kurz auf den noch belegten TLS-Testport. Diese Läufe gelten nicht als erfolgreiche Nachweise. Keine Gates abgesenkt oder Tests deaktiviert.

`make postgres-test` entfällt ohne DB-Änderung; die E2E-Suite startet ihre eigene echte disposable PostgreSQL-18-Datenbank. `make test` ohne TEST_DATABASE_URL überspringt separat markierte DB-Integrationstests wie vorgesehen. Kein behaupteter GitHub-CI- oder Deploymentnachweis.

## Review-Nachbesserung: Touch-Gesten, 30.11.2026

`History.vue` merkt beim Touchstart, ob die Geste innerhalb von `.history-chart`, `input[type="range"]` oder `.history-plot` beginnt. Solche Gesten lösen beim Touchende keinen Zeitraumwechsel aus. Regler, ECharts-Zoom und Inside-Panning behalten damit ihre Auswahl; Wischen außerhalb des Diagramms bleibt verfügbar.

Zwei neue Playwright-Fälle mit iPhone-13-/Pixel-7-Profil senden native Touch-Ereignisse über Chromium CDP. Sie ziehen den Zeitabschnitt-Regler um mehr als 80 px, prüfen die geänderte Auswahl, ziehen im ECharts-Slider und Plot und prüfen unveränderte URL sowie ausbleibende Series-Neuanfragen. Anschließendes Wischen auf der Seitenüberschrift wechselt weiterhin den Zeitraum.

Erneut mit Node 24.22.1 ausgeführt, jeweils Exit 0:

- `make format-check lint vet test web-check build`: 58 Unit-/Komponententests bestanden; Lint weiterhin 94 Warnungen, keine Fehler. Bundlecheck: `History-Dsc3jYZp.js` 568.428 Bytes (gzip 191.768 Bytes), Einstieg 226.796 Bytes (gzip 79.765 Bytes); ECharts außerhalb von Startimporten und öffentlichem Precache.
- `cd web && npm run lint:i18n && npm run test:e2e`: 68 Tests bestanden (3,6 min), einschließlich beider Touch-Regressionen und `livepause`. Zuvor beide neuen Touch-Fälle separat bestanden. Screenshots bei 360/768/1280 px visuell geprüft; Geräteprofile iPhone und Pixel im Gesamtlauf enthalten.

Keine DB-/Migrationsänderung; `make postgres-test` entfällt. Keine neue Pflichtvariable, keine Railway-Änderung und kein Live-EKD-Zugriff. Changelog ergänzt; keine Gates abgesenkt, keine Commits versucht.

## Grenzen und Freigabe

Native Stunden-/Geräteintervalle statt zusätzlicher Tages-/Monatsaggregation im Browser; große Rückblicke lassen sich zoomen. Vergleiche zeigen die getrennten API-Sätze und absolute Werte, keine erfundenen Prozentdifferenzen. Ein eigener beliebiger Vergleichszeitraum ist außerhalb dieses Auftrags. Die sieben-Tage-Suche ersetzt keinen globalen Verfügbarkeitsindex; sie stoppt bei Budget-/Providerfehlern. Batterie-Durchschnitt und Sonnenuntergangsbeobachtungen werden ohne bestätigte Voraussetzungen nicht angezeigt (ADR-024). P7-Retention-Angebot bleibt unsichtbar.

Orchestrator-Review und manuelle VoiceOver/TalkBack/NVDA-/Laienabnahme bleiben ausstehend. Vor öffentlichem 1.0.0 extern blockierend bleiben EKD-Nutzungsrechte und UUID-Auskunft bei Eigentümerwechsel; G07 wird hier nicht freigegeben.
