# TASK-019: P6-T2 – Strompreise, Geld und Einstellungen

Status: lokal implementiert; abschließende Gates unten, Orchestrator-/SQL-/Security-/KPI-Review und Freigabe offen. Kein Commit, Push oder Deployment durch Codex.

## Umfang und Entscheidungen

TRD-001 R02/R03/R06, TRD-004 U17/U23/U32–U35/U41 und F6. Grundlage [ADR-026](../adr/026-tarife-und-einstellungen.md), bestehender exakter Tarifkern aus P5-T3. Vorrangige Nutzerkorrekturen umgesetzt: Datenschutz ohne Entwurfslabel; einmaliger präziser Speicherhinweis, keine Aussage „wir speichern nichts“. ADR-006/008 sind bereits angenommen, Kontoanker bleibt unverändert.

- OpenAPI vor Implementierung erweitert; unbekannte Preisart fehlt statt Nullpreis, zwei Dezimalstellen Cent/kWh, `tariff_overlap` im Contract und UX-Fehlerkatalog. Generierte Go-/TS-/sqlc-Dateien erneuert. Konfigurationsversion im KPI-Ergebnis.
- Migration 5: Preise als BIGINT in Hundertstel-Cent, nullable Preisarten, konto-/anlagengebundener FK mit Lösch-Cascade und Exclusion-Constraint über Anlagen-ID/halb offenes UTC-Intervall. Benötigt mitgelieferte PostgreSQL-Extension `btree_gist`; keine neue Pflichtvariable oder Go-/npm-Abhängigkeit.
- Vollständiger GET/PUT-Tarifbestand; atomarer Ersatz, Rollback bei Überschneidung/ungültigen Eingaben, Kontosperre gegen konkurrierende Ersetzungen. Persistente Namen und Schwellen in vorhandenen installation_settings; Name in derselben Transaktion in der Anlagenliste aktualisiert. Prozentgrenzen paarweise validiert, Nachtgrenzen aus aktiven Definitionen erhalten.
- Bestehende Präferenzen um ausgeblendete Hinweise und Angebotsaufschub erweitert; Sprache, Thema, Modi/Layout bleiben kontogebunden. AppShell übernimmt Sprache/Thema, Sprachwechsel wird gespeichert; appinterne Navigation wartet auf die Bestätigung. Darstellungsänderungen erhalten die aktuell gewählte Sprache. Transaktionale Sitzungssperre bei Einstellungen/Präferenzen ergänzt lokale Mutex-/Antwortzäune.
- KPI-Routen lesen Preise nur mit bestätigter Kontinuität. Dasselbe immutable Daten-/Definitionsbundle liefert Zeitraumtotal, Preiszeilen und Monatsbalken. Kein zusätzliches Provider-Fanout, keine Messdatenpersistenz, keine Formeln im Browser. Geldrechnung rational und einmalig auf sechs EUR-Nachkommastellen; ganze Euro ausschließlich Darstellung. Fehlende Preise und Buckets über Preisgrenzen werden ausgelassen, niemals gleichverteilt. Mindestabdeckung bleibt erhalten.
- S10: zwei nicht vorbelegte Felder, Alltagshilfen, Dezimalkomma/Euroerkennung mit Live-Ansage, unbekannte Preise leer, Gültigkeit/weitere Zeiträume eingeklappt. Anfangsdatum heute wird im Summary sichtbar; keine rückwirkend unterstellte Gültigkeit. Unveränderte geladene Intraday-Grenzen und Sub-Cent-Preise bleiben beim Speichern exakt erhalten. Inlinefehler erhalten Eingaben.
- S08: Einladung ohne Preise und kWh für Import/Export, Vergütung/Netzkosten, Preisaufschlüsselung, Monats-/Jahresnavigation und Eurobalken mit Textalternative. Ersparnis/„gelohnt“ fehlen, Erklärung im Sheet. Dieser-Monat-Karte im Dashboard, gezielter F6-Rücksprung mit Anlagen-ID und Kartenanker. Scrollposition und Fokus werden nach dem Laden der darüberliegenden Karten wiederhergestellt.
- Mehr bietet Umbenennen, vorhandene Darstellung/Layout, Hilfe/Rechtstexte/Logout. Die PWA-Positivliste grenzt den Chart konkret auf HistoryChart/ECharts ein; gemeinsame reine Kalenderfunktionen bleiben für die Offline-Demo verfügbar. Keine private Antwort wird gecached. Nicht implementierte Sync-/Schlüssel-/Rechtefunktionen werden nicht angekündigt. Datenschutz DE/EN, Handbuch, Betrieb, README, Changelog, TRD-/ADR-Verweise aktualisiert.

## Nachweise

- Unit: `0,35` → 35 ct, `35`, `35,5`, unbekannt/ungültig, DST-Mitternacht; ganze Euro an Rundungsgrenze. Rechenkern: Tarifwechsel Mitte Oktober mit 25-Stunden-Tag, exaktes Ergebnis 282,880000 EUR; gleiche Definitionen für Preiszeilen und Monat; keine Aufteilung grenzüberschreitender Buckets.
- Echte PostgreSQL-Tests: atomarer Overlap-Rollback, SQLSTATE 23P01 direkt am Constraint, ungültige Preise/Schwellen, GET/PUT anderer Konten, isoliertes LIVE trotz gleicher Provider-UUID, entzogener Scope; Logout/Neuanmeldung erhält Namen, Preise und Präferenzen. Migration auf/ab/auf einschließlich Tariftabelle und gemeinsamer Extension.
- Neue E2E: F6 von Jetzt und Geld, Komma-/Euroerkennung, Fehler mit Eingabeerhalt, Umbenennen, Logout/Login, anderes Konto, gespeicherte Sprache/Thema, erhaltene Intraday-Grenzen/Sub-Cent-Preise und Serverfehler. Layout/Screenshots bei 360/768/1280 sowie iPhone 13/Pixel 7; Axe, Themen und 200-%-Reflow. Screenshots je Lauf unter `web/test-results`, nicht versioniert; dieses Verzeichnis wird beim nächsten Playwright-Lauf ersetzt. Stichproben für alle geforderten Größen und die neuen Seiten wurden visuell geprüft.

Prüfstand 01.12.2026, Node **24.22.1** aus dem vorgegebenen nodebin-Pfad:

- `make format-check lint vet test openapi-lint`: bestanden; Go-Lint ohne Befund, Race-Tests und Contract-Invarianten grün. Web-ESLint ohne Fehler mit 283 Vue-Formatwarnungen (keine Regeländerung).
- `make postgres-test`: bestanden, einschließlich neuer Persistenz-/Overlap-/Isolationstests und Migration 5 auf/ab/auf. Nach der Ergänzung monotoner Hinweisbestätigungen nochmals geprüft.
- `make web-check`: 73 Unit-Tests in 9 Dateien, DE/EN-/Verbotswort-/Kontrast-/QR-/Typprüfung, Build und Bundle-Trennung bestanden. ECharts bleibt außerhalb von Startbundle und öffentlichem Vorabladen.
- `cd web && npm run lint:i18n`: separat bestanden.
- `make vuln`: kein Befund. `python3 scripts/licenses.py`: 401 geprüfte Datensätze, keine neuen Modulversionen; Notices ändern nur Reihenfolge bestehender Go-Abhängigkeiten. Änderungsbezogener Credential-Mustercheck und `git diff --check` ohne Befund.
- `make generate-check`: der Reproduktionsvergleich meldet **Generated files reproduce byte-for-byte**. Das anschließende unveränderte Git-Diff-Gate bleibt wegen der gewollten, uncommitteten Go-/TS-/sqlc-Änderungen rot (Exit 2 von make). Orchestrator muss Quellen und Generatdateien gemeinsam committen und dieses Gate danach erneut ausführen. Kein Gate umgangen und kein Commit versucht.

Alle **75 E2E-Fälle** sind mit unverändertem Standard-Worker-/Testzeitlimit in drei vollständigen Dateigruppen bestanden:

```sh
cd web
npm run test:e2e -- auth.spec.ts components.spec.ts demo-help.spec.ts # 36/36
npm run test:e2e -- history.spec.ts live.spec.ts money.spec.ts        # 33/33
npm run test:e2e -- public.spec.ts                                   # 6/6
```

Der zuvor ausgeführte ungeteilte `npm run test:e2e` endete nach 72 erfolgreichen Fällen mit Exit 143 und ist deshalb **nicht** als erfolgreicher Gesamtlauf gewertet. Ein paralleler Versuch mit zwei Workern stieß an einzelne Testzeitlimits und wurde beendet. Die abschließenden Gruppen liefen seriell ohne Timeout-Override; alle Testdateien und Fälle sind enthalten. Keine Tests deaktiviert oder Assertions gelockert. Die geänderte Sprach-/Layout-Persistenz ist im abschließenden 33er-Lauf geprüft.

`make build` anschließend bestanden; das eingebettete Verzeichnis und `bin/server` enthalten wieder den Produktionsbuild, nicht den Playwright-Testbuild. Bekannte Vite-Warnung zum separaten ECharts-Chunk über 500 kB und Node-DEP0169-Warnung bleiben; der Bundle-Check bestätigt weiterhin die Trennung von Start/PWA. Keine neue Pflichtvariable.

Der erste Gesamtlauf deckte eine Offline-Demo-Regression durch die zu breite `/src/history/`-Asset-Sperre auf; die Regel schließt jetzt konkret HistoryChart/ECharts aus. Zwei gleichzeitig angezeigte unbenannte Hinweise wurden zu einem einmaligen Hinweis mit gemeinsamer Bestätigung zusammengeführt (Axe/Bedienung). Der Rate-Limit-Test richtet seine Uhr jetzt am tatsächlichen maschinenlesbaren Wiederholungszeitpunkt aus. Nach Mitternacht fehlen zu Recht native Energieintervalle; für Summen-/F6-Tests benutzt nur die Browser-Testuhr einen abgeschlossenen Zeitraum statt von der Tageszeit abhängig zu sein. Produktdaten oder Qualitätsregeln wurden dafür nicht geändert.

## Offene Freigaben und Grenzen

Kein GitHub-CI-/Staging-/Railway-Nachweis. Betriebsrolle muss btree_gist installieren dürfen oder die Extension vorab bereitstellen. Keine Produktionsvariable verändert; kein Testschlüssel oder Live-Provider benutzt. Export-/Löschoberfläche bleibt im eigenen Rechte-Task, Kontaktroute im Datenschutz vorhanden; die Kontodatensätze sind per FK-Cascade angebunden. G07 sowie EKD-Nutzungsbedingungen/Drittanbieter-Erlaubnis und UUID-Rückfrage beim Eigentümerwechsel bleiben vor öffentlichem 1.0.0 blockierend. Keine Freigabe von SAVINGS/RETURN oder unbelegten Batterie-/Herkunftsaussagen.
