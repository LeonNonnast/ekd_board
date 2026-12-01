# TASK-024: P8-T1 Mehr, Export und Kontolöschung

Status: implementiert und lokal geprüft; U42 bleibt bezüglich belegter Backupfrist offen. Orchestrator-/Auth-/SQL-Review und G07 ausstehend. 01.12.2026. Auftrag: TRD-001 R06, TRD-004 U40/U42/S12. Entscheidung: [ADR-030](../adr/030-export-und-kontoloeschung.md).

## Ergebnis

- Mehr enthält die geforderten Gruppen einschließlich Meine Daten; Aufbewahren und Mein Schlüssel sind getrennt. Bestehende Sprache/Theme/Startseiten-/Anlagen-/Tarif-/Hilfe-/Logout-Abläufe bleiben angebunden.
- Contract-first: POST Export liefert 202/ready; GET liefert ZIP statt des bisherigen unimplementierten JSON-Payloads. Generierte Go-/TS-Verträge aktualisiert.
- Synchroner Repeatable-Read-Export ohne Providerzugriff, maximal 32 MiB Gesamtinhalt, vier RAM-Archive/Prozess, eines/Konto, fünf Minuten Downloadgültigkeit. Einstellungen/Preise/Consent-Historie/aufbewahrte Energie und SoC als CSV mit lokalisierten und stabilen Maschinen-Spaltennamen; LIESMICH, native Einheiten, Quellen/Abrufstand und aktive/Basis-Definitionen samt Version/Hash. Keine Schlüssel, Credential-Envelopes, Verifier oder Sitzungs-Hashes.
- Vollständiger Scope und Kontinuität für Export/Löschen; fremder Export identisch 404, reduzierte Rechte verweigert, no-store und unveränderte PWA-Positivliste.
- Zweistufige Löschung im Bottom-Sheet: Liste, dann explizite Checkbox und endgültiger Knopf. Öffentliche Abschlussmeldung nach Cookie-/Querybereinigung.
- Migration 8: Budget-FK verhindert spätes Wiederanlegen; Audit-Ereignisse ohne Kontobezug. Transaktionaler River-Abbruch/Entfernung, Consent-/Commit-Fence, Cascades für sämtliche Tenant-Daten; RAM-Keys, Cache, Streams und Archive werden nach Commit invalidiert. Ein erwarteter FK-Fehler durch eine verspätete 429 eines gelöschten Kontos sperrt keine anderen Mandanten; echte Persistenzfehler bleiben fail-closed.
- Kontrollierter Consent-/Lease-Monitor cancelt laufendes Provider-I/O auch im separaten Poll-only-Worker, unabhängig vom DB-Commit-Fence.
- README, AGENTS, Systemstand, Betrieb, Handbuch DE/EN, TRDs und Changelog aktualisiert. Keine neue Dependency, Pflichtvariable, Railway-Änderung oder Provideränderung. Keine echten EKD-Anfragen.

## Prüfungen

Node 24.22.1 über den vorgegebenen PATH; alle Prüfungen lokal, keine GitHub-CI-/Deploymentaussage.

| Befehl | Ergebnis |
| --- | --- |
| `make format-check lint vet test` | grün; Go mit Race-Detector |
| `make postgres-test` | grün; echte disposable PostgreSQL 18, Migration-Up/Down, generischer Löschtest und laufendes Worker-I/O |
| `make web-check` | grün; DE/EN/Verbotswörter, Kontrast, Typen, Lint, 10 Vitest-Dateien / 74 Tests, Build und Bundlegrenzen |
| `make build` | grün; Vue-Build und eingebettetes Go-Binary |
| `make openapi-lint` | grün; 21 Operationen und Contract-Invarianten |
| `make generate-check` | Generierung bytegleich; anschließendes Git-Diff-Gate rot wegen der beauftragten, noch uncommitteten Go-/TS-Vertragsänderungen. Nach Orchestrator-Commit erneut ausführen. Kein Gate verändert. |
| `make vuln` | grün; keine bekannten Schwachstellen gefunden |
| `python3 scripts/licenses.py` | grün; 412 Lizenzdatensätze und bytegleiche Reproduktion. Nur Reihenfolge vorhandener pgx-Abhängigkeiten durch geänderten Importgraphen aktualisiert; keine neue Abhängigkeit. Nachgeschalteter Git-Abgleich gegen HEAD bis zum Commit entsprechend rot. |
| `cd web && npm run test:e2e` | erster Gesamtlauf 98/98 grün; gezielter Abschlusslauf `-- data-rights.spec.ts` 8/8 grün einschließlich 320 px/200 %, Fokus und aktiver Aufbewahrung. vollständiger Abschlusslauf `-- --workers=2`: **100/100 grün (3,0 min)** |
| `git diff --check` | grün |

ESLint meldet weiterhin Formatwarnungen ohne Fehler; Vite weist auf den vorhandenen großen History-Chunk hin, die eigentliche Bundleprüfung besteht. Ein Wiederanlauf von E2E während `npm ci` fand kurzzeitig kein Playwright-Binary; danach wurde der vollständige Lauf mit installierten Abhängigkeiten erneut gestartet. Dieser Wiederholungslauf endete nach 56 bestandenen Tests durch SIGTERM (Exit 143), ohne gemeldeten Testfehler. Für den abschließenden Gesamtlauf werden deshalb zwei Playwright-Testworker verwendet; keine Tests werden ausgelassen. Keine Tests oder Gates abgeschaltet. Screenshots unter `web/test-results/data-rights-*`, einschließlich Hell/Dunkel und Löschschritten; 360-/768-/1280-/iPhone-Bilder visuell geprüft.

Automatisierte fachliche Nachweise: vollständiger Tabelleninventar-Test aus `account_id` und transitiven FKs mit expliziter Regel je Tenant-Tabelle; nach DELETE null Kontotreffer in allen Tabellen, keine Jobs oder RAM-Keys/Exporte, parallele Sitzungen ungültig, anderer Mandant weiter nutzbar. Neue unbekannte Tenant-Tabelle lässt den Test fehlschlagen. Aktiver Providerrequest wird nach DB-Löschung abgebrochen, späterer Consent-Commit und Budgetaufbau abgelehnt. ZIP-Inhalte, keine Schlüssel, lokalisierte Header, Formelentschärfung, Ablauf und Größenbegrenzung geprüft. E2E umfasst echte HTTPS-Anmeldung/DB/Simulator, Download, beide Löschschritte mit Tastaturfokus, erfolgreiche Neuanmeldung mit leerem neuen Konto, Fehler inline, DE/EN und axe/Screenshots bei 320/360/768/1280 px sowie iPhone/Pixel, Hell/Dunkel und 100/200 % Schriftgröße.

## Offene Punkte

Die Betriebsdoku enthält weiterhin **keine nachgewiesene Backup-Löschfrist**. Die Oberfläche nennt diese Grenze ehrlich samt Kontakt. U42 ist deshalb in diesem Punkt nicht vollständig abgenommen. Der Betreiber muss tatsächliche Retention/Restore-Sperren dokumentieren und belegen; keine erfundene Zahl und keine Railway-Änderung ohne Orchestrator. Review/G07 und externe 1.0.0-Blocker (EKD-Erlaubnis/UUID-Eigentümerwechsel) bleiben offen. Keine Commits, Pushes, Deployments oder GitHub-CI-Erfolge behauptet.
