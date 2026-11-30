# TASK-003: Öffentliche Landingtexte korrigieren

Status: lokal umgesetzt und geprüft, 30.11.2026. Review, Commit und Veröffentlichung durch den Orchestrator stehen aus.

## Umfang

DE/EN nach [ADR-015](../adr/015-positionierung-und-botschaft.md): Sie-Anrede, fünf Szenen, Karten Jetzt/Verlauf/Batterie/Geld und Unabhängigkeitshinweis. Keine Anmelde-Links; `/app/login` leitet im Router auf `/` um. Titel und Beschreibung wechseln mit der Sprache. Keine neuen Abhängigkeiten, keine Backend-/DB-/Contract-Änderungen.

Die Datenschutz-Szene beschreibt ausschließlich den aktuellen Seitenbetrieb statt noch nicht nutzbare Messwertaufbewahrung, Export oder Kontolöschung zu versprechen. Impressum und Datenschutz sind strukturiert und zweisprachig; keine Regions- oder unbelegten festen Aufbewahrungsfristen. Vorlage: Culinari-Impressum und Cutoverly-Datenschutz, auf die aktuelle Website reduziert. Railway-DPA mit EU-Standardvertragsklauseln: [Primärquelle](https://railway.com/legal/dpa), am 30.11.2026 gelesen. Die protokollierten Verbindungsdaten beziehen sich auf das Hosting; der Go-Requestlogger protokolliert weiterhin keine IPs, URLs oder Header.

Angenommene ADR-006/008 und TRD-004 aus dem Haupt-Repository übernommen; AGENTS.md und TRD-001 R04 auf den Anlagen-UUID-Kontoanker mit Kontinuitätsschutz umgestellt. Keine Auth-Implementierung. Referenzen auf die Provider-Vertragsdateien und ADR-007 betreffen die weiteren, in diesem Foundation-Worktree noch nicht enthaltenen Implementierungsstände des Haupt-Repositories.

## Lokale Nachweise

Toolchain: Go gemäß go.mod, Node 24.22.3 aus `/tmp/node-v24.22.3-linux-x64/bin` im PATH. Der erste Web-Lauf mit System-Node 22.22.1 bestand mit Engine-Warnungen; anschließend unter der gepinnten Node-Version wiederholt. Der erste Go-vet-Aufruf vor dem Web-Build scheiterte an fehlendem embed-Verzeichnis; nach dem Web-Build erfolgreich.

- `make format-check lint vet test web-check build`: bestanden (gofmt, golangci-lint ohne Befund, go vet, Go-Race-Tests, npm ci, Typprüfung, ESLint, fünf Unit-Tests, Vite und Go-Binary).
- `cd web && npm run test:e2e`: sieben Tests bestanden. DE/EN, vollständige Adressen, Login-Weiterleitung, Copy-Guard für beide Kataloge und sichtbare Texte/Metadaten, nur lokale Ressourcen, keine API-Requests/Cookies, Dark/Reduced Motion, Touch-Ziele mindestens 48 px und kein horizontaler Überlauf.
- Playwright: Chromium mit iPhone-13-/Pixel-7-Geräteprofilen für `/`, `/impressum`, `/datenschutz`, jeweils DE/EN; zusätzlich Screenshots bei 360/768/1280 px. Screenshots unter `web/test-results/` (ignorierte lokale Artefakte), visuell geprüft. Keine Prüfung auf physischer Hardware oder mit Safari behauptet.
- `git diff --check`: bestanden.

Kein PostgreSQL-Gate erforderlich, da keine DB-Änderung; der DB-Integrationstest ohne TEST_DATABASE_URL wird vom allgemeinen Go-Testlauf übersprungen. Keine EKD-Live-Requests, keine Testschlüssel gelesen. Kein Commit, Push, GitHub-CI- oder Deployment-Nachweis.

## Offene Punkte

Review und Veröffentlichung dieses Hotfixes durch den Orchestrator. Vor öffentlichem 1.0.0 bleiben EKD-Nutzungsbedingungen und die Rückfrage zum UUID-Verhalten bei Eigentümerwechsel offen.
