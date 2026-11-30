# TASK-008: Kontoweites Budget und privater RAM-Cache (P3-T2)

Status: lokal umgesetzt und geprüft, 30.11.2026; SQL-/Sicherheitsreview und Commit durch Orchestrator ausstehend. Grundlage: ADR-008/009/017, TRD-001 R04/R05, TRD-004 U62/U63. Keine Commits, Pushes oder Deployments.

## Umsetzung

Migration 2: provider_budget mit UUID-Kontoanker und Viertelstundenzählern, persistenter Sperr-/Probe-Zustand und Wiederanlauf-Guard. sqlc 1.31.1 erstmals aktiv, eigenes gepinntes Toolmodul mit Prüfsummen; Generierung samt Driftprüfung.

internal/budget reserviert unter Konto-Row-Lock über vier Buckets bis 50 Versuche; Prioritätsreserven 50/48/46/44. Auch Fehler und 304 zählen. Vorauflösung ausschließlich mit prozesslokalem HMAC-Fingerprint, 50er-Grenze, höchstens 10.000 Einträgen und 60-Minuten-Inaktivitäts-TTL; atomare Nachbuchung ohne Kappung. 429-Pause mit Jitter/Retry-After, einzelnem Wiederanlaufversuch und Revisionsschutz. Status liefert retryAfterSeconds ohne Budgetverbrauch. Fehlgeschlagene Sperrpersistierung sperrt weitere Reservierungen der Store-Instanz bis zur Wiederherstellung.

internal/provider/cached bindet Singleflight/LRU an Konto, Session/isolierten Zugriffskontext, Scope-Generation, Anlage, Methode und Query. NOW 2 Minuten, laufende Historie 5 Minuten, abgeschlossene Zeiträume höchstens bis Zugriffsende; Metadaten ohne Frische-TTL. Autorisierung auch bei Cachetreffern und nach I/O, tiefe Kopien, eigene ETags, 304 nur mit vorhandenem Body. Revoke löscht Body/ETag und verwirft laufende Ergebnisse. Eintrags-/Byte-Grenzen, keine Energie-/Keypersistenz, keine automatischen Retries oder Poller.

Migrationstests sind pro Paket in eigenen Schemas isoliert. Lizenzinventur erfasst sqlc und alle Fachpakete; bestehende atob-Lizenzexpression nach Lesen der Originaldatei zugelassen. Unvollständige nicht-optionale npm-Installationen brechen die Inventur ab. README, ADRs, TRDs, Roadmap, Betrieb, DE/EN-Handbuch und Changelog aktualisiert. Anlagen-UUID-Kontoanker in AGENTS/R04 war bereits korrekt gemäß ADR-008.

## Akzeptanznachweise

| Fall | Test |
|---|---|
| 20 gleichzeitige identische Anfragen: 1 Upstreamaufruf und 1 Reservierung | TestTwentyConcurrentRequestsSingleflight |
| 100 PostgreSQL-Konkurrenten: exakt 50 Erlaubnisse; 51. auch nach Neustart gesperrt | TestPostgresBudget/parallel_exact_bound_and_restart |
| Backfill verweigert, Login kann verbleibende Reserve nutzen | priority_capacity |
| Ältester Bucket fällt exakt an Viertelstundengrenze heraus | four_buckets_exact_boundary |
| 429 persistent, Jitter 1–15 s, längeres Retry-After; genau 1 Probe aus 20 Konkurrenten; alter Abschluss löscht keine neue Sperre | 429_persisted_pause_and_single_recovery_probe |
| Paralleler Fingerprint-Zähler, zufälliges Prozessgeheimnis, Kapazität/TTL | TestPrelogin |
| Zwei unbekannte Keys buchen 60 Versuche, keine Kappung/Doppelbuchung, weiterer Versand gesperrt | prelogin_reconciliation_over_limit_exactly_once |
| Gleiche Anlage in A/B, neue Scope-Generation, Entzug während I/O | TestTenantScopeIsolationAndInFlightRevocation |
| Autorisierung bei Treffern, Größenlimit, tatsächliche LRU-Verdrängung | TestAuthorizationOnHitsAndLRUBounds, TestLRUEvictsLeastRecent |
| Eigene Validatoren/304 mit erneuter Reservierung, tiefe Kopien und zeitabhängige TTL | TestTTLConditionalAndCopies, TestHistoryTTLs |
| Budget-/DB-Fehler, Abbruch wartender Empfänger | Test429AndBudgetFailure, TestCanceledWaiterDoesNotCancelLeader, TestPauseWriteFailureIsFailClosed |
| Up/Down/Up im isolierten PostgreSQL-Schema, Wiederanlaufpause | TestBudgetMigrationRoundTrip, fresh_database_guard |

Alle Testdaten synthetisch. Keine Live-Provideraufrufe, kein Zugriff auf Testschlüssel oder Übergabe-raw-Verzeichnis.

## Lokale Gates

Bestanden: make generate-check, make format-check, make vet, make lint, make test (go test -race ./...), make postgres-test (PostgreSQL 18.3 im wegwerfbaren Docker-Container), make vuln (keine erreichbaren Schwachstellen), make web-check, make build, make openapi-lint, python3 scripts/licenses.py, git diff --check.

Go 1.27.4. Web-Gates abschließend mit vorhandenem Node 24.22.3 aus /tmp/node-v24.22.3-linux-x64/bin ausgeführt. Früherer Durchlauf mit System-Node 22.22.1 bestand mit Engine-Warnungen. Unter Node 24 bleibt ein npm-Hinweis zum vorhandenen vue-demi-Postinstall ohne Gatefehler. Lizenzinventur: 388 Einträge, Originaltexte erhalten. Keine UI-Änderung, daher keine zusätzlichen E2E-/Screenshots. Keine Aussage zu GitHub-CI oder Railway-Deployment.

## Integrationsgrenzen

Keine bisher inerte HTTP-Route ist hier mit privaten Daten verbunden. Auth muss Konto/Session/Scope serverseitig bestimmen, vor jedem unbekannten Versuch Prelogin reservieren und vor weiteren Abrufen nachbuchen, eigene Berechtigung aktuell prüfen und Revoke an alle betroffenen Clients weiterreichen. Der spätere Live-Koordinator übernimmt Sichtbarkeitsleases, Mehranlagen-Fairness und UI-Countdown. Sync/Worker bleiben separat consentgebunden.

Prioritäten schaffen Vorrang über verfügbare Plätze, keine präemptive Warteschlange. Externe EKD-Nutzung, unbekannte gemeinsame Providerkonten und parallele unbekannte Keys vor Auflösung verhindern gemäß ADR-009 eine absolute 429-Garantie. Vor öffentlichem 1.0.0 extern offen: EKD-Nutzungsbedingungen und UUID-Verhalten bei Eigentümerwechsel. SQL-/Security-Review, CI, Staging/Restore und G07 bleiben Freigabenachweise des Orchestrators.
