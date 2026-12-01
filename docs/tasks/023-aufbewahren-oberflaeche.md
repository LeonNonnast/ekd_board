# TASK-023: P7-T3 Freiwilliges Aufbewahren, Fortschritt und Schlüsselwechsel

Status: implementiert und lokal verifiziert. Orchestrator-/Auth-/SQL-/KPI-Review und G07 bleiben separat. Keine Commits, Pushes, Railway-Variablenänderungen oder Deployments.

## Umfang

TRD-001 R04 und TRD-004 U22/U36–U40/U43/U60/U61, S11, F4/F5/F8/F10. [ADR-029](../adr/029-aufbewahren-oberflaeche.md) dokumentiert Zähler, Präferenzkonkurrenz, Angebotsplanung und die neue generische DSL-Beobachtung. Der Kontoanker entspricht unverändert ADR-008 (b+c).

- Angebot auf Jetzt ab zweiter erfolgreicher autorisierter Anmeldung, bei längeren Verlaufszeiträumen/Vergleichen und dauerhaft unter Mehr. Keine Anzeige während der Anmeldung, kein Popup. Ablehnung setzt 90 Tage Serverzeit und wird bei veralteten Präferenzänderungen nicht aufgehoben. Der Anmeldezähler bleibt auch bei einer nachträglichen Änderung aus einem anderen Prozess erhalten.
- S11 `/app/aufbewahren`: Vorher/Nachher, fünf Angaben aus versionierten API-Terms, nicht vorausgewählte Zustimmung, gleich gestaltete Knöpfe, Version und Datenschutz. DE/EN-Terms werden ausdrücklich per Accept-Language geladen. Vorabplanung verwendet den Worker-Suchhorizont und das gemeinsame Konto-Budget ohne zusätzlichen Providerabruf.
- Monatsfortschritt aus `/sync-status`, Status unter Mehr, Schlüssel-/Pausenband, Widerruf mit vorausgewählter sofortiger Löschung und ausdrücklicher Folge bei abgewählter Löschung. Abmelden erklärt das fortlaufende Aufbewahren.
- `/app/schluessel`: Ablaufdatum aus `/me`, Warnband ab 14 Tagen, explizit bestätigter Keywechsel aus laufender Sitzung. Disjunkte fremde Scopes liefern `account_mismatch`, ohne die bisherige Sitzung zu ersetzen. Kein neuer Recovery-Pfad bei bereits ungültigem Alt-Key; bestehende Sicherheitsregeln bleiben bestehen.
- Aktives Aufbewahren schaltet Monatsnavigation in Batterie-Beobachtungen und die bedarfsgeladene U22-Beobachtung frei. O01@1 nutzt den generischen `observedWindow`-Kern (Kernel 3), mindestens sieben vollständige lokale Stunden je Uhrzeit, 60 % Mehrheit und 95 % Coverage. Kein Wetter-/Zukunftsversprechen, keine Frontendformel, kein Tagesfanout. B04/B06/B07-Evidenzgrenzen bleiben erhalten.

Keine neue Migration, Abhängigkeit oder Pflichtvariable. Der vorhandene Master-Key und Worker sind für aktives Aufbewahren erforderlich. Bei explizit verwaltetem Registry-Manifest muss O01 importiert und aktiviert werden; der eingebettete Startkatalog enthält nun 29 Definitionen.

## Akzeptanznachweise

`internal/auth/offer_test.go`: erste/zweite Anmeldung, unveränderlicher Zähler, serverseitige 90-Tage-Frist, veraltete Tabs/Prozesse, Cross-Tenant-/isolierte Zugänge und Vorabplanung. Bestehende Auth-/Consent-Tests prüfen gleiche/fremde/reduzierte Scopes, erfolgreichen Credential-Wechsel, Generation-Fencing und sofortige Löschung.

`internal/kpi/observations_test.go` und O01-Import-Testvektoren: positiver Befund, Nullwerte, weniger als sieben Tage, 23-/25-h-Tage und lokale Stunden in einer Zeitzone mit halbstündigem UTC-Offset. Die Berechnung kennt keine implizite Uhrzeit und kein I/O.

`web/e2e/retention.spec.ts`: F5 ab zweiter Anmeldung, echte versionierte Einwilligung, tatsächlicher Worker/PostgreSQL-Import, Monatsstatus, fortbestehender Consent/Credential/Job nach Logout, Widerruf mit vorausgewählter Löschung und danach wiederholt leere Messwert-/Credential-/Jobbestände über einen authentifizierten Test-Endpunkt. Die reguläre Datenquelle darf nach Widerruf weiterhin ausdrücklich angeforderte LIVE-Daten von EKD lesen; keine gespeicherten Werte werden dadurch wiederhergestellt. Separat belegtes Import-Fencing verhindert nachträgliche Commits.

Weitere Browsernachweise: 90-Tage-Grenze mit simulierter Browseruhr und Serverprüfung der persistierten Frist; fremder und erfolgreicher bestätigter Keywechsel; Ablauf-/Pausenbänder (gezielt simulierte Antworten); DE/EN-Texte; Sync-gebundene Muster-/Batterie-Steuerelemente. E2E-Provider und Test-Endpunkt sind ausschließlich im `e2e`-Binary enthalten. Keine EKD-Live-Requests, Schlüsseldatei oder Übergabe-Rohdaten verwendet.

Axe und Screenshots in Hell/Dunkel mit 100/200 % Schrift für beide neuen Seiten auf 360/768/1280 px, iPhone 13 und Pixel 7. Geprüfte Screenshots liegen im nicht versionierten `web/test-results/`. Visuell geprüft: beide Seiten bei 360/768/1280 px und die Schlüssel-Seite zusätzlich iPhone/Dunkel. Reflow ohne horizontales Scrollen; vorhandene App-Navigation/Safe Areas bleiben erhalten.

## Gate-Ergebnisse

Alle Befehle mit dem vorgegebenen Node-PATH (24.22.1), Go 1.27.4. Ausführliche lokale Befehlsausgaben liegen während des Implementierungslaufs unter `/tmp/retention-*.log` (keine Secrets).

| Befehl | Ergebnis |
|---|---|
| `make format-check lint vet test` | Exit 0, einschließlich `go test -race ./...`. |
| `make web-check` und `make build` | Exit 0; 74 Web-Unit-Tests, Typen, i18n, Kontraste, Bundle-Grenzen und Web-/Go-Build grün. Web-Lint 542 Warnungen, keine Fehler. |
| `make postgres-test` | Exit 0 auf dem abschließenden Backend-Stand: neue Zähler-/Frist-/Budget-/SQL-Konkurrenztests und bestehende Auth-/Scope-/Import-/Migrationstests mit disposable PostgreSQL 18.3 und Race-Prüfung. |
| `make openapi-lint` | Exit 0; Contract und Invarianten für 21 Operationen grün. |
| `make generate-check` | Generatorreproduktion bytegleich. Abschließender Git-Vergleich Exit 2, da generierte Contract-Dateien uncommittet von HEAD abweichen; kein Commitversuch gemäß Orchestrator-Vorgabe. |
| `cd web && npm run lint:i18n` | Exit 0, auch in web-check enthalten. |
| `cd web && npm run test:e2e` | Exit 0: **92/92 Tests**, 5,0 Minuten, einschließlich aller zehn neuen Aufbewahren-Tests, bestehender Login-/Logout-/Tenant-Flows, axe, Reflow und Geräte-Screenshots. |
| `make vuln` | Exit 0, keine bekannten Schwachstellen gemeldet. |
| `git diff --check` | Exit 0. |

Erste Browserfehler waren ein außerhalb der Auth-Middleware liegender Test-Bestandsendpunkt, ein im Test nicht gespeicherter Sprachwechsel und ein Zugriff auf das noch geschlossene Einstellungsdetail. Zwei bestehende Logout-/Login-Tests warteten zudem nicht auf den Abschluss des asynchronen Abmeldens und konnten dadurch den alten Zugang automatisch wieder öffnen. Sie prüfen nun vor der nächsten Anmeldung den erreichten Anmeldebildschirm. Die Testabläufe sind korrigiert, keine Gates umgangen oder Tests deaktiviert. Kein erfolgreicher GitHub-CI- oder Deploymentlauf behauptet.

## Offen

Review und G07-Betriebsnachweise aus ADR-013/operations.md, insbesondere tatsächliche Backup-/Restore-/Widerrufsbehandlung und Löschbetrieb, Staging, Freigabe und Rollback. Vor öffentlichem 1.0.0 bleiben EKD-Nutzungsbedingungen/Drittanbieter-Erlaubnis und die UUID-Rückfrage beim Eigentümerwechsel blockierend. Keine Entscheidung darüber als getroffen dargestellt.
