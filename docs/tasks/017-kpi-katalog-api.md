# TASK-017: P5-T3 KPI-Katalog und LIVE-API

Status: implementiert und lokal geprüft; Generat-Git-Diff-Gate bleibt bis zum Orchestrator-Commit offen. Orchestrator-/KPI-/Sicherheitsreview ausstehend. Stand 30.11.2026.

Grundlagen: TRD-001 R03/R06, TRD-004 U02/U21/U25/U26/U29/U30/U34/U35/U50/U51 und Glossar; ADR-012/023 sowie [ADR-024](../adr/024-kpi-katalog-live-api.md).

## Umsetzung und Grenzen

28 eingebettete/importierbare Definitionen mit DE/EN und bestandenen synthetischen Testvektoren: E01–E05, E07/Stunde und E07_DAY/Tag, E08, E09 und E09_NOT_GRID, B01–B05, V01/V03 je Wallbox/Wärmepumpe/Heizstab, C04/C05, G01 Netzkosten und G02 Vergütung sowie disabled E10/SAVINGS/RETURN. B06/B07 bleiben als Soll offen: kein belegter Sonnenuntergang, keine bestätigte zeitliche Füllstandssemantik. Kein Kauf-/Größenurteil.

`internal/analytics` verbindet Providerreihen mit der Engine und einer kleinen Source-Grenze für spätere consentgebundene DB-Daten. Auth liefert ausschließlich budgetierte/cachegebundene LIVE-Reads. Keine Messwertpersistenz, keine neue Migration oder Dependency, keine neue Pflichtvariable. Die bestehende CLI importiert dieselben Bytes. Der aktive Registry-Snapshot ersetzt den Startbestand vollständig. Bei eigener Aktivierung den ganzen gewünschten Katalog aufbauen; reine Imports ändern die API nicht.

API: lokalisiertes Definitionsverzeichnis; KPI-Ergebnisse mit Zeitfenster, Abrufstand, Qualität, Definitionversion/hash und Annahmencodes; Series day/week/month/year mit expliziter Kanalwahl, nativen Punkten, enginebasierten Summen und deren Versionsmetadaten. Fazit-Key plus Werte aus demselben Ergebnisstand, bei Teilmengen mit „mindestens“. Dashboard übersetzt und formatiert diesen Satz. Keine neue Produktseite.

E09/Komplement und B04 liefern ohne fachliche Laufzeit-Evidenz keinen Wert. Geldkern und Preiswechsel sind exakt geprüft; API-Geld bleibt ohne autorisierten Tarifbestand unbekannt. Tarifverwaltung und vollständige Erklärfenster-Anbindung sind Folgetasks. E10/Ersparnis/„gelohnt“ bleiben gesperrt. Keine Annahme wird durch Simulatorwerte produktiv freigegeben.

## Nachweise

- Compile führt alle YAML-Testvektoren aus, auch disabled Marker. Fixturevergleich der sechs nativen `total/common/work`-Werte gegen `history/common/work` nach echter EKD-Normalisierung: Abweichung unter 0,1 Wh.
- Simulatorprofile PV, Batterie, Geräte, Nacht und Lücke für Tag/Woche/Monat/Jahr; minimale Endpunktmenge, keine Tagesfanouts für Jahreswerte.
- DST-Nächte 7/9 h und lokale 23/25-h-Tagesdurchschnitte; fehlende Tageswerte verfälschen Nachtcoverage nicht. Rationale Tarifrechnung mit Preiswechsel, fehlenden Preisen, Bucket über Preisgrenze, negativer Rate, ungültigem Preis und Überschneidung.
- Echte PostgreSQL/Auth-Tests: fremde Konten auch nach Cachebefüllung, isoliertes LIVE ohne Kontopräferenzen, Logout, vollständige Zeitraumauswahl, aktive Registry-Formeländerung ohne Go-Build, Versions-/Hashwechsel.
- Frontend-Review-Punkt: Nur `conclusionText`/Dashboard und Übersetzungstexte geändert; keine Energiesummen, Quoten oder Prozentkomplemente. Der bestehende Browser-Code formatiert Werte und visualisiert Reihen. Server-Tests prüfen die Herkunft jedes Satzwerts; Vitest prüft sämtliche darstellbaren Fazit-Templates DE/EN mit direkten API-Testwerten einschließlich eines vorgegebenen Prozentwerts ohne Komplementbildung. Produkt-Bundles auf DSL-Funktionsnamen kontrollieren.
- YAML-Namen/Beschreibungen/Erklärungen/Annahmen unter demselben `lint:i18n` wie Webtexte. Keine Formel-/Testdaten an Browser.

## Lokale Gates

Node über vorgegebenen PATH, v24.22.1. Erfolgreich, jeweils Exit 0:

```sh
make openapi-lint
make format-check lint vet test web-check build
make postgres-test
cd web && npm run lint:i18n
cd web && npm run test:e2e
cd web && npm run test:e2e -- e2e/live.spec.ts
make vuln
python3 scripts/licenses.py
git diff --check
# Nach Build mit eigens gestarteter disposable PostgreSQL-Datenbank:
DATABASE_URL=<lokale-Testdatenbank> ./bin/server kpi import kpi/definitions --dry-run
```

- Go: Lint 0 issues, Vet und Race-Tests einschließlich KPI-Katalog/Analytics bestanden. Echte PostgreSQL-Race-Tests einschließlich Registry-API-Wechsel, Isolation und Migration/Rollback bestanden.
- Web: vollständiges `web-check`, 55 Vitest-Tests in 7 Dateien, Build und i18n einschließlich aller YAML-Texte bestanden. Bestehende Vue-Formatwarnungen bleiben (85, keine Fehler); keine Regel abgeschwächt. Bekannte Node-DEP0169-Warnung zu url.parse unverändert.
- Vollständiger Browserlauf: 57/57 bestanden. Nach den letzten Rechenkern-/Metadatenänderungen die betroffene LIVE-/Dashboard-Suite erneut: 15/15 bestanden. Axe, Reflow, Fokus, DE/EN, Themen/200 % und Screenshots unter `web/test-results`. Screenshots 360/768/1280 px sowie iPhone 13 und Pixel 7 visuell geprüft; kein horizontaler Überlauf. Keine neue Seite.
- CLI-Dry-Run prüft alle 28 Definitionen und Vektoren mit einer eigenen Wegwerf-DB. Kein produktiver Datenbankzugriff. Govulncheck ohne Befund; Lizenzinventur 401 Datensätze, keine neuen Modulversionen. Die Reihenfolge einiger bestehender Go-Notices ändert sich durch den Importgraphen.
- Änderungsbezogener Credential-Mustercheck ohne Treffer. Produkt-JS enthält keine Aufrufe von sumEnergy/ratioPercent/tariffCost/nightEnergy/averageEnergy; ergänzender manueller Formelreview und API-Provenienztests wie oben.

`make generate-check` wurde ausgeführt: Der erste Teil meldet **Generated files reproduce byte-for-byte**. Der anschließende unveränderte `git diff --exit-code` ist **nicht grün**, weil die absichtlichen OpenAPI-Generatänderungen noch gegen HEAD differieren (make Exit 2). `.git` ist in dieser Sitzung schreibgeschützt, Commitversuche wurden wie angewiesen unterlassen. Der Orchestrator muss die geprüften Quellen/Generatdateien gemeinsam committen und dieses Gate anschließend erneut ausführen. Kein Gate wurde umgangen.

Kein GitHub-CI- oder Deploymentnachweis; keine Commits/Pushes (Orchestrator übernimmt Git).

## Offene Freigaben

KPI-/Security-Review und G07; vor öffentlichem 1.0.0 EKD-Nutzungsbedingungen/Drittanbieter-Erlaubnis und UUID-Verhalten bei Eigentümerwechsel. B06/B07, Tarifverwaltung und Bestätigung von Messgrenzen bleiben wie oben fachlich abgegrenzt. Keine produktiven Live-Requests oder Testschlüssel verwendet.
