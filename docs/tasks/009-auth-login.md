# TASK-009: P3-T3 sichere Anmeldung ohne Registrierung

Status: implementiert; lokale Verifikation bestanden am 30.11.2026. Auth-/SQL-/Security-Review und Freigabe durch den Orchestrator stehen aus. Keine Commits, Pushes oder Deployments.

## Umfang und Entscheidungen

TRD-001 R04/R06/R07, TRD-004 U06/U08/U14/U41; ADR-007/008/009/017, Konkretisierung [ADR-018](../adr/018-auth-sitzungen.md). ADR-006 und ADR-008 b+c sind bereits angenommen. AGENTS und TRD-001 R04 enthielten bei Beginn bereits korrekt den Anlagen-UUID-Kontoanker; kein externalCustomerId-Anker implementiert.

- Migration 3/sqlc: Konto und Provideranker mit UNIQUE/FK, interne Anlagen, gehashte Sitzungen, versionierter Credential-Verifier, leere Präferenzen/Anlageneinstellungen und Audit ohne personenbezogene Payload.
- Login: Größen-/Formatprüfung und Leerraumentfernung, IP-/Globallimits und zwei gleichzeitige Prüfungen, Simulator/EKD-Factory, gemeinsames Loginbudget/Nachbuchung, ListInstallations + KeyInfo. Accountresolver unter sortierten transaktionalen Advisory-Locks. Konflikte ohne Merge; isolierte LIVE-Sitzung trotz 409. Gleiche Anlagenmenge mit unbekanntem Key gibt kein gespeichertes Konto frei.
- Neue 32-Byte-Session, sicherer Cookie gemäß bestehendem Contract, CSRF/Origin/Fetch Metadata, 12h Idle/7d absolut, Rotation nach 24h bei bewusster Aktivität, Scope-Revalidierung nach 15 Minuten, 404 ohne Existenzleck. `/me`, Anlagenliste und Logout implementiert. Andere Produktfunktionen bleiben 501 hinter Guards.
- LIVE-Key AES-256-GCM nur im Prozessspeicher, Session-/Tenant-AAD, Timer/TTL, Löschung bei Logout/Entzug/Rotation, Neuanmeldung nach Neustart. Hooks für spätere SSE-/Request-Abbrüche. Bestätigter Keywechsel prüft beide Scopes und vorher autorisierte Sitzung.
- HTTPS nur kanonische Origin; Vertrauen in Proxyheader nur über explizit verifizierte CIDRs. Keine neuen Abhängigkeiten; keine UI-Änderung, kein Loginformular oder Funktionsankündigung.

## Testnachweise

Echte PostgreSQL-18.3-Integration in privatem Testschema gegen synthetischen Provider-Simulator. `make postgres-test` führt Auth mit aus. Normales `make test` ohne TEST_DATABASE_URL überspringt DB-Tests ausdrücklich.

| Fall | Nachweis |
|---|---|
| Zwei Keys/eine Konto-ID, unbekannter Key ohne Altdaten, bestätigter Keywechsel | TestLoginTwoKeysKeepAccountUUIDAndUnknownKeyIsolated |
| Parallele Erstlogins und unabhängig konkurrierende DB-Resolver | TestConcurrentFirstLoginUsesSingleAccount, TestLoginAdvisoryLocksSerializeIndependentResolvers |
| Zwei Konten ohne Merge, isoliertes LIVE ohne gespeicherte Einstellungen | TestLoginAccountConflictDoesNotMerge |
| Fremde/erfundene Anlagen 404, DB-Query und FK gegen Cross-Tenant | TestCrossTenantAndReducedScope |
| Session-Fixation, nur Hash in DB, Cookieattribute, Logout/Hook, unbrauchbarer Key, Neustart und Logger ohne Key/Cookie | TestSessionFixationLogoutAndRestart |
| Idle-/Absolutablauf, keine Verlängerung durch passives Lesen, Rotation und ungültige Alt-ID | TestLoginSessionExpiryAndPassiveRequests, TestLoginActivityRotationAndAbsoluteExpiry |
| Scope-Reduktion und Fail-closed bei leerem Budget | TestLoginReducedScopeRevalidatesAndStaleScopeFailsClosed |
| CSRF, fehlende/null/fremde Origin, Fetch Metadata, fehlender Marker | TestCSRFLoginAndAllUnsafeRoutes |
| Ungültige Eingaben ohne Providerabruf; IP-/Global-Limits und TTL | TestMalformedLoginAndLimitsNeverCallProvider, TestLoginIPAndGlobalLimits |
| Unsicherer Transport, untrusted Forwarded-IP, explizite Proxyfreigabe | TestLoginRejectsInsecureTransportAndUntrustedForwardedIP |
| Fehlerklassen, leere Anlagenmenge, keine Selbstfreigabe durch isolierte Sitzung | TestLoginProviderFailuresAndNoInstallation, TestLoginIsolatedLiveCannotApproveContinuity |
| AES-GCM-AAD/Tampering, Ablauf/Löschung/Neustart | internal/credentials/memory-Tests |
| 429 vor Kontoauflösung, DB-429 weiterhin persistent | TestPrelogin429Pause und bestehende Budgettests |
| Migration 3 und 2 Down/Up, Schema-Version 3 | TestAuthAndBudgetMigrationRoundTrip, TestPostgresIntegration |

## Gates

Bestanden:

- `make generate-check && make format-check && make vet && make lint && make test && make postgres-test && make vuln` (abschließende Kette unter Node 24.22.3 / Go 1.27.4; generate-check mit bytegleicher Reproduktion, keine Lintbefunde, keine erreichbaren Schwachstellen).
- `go test -race -run 'CrossTenant|Fixation|CSRF|Login' ./...` mit TEST_DATABASE_URL einer separat gestarteten wegwerfbaren PostgreSQL-18.3-Instanz; Auth-Tests tatsächlich ausgeführt, nicht übersprungen.
- `make web-check` (npm ci, Typen, Lint, 5 Unit-Tests, Build) und `make build` (Vue-Assets und Go-Binary).
- `make openapi-lint`, `python3 scripts/licenses.py` (388 Einträge; nur veränderte Reihenfolge bestehender Go-Abhängigkeiten), `git diff --check`. npm ci meldete 0 Schwachstellen und den bestehenden Hinweis zum vue-demi-Postinstall ohne Gatefehler.

Ein Zwischenlauf kollidierte mit parallelem npm ci und fand vorübergehend nur System-ESLint. Nach abgeschlossener Installation wurde die gesamte Pflichtkette erfolgreich erneut ausgeführt; keine Regeln abgesenkt oder Tests deaktiviert. Frühere DB-/Guard-Testfehler wurden korrigiert und die betroffenen Tests erneut ausgeführt. Keine UI-Änderung, daher keine zusätzlichen Playwright-E2E/Screenshots erforderlich. Kein Testschlüssel gelesen, kein Live-Test oder Zugriff auf Übergabe-raw. Keine Kundendaten in Fixtures.

## Review-Nachbesserung vom 30.11.2026

- Vorübergehende Scope-Fehler (429, 503, Budget-Recovery, Netzwerk-Timeout) pausieren private Zugriffe ohne Löschung des LIVE-Keys. Derselbe Cookie funktioniert nach erfolgreicher Revalidierung wieder; Scope-Frist bleibt unverändert. KeyInvalid/401/403 sowie leerer oder ungültiger Scope verwerfen weiterhin das Credential.
- Provider-Aufrufe der Scope-Revalidierung und der Alt-Key-Prüfung beim bestätigten Wechsel laufen außerhalb von `s.mu`. Unter der Sperre werden Sitzung/Credential und ursprünglicher Scope anschließend erneut geprüft; zwischenzeitlicher Logout oder Rotation verhindern eine Übernahme. Nachgelagerte Handler laufen ebenfalls außerhalb der Sperre; ihre endliche Antwort wird erst nach erneuter Sitzungs-/Scope-Prüfung ausgegeben. Unveränderte P4-Grenze: SSE benötigt beim Anschluss eigene Prüfung je Event.
- Neue Regressionstests: `TestRefreshFailuresPreserveOrRevokeCredential`, `TestSlowProviderDoesNotBlockOtherSessionsAndLogoutFencesResult`, `TestSlowHandlerDoesNotBlockSessionsAndLogoutFencesOutput`. Der bestehende Budgettest erwartet wiederholtes 429 ohne zusätzlichen Providerabruf und danach 200 mit derselben Sitzung. Langsame Providerprüfung und Alt-Key-Prüfung blockieren weder fremdes `/me` noch Logout der betroffenen Sitzung; danach werden Ergebnis bzw. Keyfreigabe verworfen. Ein verzögerter Handler gibt nach Logout weder private Header noch Body aus.

Erneut lokal erfolgreich: `make format-check lint vet test web-check build`, `make postgres-test` (Docker/PostgreSQL 18.3, `-race`, 25 Top-Level-Tests bestanden, keine SKIPs), `make generate-check openapi-lint vuln` und `git diff --check`. `make test` ohne TEST_DATABASE_URL überspringt DB-Tests wie vorgesehen; der separate PostgreSQL-Lauf führt sie aus. Zwei Fehler in den neuen Testhilfen im ersten PostgreSQL-Lauf (Tabellenname und fehlende Request-ID beim direkten Middleware-Aufruf) wurden behoben und der vollständige Lauf wiederholt. Keine Schema-/UI-Änderung in dieser Nachbesserung; daher keine zusätzlichen E2E/Screenshots. Keine EKD-Live-Abrufe, kein Testschlüssel oder raw-Zugriff. Kein Commit/Push/Deployment.

## Zweite Review-Nachbesserung vom 30.11.2026

- Gemeinsame Auth-Anfragefrist auf 25 s begrenzt; Server-Schreibtimeout bleibt 30 s. `TestAuthDeadlineLeavesTimeToWriteResponse` prüft mindestens 5 s Abstand anhand der tatsächlich verwendeten Serverkonfiguration.
- `TestLoginDeadlinePreservesPreviousSession` prüft einen real ablaufenden Anfragekontext beim Login und bei der Alt-Key-Prüfung im bestätigten Wechsel: 503 provider_unavailable, kein Ersatzcookie und weiterhin nutzbare bisherige Sitzung. Fehler der Alt-Key-Prüfung werden vor erneutem DB-Laden mit abgelaufenem Kontext beantwortet.
- Logout lässt das Cookie vor der Fehlerbehandlung ablaufen und löscht eine geladene DB-Sitzung auch ohne LIVE-Prozessschlüssel oder bei abgelaufener Sitzung. `TestLogoutWithoutProcessCredentialDeletesSession` prüft beide Fälle, Cookieablauf, DB-Löschung und ausbleibende Providerabrufe. Der Kommentar zum IP-Limit beschreibt das Vertrauen in explizit konfigurierte Proxy-Netze korrekt.
- Erneut bestanden (jeweils Exit 0): `make format-check lint vet test web-check build` unter Node 24.22.3, `make postgres-test` (alle Pakete db/budget/migrations/auth, Race-Prüfung, keine SKIPs/FAILs), `make generate-check openapi-lint vuln` (20 Contract-Invarianten, keine gefundenen Schwachstellen) und `git diff --check`. Ein erster ebenfalls erfolgreicher Pflichtlauf nutzte System-Node 22.22.1 mit Engine-Warnungen; deshalb wurde die vollständige Pflichtkette unter der gepinnten Version wiederholt.
- Keine UI- oder Schemaänderung durch diese Nachbesserung; keine E2E/Screenshots erforderlich. Keine Live-EKD-Abrufe, kein Testschlüssel-/raw-Zugriff und kein Commit/Push/Deployment.

## Offene Punkte

Vor öffentlichem 1.0.0 extern blockierend: EKD-Nutzungsbedingungen/Drittanbieter-Erlaubnis und EKD-Auskunft zur UUID beim Eigentümerwechsel. Technisch: Orchestrator-Review von Auth/SQL, verifizierte Railway-Ingress-Netze und G07/Staging/Restore/Datenschutz/Rollback. Kein aktueller CI-/Deploymentnachweis behauptet. P4 integriert den Hook in tatsächliche SSE-Streams; Einstellungen/Präferenzen sind hier absichtlich nur vorbereitet (U41), Bearbeitungsfunktionen folgen im dafür vorgesehenen Task. Betrieb: eine Replik, HTTPS und stabiler externer Verifier-Schlüssel.

## Offene Review-Punkte

Orchestrator-Review vom 30.11.2026 (Gates erneut ausgeführt und bestanden). Nicht blockierend für den Commit, vor Veröffentlichung zu beheben:

- `internal/auth/http.go` (`loadHash`, `logout`) / `internal/migrations/00003_auth.sql`: Abgelaufene oder durch Neustart verwaiste Sitzungen werden nur im Prozessspeicher widerrufen, die Zeile in `session` (mit `account_id`, Zeitstempeln, Scope) bleibt dauerhaft stehen. Es gibt keinen Löschlauf; der Index `session_expiry` wird nicht genutzt. Abgelaufene Sitzungen beim Laden bzw. periodisch löschen (Datensparsamkeit, Datenschutzerklärung).
- `internal/auth/http.go` (`login`): `login_rate_limited` meldet immer `Retry-After` = 10 Minuten, auch wenn das globale Limit (1-Minuten-Fenster) oder die Begrenzung auf zwei gleichzeitige Prüfungen greift. Wartezeit aus dem tatsächlich greifenden Fenster ableiten (`limits.allow` sollte das Fensterende zurückgeben).
