# TASK-010: Browser-Anmeldung S01–S04 (P3-T4)

Status: lokal implementiert und Pflicht-Gates bestanden; Orchestrator-Review ausstehend. Stand 30.11.2026. Grundlage: TRD-004 samt verbindlicher Nutzerkorrektur, ADR-006/007/008/015/018. Keine Nutzerfrage, kein Live-EKD-Aufruf, kein Zugriff auf Testschlüssel oder raw-Übergabe. Kein Commit-/Push-/Deploymentversuch.

## Umsetzung und Umfang

- S01: „Anlage verbinden“, sachliche DE/EN-Kurz-FAQ, vorhandene GSAP-/Reduced-Motion-Logik und Unabhängigkeitsfooter. ADR-015 ersetzt den alten CTA. Der Beispiel-Link bleibt bis zur nutzbaren S13-Ansicht ausgeblendet.
- S02/S03: `/app/anmelden`, `/app/login` als Alias. Standard nur lokales verdecktes Schlüsselfeld mit Augen-/Einfügen-Knopf und „Anmelden“; keine Registrierung, weiteren Pflichtangaben, Einwilligung oder vorgeschaltete Anleitung. Das native fokussperrende Bottom-Sheet enthält den belegten App-Menüpfad ab 1.21.1, nummerierte Textliste, Bildersatz mit Alt-Text, Gerätauswahl, Abkürzung, öffentliche QR-Brücke, Verarbeitungs-/Phishing- und Passwort-Manager-Hinweise. Escape/Schließen stellt Fokus wieder her; „kopiert“ fokussiert das Feld.
- U13/ADR-011: Go-Generator in separatem Toolmodul, statisches SVG (14.636 Bytes) mit ausschließlich fester öffentlicher kanonischer HTTPS-URL. Keine neue Produktlaufzeitabhängigkeit. Bytegleiche QR-Prüfung in `make web-check`.
- S04: eine Anlage direkt `/app/jetzt`; mehrere `/app/anlagen`. Nummerierte Bezeichnungen, tatsächlicher Name wenn geliefert, „Gerade keine Werte“ statt erfundener Erkennungswerte. Auswahl bleibt über Reload im History-State als interner Anlagenbezeichner erhalten und wird gegen die aktuelle berechtigte Liste geprüft. `/app/jetzt` zeigt ausschließlich Verbindungsbestätigung, keine erfundenen Messwerte oder Entwicklungsankündigung.
- API: generierte P2-T4-Operationen/-Schemas als Transportvertrag, fetch nur gleiche Origin, no-store, keine Redirects, fester CSRF-Header. Serverantworten in vorhandenem TanStack Query; Login bewusst außerhalb von Query/Mutation-Caches. Schlüssel nur aus lokalem DOM-Feld, Normalisierung/Formatprüfung entsprechend ADR-007 und Leeren vor erstem Request. Keine Browserablage, URL, History-, Cookie-, Log- oder Telemetrieübernahme durch die Anwendung. Passwort-Manager bleibt unter Nutzerkontrolle.
- U10/U14/U45: echte Anfrageschritte statt behauptetem Messwertabruf, Stufen nach 3/15 s, AbortController mit Prüfung veralteter Antworten, Fokus nach Abbruch, serverbasierte 429-Wartezeiten ohne automatische Wiederholungen, fokussierte assertive Fehlerkarte und eingeklappte kopierbare Supportdetails. Abgelaufener privater Zugang führt zum Wiederkehrtext; gültige Anmeldung überspringt das Formular.
- Ein zentrales, vollständig gegen den generierten ErrorCode-Typ geprüftes Modul `web/src/ux/states.ts`. Übersetzungspfade DE/EN und Verbotswörter werden durch `npm run lint:i18n` geprüft; enge Ausnahmen nur für belegten App-Menütext und rechtlich benannte Sitzungs-/Cookieverarbeitung. CI führt das Script über `make web-check` aus.
- E2E: eigener per Build-Tag abgetrennter TLS-Server, echte Auth/Origin-/Cookie-/Limit-/PostgreSQL-Schichten und vorhandener EKD-Simulator. Synthetische Schlüssel, keine Produktionskonfiguration oder Live-Abhängigkeit. Neue Abhängigkeiten ausschließlich Generator/axe-Tests; Lizenzen in ADR-011 und Notices dokumentiert.

AGENTS.md und TRD-001 R04 wurden auf den angenommenen UUID-Kontoanker geprüft; sie entsprachen bereits ADR-008 b+c. Keine Änderung des Identitätsmodells.

## Verifikation

Lokal bestanden, jeweils Exit 0, unter Node 24.22.3 und Go 1.27.4:

| Befehl | Ergebnis |
|---|---|
| `make format-check lint vet test web-check build` | gofmt, golangci-lint (0 Befunde), go vet, Go-Race-Tests, QR-Bytegleichheit, npm ci, Vue-/TS-Typen, ESLint, i18n-Prüfung, 8 Unit-Tests, Web-/Go-Build grün |
| `cd web && npm run lint:i18n && npm run test:e2e` | 29 E2E-Tests grün (52,0 s), echte HTTPS-Auth/PostgreSQL mit Simulator |
| `make postgres-test` | echte disposable PostgreSQL 18.3, db/budget/migrations/auth mit Race-Prüfung, keine SKIPs/FAILs |
| `make openapi-lint generate-check vuln` | Contract-/Schema-Invarianten und bytegleiche Generierung; keine gefundenen Schwachstellen |
| `python3 scripts/licenses.py` und erneuter Bytevergleich | 391 Lizenzdatensätze; Inventar/Notices reproduzierbar |
| `cd web && npm audit --audit-level=high` | keine gefundenen Schwachstellen |
| `go vet -tags=e2e ./cmd/authe2e` | separater Testserver geprüft |
| `cd tools/qr && go vet ./... && go run golang.org/x/vuln/cmd/govulncheck@v1.10.0 ./...` | Generator geprüft, keine gefundenen Schwachstellen |
| `DOCKER_CONFIG=/tmp/energy-docker-config docker build -t energy-dashboard:p1 .` und `bash scripts/container-smoke.sh` | Image gebaut, Health/Ready und öffentliche App-Pfade 200, DB-Ausfall erkannt, non-root, ohne Node, CA/tzdata und kontrollierter Shutdown |
| Lighthouse 13.6.0, mobil, `/` | Performance 100, Accessibility 100, Best Practices 100; [versionierter Nachweis](../verification/p3-auth-lighthouse-mobile.json) |
| `git diff --check` | grün |

`make test` ohne TEST_DATABASE_URL ersetzt die PostgreSQL-Prüfung nicht; diese wurde separat vollständig ausgeführt. Die Testdateien prüfen F1/F1b/F2/F3, 401/403/keine Anlage/429/5xx, echtes Login-Limit, >15-s-Abbruch, Zwischenablage-Fallback, native Autofill-Werte, Wiederkehr, mehrere Anlagen samt erneutem Wechsel/Reload, HTML-Escaping sowie Schlüsselabwesenheit in Storage/Cookies/URLs und allen anderen Requests. Unit-Tests prüfen zusätzlich Query-/Mutation-Caches auf Schlüsselreste.

Playwright erstellt Screenshots für Login, Hilfesheet, Auswahl und Ankunft in Hell/Dunkel auf 320/360/768/1280 px sowie iPhone 13 und Pixel 7. Sichtbare Touch-Ziele mindestens 48 × 48 px; 320 px und 200 % Schrift ohne horizontalen Überlauf. axe meldet auf diesen Auth-Ansichten sowie Fehler-/Supportzuständen keine kritischen oder schwerwiegenden Befunde. Screenshots für 360/768/1280 px und Geräteprofile visuell geprüft. Automatische Prüfung ist kein vollständiger Screenreader-/WCAG-Nachweis.

Lighthouse lief gegen die eingebetteten finalen Go-Assets mit Standard-Mobilemulation (`--only-categories=performance,accessibility,best-practices`); lokaler Chromium mit Debug-Port und Profil unter `/tmp`, da der automatische Chrome-Launcher in dieser WSL-Umgebung zunächst ein schreibgeschütztes Windows-Tempverzeichnis wählte. Keine Abschwächung der mobilen Drosselung. Nachgewiesen sind lokale Ergebnisse, kein GitHub-CI-Lauf oder Deployment.

Lokale Rohprotokolle: `/tmp/ekd-ui-gates.log`, `/tmp/ekd-ui-e2e.log`, `/tmp/ekd-ui-postgres.log`, `/tmp/ekd-ui-contract.log`, `/tmp/ekd-ui-container-build.log`, `/tmp/ekd-ui-smoke.log`. Screenshots aus Playwright unter `web/test-results/` (ignorierte lokale Artefakte).

## Grenzen und offene Nachweise

- P4 liefert Energiefluss/weitere App-Navigation, Beispiel und öffentliche Hilfe. P3-T4 erfindet keine Daten und zeigt keine Links auf noch unbenutzbare Funktionen.
- Die Zwei-Minuten-Vorgabe ist ohne Usability-Test mit Laien nicht als erreicht belegbar. E2E-F1/F1b prüfen den technischen Weg, keinen menschlichen App-Wechsel. Echte iOS-/Android-Screenshots und App-Menüprüfung sowie manuelle VoiceOver/TalkBack/NVDA-Prüfungen bleiben Release-Nachweise.
- Kein aktueller GitHub-CI-/Railway-Nachweis. Auth-/SQL-/UX-Review, HTTPS-Ingress-Konfiguration und G07/Staging/Restore/Datenschutz/Rollback bleiben vor Freigabe erforderlich.
- Vor öffentlichem 1.0.0 extern blockierend bleiben nur die bereits dokumentierten EKD-Nutzungsbedingungen/Drittanbieter-Erlaubnis und EKD-Auskunft zur UUID beim Eigentümerwechsel. ADR-006 und ADR-008 sind angenommen.
