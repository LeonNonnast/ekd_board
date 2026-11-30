# TASK-011: P4-T1 Live-Poller, SSE und Refresh

Status: implementiert am 30.11.2026; Orchestrator-Review und Railway-Staging-Nachweis offen. Kein Commit, Push oder Deployment. Verbindliche Grundlage: TRD-001 R04/R05, TRD-003 D06, TRD-004 U19/U20/U47/U62/U63, ADR-007/008/009/016/017/018 und [ADR-019](../adr/019-live-sse-koordinator.md).

## Umsetzung

- `internal/live`: referenzgezählter Poller je Konto/Anlage, bedarfsabhängiger Start/Abbruch; mehrere Keys/Tabs teilen Abrufe. Grundintervall zwei Minuten, N aktive Anlagen je Konto indikativ 2×N Minuten, zusätzliche Verlängerung bei Budgetpause. Kurz zusammenfallende Refresh-Anfragen teilen auch fehlgeschlagene Versuche (eine Sekunde Zusammenfassungsfenster nach Abschluss); erfolgreiche Werte zusätzlich P3-T2-Frische-TTL. Keine automatischen HTTP-Retries und kein Nachholen ausgefallener Ticks.
- Authentifizierte GET-SSE- und POST-Refresh-Routen hinter Transport-/Session-/CSRF-/Anlagenguard; Fremdanlage 404 ohne Stream. Ausgabefencing je Empfänger gegen Logout/Rotation/Scope-Entzug, Auth-Scopeprüfungen je Sitzung gebündelt. P3-T2-RAM-Cache invalidiert bei Widerruf, keine zusätzlichen Tabellen oder Energie-/Keypersistenz. Uneindeutiger Kontoanker bleibt sitzungsisoliert und belastet alle ermittelten Kontoanker.
- Erster Event snapshot nach erstem Abrufversuch; Reconnect immer neuer snapshot ohne Replay. Monotone Dezimal-IDs je Verbindung. update/status/heartbeat, explicit null für fehlende Wattwerte; vorhandene Kanäle als gemeldete Felder, Abrufzeit fetchedAt in UTC statt erfundener Messzeit. Bei >15 Minuten zusätzlich stale, bei 429 throttled/retryAt mit erhaltenen letzten Werten nur bei eigenem gültigem Scope.
- Getestete KPI-unabhängige Flusszerlegung und Kategorien für lokalisierte Satzvorlagen. Nur eindeutige bilanzierte Kanten; fehlende Batterie oder andere fehlende Kanäle, mehrdeutige Zuordnung und unbestätigte Batterierichtung bleiben unavailable. Fehlende Wärmefelder/unklare Geräteinklusion rechtfertigen keine Aufteilung. Kein Frontend berechnet Flüsse; dieser Task ergänzt keine Browser-Messwertansicht.
- Acht gepufferte Events, Trennung langsamer Empfänger, 100 ms Schreibdeadline je Event. Heartbeat alle 20 Sekunden (<30 Sekunden als Proxy-Auslegungsziel); Railway-Proxy ist lokal nicht nachgewiesen. SIGTERM stoppt Poller/SSE-Nachfrage vor HTTP-Shutdown; DB und Sitzungsspeicher werden danach geschlossen.
- OpenAPI auf 21 Operationen erweitert; LiveReading/FlowSummary und geforderte Statusnamen, Go-/TS-Generierung, inerte Refresh-Stubs ohne Auth-Konfiguration. Keine neue Dependency/Lizenz/Migration. Dokumentation und DE/EN-Handbuch aktualisiert; angenommener Anlagen-UUID-Kontoanker nach ADR-008 (b+c) bleibt unverändert.

## Akzeptanznachweise

Fake-Uhr mit Go `testing/synctest`, ohne reale Wartezeiten:

- `TestLiveFiveTabsStopAndReconnect`: fünf Abonnenten, ein sofortiger Abruf, ein weiterer nach zwei Minuten, letzter Disconnect stoppt Abrufe auch nach weiteren 20 Minuten; Reconnect beginnt mit snapshot.
- `TestLiveDifferentKeysSharePollerAndAccountsStaySeparate`: verschiedene Sitzungen teilen einen Konto-/Anlagen-Poller; fremde Konten nicht. Widerruf einer Sitzung beendet keine fremde Sitzung.
- `TestLiveThrottlePreservesValuesAndRefreshWaits`: 429 erhält fetchedAt/Werte und Pause; Refresh umgeht sie nicht.
- `TestLiveSlowConsumerAndInflightCancellation`: Sendepuffer begrenzt, letzter Empfänger cancelt laufenden Abruf.
- `TestSSEHeartbeatMonotoneIDsLogoutAndShutdown`: 20-s-Heartbeat, monotone IDs, no-store, sofortiges Wecken bei Widerruf/Shutdown.
- `TestLiveMultiInstallationDelayAndThrottleReconnect`: drei aktive Anlagen → sechs Minuten, Snapshot/Status auch während langer Pause ohne bisherige Werte.
- `TestSSEStaleAndScopeLossFenceQueuedValues`: stale nach mehr als 15 Minuten, throttled bleibt sichtbar; Scopeverlust stoppt Werte und liefert terminalen Status.
- `TestSSELogoutCancelsRunningScopeCheck`: Widerruf cancelt auch eine gerade laufende Scopeprüfung, ohne deren Timeout abzuwarten.
- `TestLiveRefreshCoalescesFirstFailedAttempt`: erster manueller Refresh verursacht auch bei Providerfehler nur einen Versuch.
- `TestLiveFlowDecomposition`: Nacht mit echter PV-Null, Export, Ladung, Entladung, mehrdeutige Quellen/Senken, unbalancierte Werte, abgeleitete Batterierichtung und fehlende Kanäle/Batterie; null bleibt null.

Echte disposable PostgreSQL-Datenbank und synthetischer Provider, keine EKD-Live-Requests:

- `TestLiveSSEAuthLogoutForeignScopeAndRefresh`: Fremdanlage 404 ohne Stream; echte TLS-Verbindung erhält als ersten Event snapshot mit Abrufzeit, manueller Refresh liefert snapshot; Logout beendet den Stream mit session_ended und EOF.
- `TestLiveGrantChecksReducedScopeAndExpiryBeforeEmission`: reduzierte Scopes, Sitzungsablauf und budgetbedingt nicht erneuerbarer Scope verhindern jede weitere Datenausgabe; Scopeverlust/session_ended/throttled korrekt zugeordnet.

## Lokale Gates

Toolchain: vorhandenes Go gemäß go.mod, Node **24.22.3** über `PATH=/tmp/node-v24.22.3-linux-x64/bin:$PATH`. Der erste Web-Versuch mit System-Node 22.22.1 scheiterte am bestehenden TypeScript-Skript; mit gepinnter Toolchain erneut ausgeführt. Ein erster Go-Lint fand zwei neue Format-/Staticcheck-Befunde, beide behoben. Ein paralleler `npm ci` entfernte kurzfristig das lokale ESLint während `make lint`; nach Abschluss der Installation erneut ausgeführt. Ein neuer Test für Logout während laufender Scopeprüfung hatte zunächst ein Race in seinen Testflags; diese verwenden nun atomare Bool-Werte, der Race-Lauf wurde wiederholt. Keine Regeln deaktiviert.

- `make openapi-lint`: bestanden, einschließlich aller Invarianten für 21 Operationen.
- `make generate-check`: **Exit 2**. Erster Schritt meldet `Generated files reproduce byte-for-byte.`; der zweite, unveränderte `git diff --exit-code` meldet die absichtlichen Go-/TS-Contractänderungen gegen den bisherigen Index. Git ist schreibgeschützt; keine Index-/Commit-Manipulation. Orchestrator muss die Änderungen übernehmen und den vollständigen Check danach wiederholen. Gate ausdrücklich nicht als grün ausgewiesen.
- `make format-check`, `make vet`, `make lint`, `make test`: bestanden.
- `make postgres-test`: bestanden, einschließlich echter neuer TLS-/SSE-/Scope-/Ablauf-/Budgetprüfungen und bestehender Auth-/Budget-/Migrationsregressionen.
- `make vuln`: bestanden, `No vulnerabilities found.`
- `go test -race -run 'Live|SSE' ./internal/...`: bestanden. Ohne TEST_DATABASE_URL überspringen Auth-Integrationstests ausdrücklich; deren tatsächlicher Lauf erfolgt über `make postgres-test`.
- `make web-check`: bestanden, vollständige DE/EN-Prüfung, acht Unit-Tests, Typen/Lint/Build.
- `make build`: bestanden.
- Browserregression `cd web && npm run test:e2e`: bestanden, **29 Tests** einschließlich Screenshots 360/768/1280 px und iPhone/Pixel sowie axe-Prüfungen.
- `git diff --check`: bestanden.

## Offen

Orchestrator-Review (insbesondere Auth-/Sicherheitsfencing), Übernahme generierter Dateien und vollständiger generate-check. Railway-Staging-/Proxy-Smoke bleibt G07; 20-s-Heartbeat ist Implementierungsnachweis, kein gemessener Railway-Betrieb. Browser-Dashboard/Lifecycle/Countdown sind separate Roadmaptasks. Providerbeweislücken (Batterierichtung, Geräteinklusion) bleiben explizit und sperren unbestätigte Herkunftsaussagen. Extern vor öffentlichem 1.0.0 blockierend: EKD-Nutzungsbedingungen/Drittanbieter-Erlaubnis und UUID bei Eigentümerwechsel.

## Review-Nachbesserung 30.11.2026

Die fünf Befunde wurden gezielt bearbeitet: Entfernungsgrund je Abonnement, kein Abmeldestatus bei Shutdown/Überlauf oder weiterhin erlaubter Anlage nach Scope-Hook; Poll-Abbruch als provider_unavailable und Refresh-Abbruch als HTTP 503; schlüsselgebundene Fehler entfernen ausschließlich die betroffene Sitzung und erlauben einen Versuch mit einer anderen Grant. Das gilt auch für isoliertes LIVE. AccessError-Throttling übernimmt retryAt in den Poller und pausiert Scope-Neuversuche. Die im Review erlaubte Alternative begrenzt Schreib-I/O unter dem globalen Auth-Fencing auf 100 ms je Event; Restgrenze bei mehreren Verbindungen und doppelter Statusausgabe siehe ADR-019.

Neue Regressionen: `TestSSERemovalDoesNotInventLogout`, `TestLiveSessionFailureUsesAnotherGrant` (401/KeyInvalid/403), `TestLiveAccessThrottleRetainsRetry`, `TestLiveCanceledPollAndRefreshAreNotLogout`, `TestSSEBlockedWriteBoundsAuthFence`. Bestehender Heartbeat-/Shutdown-Test prüft jetzt ausdrücklich das Ausbleiben von session_ended bei Stop. PostgreSQL-/TLS-Test `TestLiveSSEAuthLogoutForeignScopeAndRefresh` unterscheidet echten Logout, Shutdown und eine Scope-Reduktion mit weiterhin freigegebener abonnierter Anlage.

Erneut ausgeführt mit Node 24.22.3 (`PATH=/tmp/node-v24.22.3-linux-x64/bin:$PATH`):

- `make format-check lint vet test build`: bestanden; golangci-lint 0 issues, vollständiger Race-Lauf und Go-/Web-Build.
- `make web-check`: bestanden; vollständige DE/EN-Kataloge, acht Unit-Tests, Typen/Lint/Build.
- `make postgres-test`: bestanden, einschließlich aller drei TLS-Szenarien. Im ersten Nachbesserungslauf wählte der erweiterte Test fälschlich das erste Element einer ungeordneten Anlagenliste für den negativen Scope-Test. Die Auswahl erfolgt jetzt explizit über die externe UUID der nicht freigegebenen Anlage; danach vollständiger DB-Lauf grün.
- `make openapi-lint`, `python3 scripts/check-generated.py`, `make vuln`, `git diff --check`: bestanden. Generierung bytegleich; der vollständige Git-basierte `generate-check` bleibt wegen der bestehenden uncommitteten Contractänderungen bis zur Übernahme durch den Orchestrator offen.

`cd web && npm run test:e2e`: bestanden, **29 Tests** einschließlich Screenshots 360/768/1280 px sowie iPhone/Pixel und axe. Kein Commit/Push/Deployment; keine EKD-Live-Requests.
