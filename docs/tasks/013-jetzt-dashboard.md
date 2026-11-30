# TASK-013: P4-T3 Jetzt und Energiefluss-Detail

Status: implementiert und lokal geprüft; Generat-Git-Diff vor Staging offen, Orchestrator-Review ausstehend. 30.11.2026. Entscheidung: [ADR-021](../adr/021-jetzt-native-tageswerte.md).

## Umfang

S05 ersetzt die Verbindungsbestätigung durch Live-Satz, Energiefluss und Tageszusammenfassung vor den Zusatzkarten. SSE-Lifecycle mit Sichtbarkeit, Offline, begrenztem Reconnect und neuem Snapshot; Werte nur im Arbeitsspeicher. Gemeinsames Statusband, tatsächliche Abrufzeit, Aktualisieren, Listenalternative und S06 als Detail-Sheet. Native Tageswerte mit Qualität/Intervall-Coverage aus `/series`, Touch-/Tastaturauswahl und Tabelle. Batterie-Füllstand und belegte Geräte inklusive nativer Tagesenergie. Einmalige Erklärung, Modi und Kartenauswahl in autorisierten Kontoeinstellungen. Keine P6-Karten oder unbestätigten Bilanzwerte.

Keine neue Abhängigkeit: CSS genügt für das gerichtete Pfeilmuster und respektiert Reduced Motion. GSAP bleibt auf der Landingroute. Keine Migration: Einstellungen nutzen vorhandenes JSONB. AGENTS.md und TRD-001 R04 führen bereits den angenommenen UUID-Kontoanker nach ADR-008 (b+c); keine erneute Sachänderung nötig.

Der E2E-Testserver ist jetzt auch mit dem echten SSE-Koordinator verbunden. Seine synthetischen opaken Anlagen-IDs werden vor Now/History auf die Simulator-IDs zurückgeführt. Nur dieses Build-Tag-Testprogramm bietet Zähler für aktive Streams und Upstream-Now-Aufrufe; Produktserver und Produkt-OpenAPI erhalten keine Testendpunkte. Alle Profile verwenden ausschließlich synthetische Credentials.

## Verifikation

Node 24.22.3 aus `/tmp/node-v24.22.3-linux-x64/bin`, Go gemäß ADR-005. Tatsächlich ausgeführte lokale Prüfungen:

| Befehl | Ergebnis |
|---|---|
| `make format-check lint vet test` | bestanden; Go-Lint 0 Befunde, Go-Race-Tests grün |
| `make postgres-test` | bestanden; echte disposable PostgreSQL-Datenbank einschließlich Migration/Rollback, Auth, Budget, neuer Preferences-Isolation und scoped Tagesreihen |
| `make web-check` | bestanden; npm ci, QR, Typen, Lint, DE/EN-Verbotswörter, Farbkontrast/Token-Drift, 53 Unit-/Komponententests und Produktionsbuild |
| `make build` | bestanden; eingebettetes Go-Single-Binary gebaut |
| `cd web && npm run lint:i18n && npm run test:e2e` | vollständiger Lauf: 50 Tests bestanden; nach abschließender Grafik-/Ladehinweiskorrektur zusätzlich alle 15 Live-Fälle, nach reinem Sheet-CSS-Abschluss nochmals alle 6 Layoutfälle bestanden |
| `make openapi-lint` | bestanden; 21 Operationen, Vertragsinvarianten grün |
| `make generate-check` | **Exit 2** ausschließlich im letzten `git diff --exit-code` gegen die beabsichtigten, noch ungestagten Generatänderungen; vorherige Neugenerierung bytegleich erfolgreich. Nicht als grünes Gate ausweisen. |
| `make vuln` | bestanden, keine Go-Schwachstellen gefunden |
| `cd web && npm audit --audit-level=high` | bestanden, 0 Schwachstellen |
| `python3 scripts/licenses.py && git diff --exit-code -- docs/licenses` | bestanden; 391 geprüfte Einträge, keine geänderten Notices |
| `git diff --check` | bestanden |

Die Git-Prüfung wurde nicht verändert oder umgangen. Der Orchestrator muss die geprüften Generatänderungen beim Review aufnehmen und anschließend den vollständigen Generatcheck erneut ausführen. `.git` bleibt hier gemäß Auftrag unberührt; kein Staging-/Commitversuch. Ergänzende Prüfung geänderter Dateien auf private Schlüssel und gängige Cloud-Token-Muster ohne Befund; dies ersetzt keinen produktiven Secret-Scanner.

Die 15 Live-E2E-Fälle prüfen drei Anlagenprofile, Nacht mit echter Solar-Null, fehlenden Kanal, >15 Minuten alte Abrufe, serverseitige Viertelstundenpause mit herunterzählender Restzeit, Offline, gespeicherte Ankunftsflag nach Reload, englische Anzeige und Touch-Zeitwahl, Darstellungs-/Kartenpersistenz, Sichtbarkeits-Abbau und zwei Tabs mit genau einem Upstream-Now-Aufruf. Simulatorzähler weisen null aktive Streams nach Verbergen beider Tabs nach; Server-Synctests prüfen zusätzlich ausbleibende Polls über mehrere virtuelle Intervalle. Der direkte Login-/Dashboard-Pfad lädt nachweislich weder GSAP noch ScrollTrigger.

Layoutprüfungen: 320/360/768/1280 px sowie Chromium mit iPhone-13-/Pixel-7-Profil, hell/dunkel, 100/200 % Schrift, Reduced Motion, kein horizontaler Overflow, axe ohne Befunde auf S05 und S06, Escape/Fokusrückgabe und mindestens 48 px hohe Aktualisieren-Aktion im mobilen Daumenbereich. Screenshots lokal unter `web/test-results/live-dashboard-reflow-and-axe-*/` (ignorierte Testausgabe). Visuell gesichtet: 360/768/1280 px und 320 px bei 200 %. Nach dieser Sichtung wurden ein durch eine falsch zugeordnete Vue-Else-Bedingung stehengebliebener Ladehinweis sowie der bei großer Schrift zu eng gewordene Sheet-Kopf korrigiert und die betroffenen Browserprüfungen erneut ausgeführt.

Zwischenläufe fanden eine alte Fencing-Teststelle auf der nun implementierten Preferences-Route (auf weiterhin durchlaufende Export-Route umgestellt), eine bisherige Kategorieannahme bei vorhandener Solar-Null (jetzt no_solar ohne erfundene Kanten), einen mehrdeutigen Testselektor für versteckte Sheet-Inhalte und eine falsche feste Vier-Minuten-Erwartung trotz serverseitiger Viertelstundensperre. Kein Gate wurde abgesenkt, kein Test deaktiviert. Ein erster Node-22-Lauf scheiterte am fehlenden TypeScript-Support; die Abschlussläufe verwenden die verbindliche Node-24-Version. Kein GitHub-CI- oder Railway-Erfolg behauptet.

## Grenzen und Freigabe

Keine Aussage „guter Tag“ ohne Vergleichsbasis; gezeigt werden die tatsächlichen Tagesenergiemengen, Teilwerte als Untergrenze. Fehlende Daten werden nicht ergänzt. Native unvollendete Intervalle werden nicht anteilig hochgerechnet. Einstellungen bleiben in isoliertem LIVE gesperrt; dort keine kontoübergreifende Merkflag.

Manuelle VoiceOver/TalkBack/NVDA- und Laienabnahme bleibt Teil der V1-Freigabe. Die technischen Release-Gates aus G07 gelten weiter. Extern vor öffentlichem 1.0.0 blockieren unverändert EKD-Nutzungsrechte und UUID-Auskunft bei Eigentümerwechsel. Kein Live-Key gelesen, kein EKD-Live-Zugriff, kein raw-Zugriff, kein Commit/Push/Deployment.
