# TASK-021 – P7-T1 Einwilligung, Credentials und Commit-Fencing

Status: lokal implementiert und geprüft, 01.12.2026; Orchestrator-/Sicherheits-/SQL-Review ausstehend. Git-Teil von generate-check bleibt wegen der gewollten uncommitteten Generatänderungen rot.

Grundlage: AGENTS.md, ADR-007/008/009, TRD-001 R02/R04/R05 und TRD-004 §3.8, U36–U39, S11/F5. [ADR-013](../adr/013-sync-einwilligung.md) dokumentiert die durch die übergeordnete Umsetzungsvollmacht festgelegten Werte; keine erneute Nutzerfrage. Kein Commit, Push, Deployment, Railway-Variablenwechsel, EKD-Live-Zugriff oder Zugriff auf die rohe Übergabe.

## Umsetzung

GET/PUT `/v1/sync-consent` innerhalb der vorhandenen Auth-/CSRF-/Ausgabefences. DE/EN-Texte mit Zweck, Daten/verschlüsseltem Schlüssel, Frequenz, Retention und Widerruf. Start benötigt vollständige unveränderte Terms, Kontinuität und aktuellen Scope für alle Konto-Anlagen. Konto und Scope kommen ausschließlich aus der geprüften Sitzung. Hash über kanonisches Terms-JSON, vollständiger Text/Version/Zeitpunkt und Generation in PostgreSQL; Ereignistabelle erhält frühere Generationen. Gleiche aktive Terms ändern weder Generation noch Credential. Ungültige/stale Terms: 409 `invalid_request`; unbekannte Felder/fehlendes enabled: 400. Isoliertes LIVE: 403 `continuity_required`; reduzierter kontoweiter Scope: 403 `scope_revoked`. Private Antworten no-store. Kein Schlüssel im Consent-Body oder Log.

Migration 6 enthält Consent, Nachweishistorie, AES-GCM-Envelopes/Keyversionsmarker, native Wh-Intervalle, SoC-Messungen und Stream-Leases/Watermark. Zusammengesetzte Konto-/Anlagen-FKs, eindeutige fachliche Schlüssel, Null-/Qualitäts-/Intervallgrenzen und Wertebereiche. Nur Energieintervalle plus SoC, keine Rohantworten. Fixes parametrisiertes SQL an den I/O-Grenzen folgt dem bestehenden Registry-/Settings-Muster; keine neue SQL-Bibliothek.

Widerruf erhöht Generation und löscht Credential/Sync-State atomar. Standardmäßig sofortige transaktionale Messwertlöschung; explizites Behalten plant Löschung nach 6 Tagen 23 Stunden mit stündlicher/startgebundener Wartung und Betriebspuffer bis zur Siebentagesgrenze. Fence sperrt die Consent-Zeile bis zum Daten-/Watermark-Commit; DB-Trigger erzwingen aktiven Consent, Generation und eingewilligte Anlage bei Messwert-/Intervall-/State-Schreibversuchen zusätzlich. Ein gestarteter Providerabruf erhält dadurch kein Commitrecht nach Widerruf. Logout entfernt ausschließlich Session/LIVE-Credential.

`internal/credentials/stored`: AES-256-GCM aus Go-Standardbibliothek, zufällige Nonce, Konto/Keyversion als AAD, redigierte Formatierung, neutrale Fehler. CLI `server credentials rotate-master <next-version>` rotiert alle Envelopes und den Versionsmarker atomar; keine Ausgabe privater Inhalte. Optional `CREDENTIAL_MASTER_KEY_VERSION` (Standard 1), `CREDENTIAL_NEXT_MASTER_KEY` ausschließlich während der CLI-Rotation. **Keine neue Pflichtvariable**, kein Dependency-/Lizenzwechsel. Stoppen/Neustart/Secretwechsel nur durch Betreiber/Orchestrator gemäß operations.md.

## Akzeptanznachweise

- `TestCredentialAEADRejectsTamperingAndWrongScope`: Rundlauf, frische Nonces, falscher Master/Account/Keyversion, manipulierte Ciphertexte/Nonces, umetikettierte Version mit gleichem AES-Key, ungültige Schlüssellänge und redigierte Formatierung.
- `TestSyncRequiresVersionedConsentAndRevocation`: nur ausdrücklicher Start, vollständige Terms/Hash, idempotenter Start, fremde/isolierte Konten, verschlüsselte DB-Ablage, Logout erhält Consent und Credential, Widerruf löscht Credential/Leases/Messwerte; Wiederstart mit neuer Generation, explizites Behalten und fällige Löschung; kein Schlüssel im HTTP-Log.
- `TestConsentRevocationFencesRunningCommit`: zwei gleichzeitig offene echte PostgreSQL-Transaktionen. Widerruf hält den Consent-Lock, der schon gestartete Import wartet; nach Widerruf-Commit wird die alte Generation abgelehnt. Direkter INSERT ohne Anwendung-Fence wird ebenfalls vom DB-Trigger abgelehnt.
- `TestMasterRotationAtomicAndVersionFenced`: falscher Master rotiert nicht; erfolgreiche Rotation lässt sich mit dem neuen Master lesen; alter Prozess darf keine neuen Credentials schreiben.
- `TestConsentReducedScopeAndUnavailableMaster`: fehlender Master verweigert Start ohne Teilpersistenz; reduzierter Scope liest/ändert keinen kontoweiten Consent.
- `TestLocalizedTermsAndEvidence`, `TestCredentialMasterVersion`: vollständige DE/EN-Angaben, stabile Scope-Sortierung, Hash ändert sich bei Textänderung, gültige/ungültige Keyversion.
- Migrations-Roundtrip: 6 → 5 → 4 → 3 → 2 und wieder Up/Current mit echter PostgreSQL-Datenbank.

## Tatsächlich ausgeführte Gates

Alle Make-/Web-Läufe mit dem vorgegebenen Node-24-Pfad.

- `make format-check vet lint test`: Exit 0; Go-Lint ohne Befund, Go-Race-Tests bestanden. DB-Tests ohne TEST_DATABASE_URL überspringen ausdrücklich; separater PostgreSQL-Lauf folgt unten.
- `make postgres-test`: Exit 0 nach abschließender Ergänzung des State-Triggers und Reduced-Scope-Tests; disposable PostgreSQL 18, Race-Tests einschließlich neuer Consent-/Rotations-/Fencingfälle sowie Migration-Up/Down. Keine Produktivdatenbank.
- `make web-check`: Exit 0; npm ci (0 Schwachstellen), Typprüfung, ESLint, i18n/QR/Kontrast, 74 Unit-Tests in 10 Dateien, Build und Bundle-Trennung bestanden. Keine neue Oberfläche; keine neuen Screenshots nötig. Bestehende Vue-Stilwarnungen, Node DEP0169 und separater ECharts-Chunk über 500 kB bleiben bekannte Warnungen.
- `make openapi-lint`: Exit 0, 21 Operationen und Contract-Invarianten bestanden.
- `make generate-check`: Generatoren reproduzieren alle Dateien bytegleich. Anschließendes unverändertes `git diff --exit-code` meldet die beabsichtigten Go-/TS-Contractänderungen; Make Exit 2. **Dieses Gate ist noch rot** und nach dem Orchestrator-Commit erneut auszuführen. Kein Git-Gate umgangen oder Commit versucht.
- `make vuln`: Exit 0, keine Schwachstellen. `python3 scripts/licenses.py` und `git diff --exit-code -- docs/licenses`: Exit 0, 401 Datensätze, keine Notice-/Dependency-Änderung.
- `make build`: Exit 0, produktives Single Binary erzeugt.

- `cd web && npm run test:e2e -- auth.spec.ts`: Exit 0, **23/23 bestanden** (48,9 s), mit echtem Auth-/PostgreSQL-Simulator, Key-Persistenzprüfung, Fehlerzuständen, Axe/Reflow und bestehenden iPhone-/Pixel-/Desktop-Profilen. Keine neue Seite oder visuelle Änderung; keine neue visuelle Abnahme behauptet. Produktionsbuild danach erneut mit `make build` erzeugt.
- `git diff --check` und Credential-Musterprüfung aller 33 geänderten/neuen Dateien: ohne Befund. Keine Testschlüsseldatei oder rohe Kundenantwort gelesen. Node-Version: **v24.22.1**.

Kein GitHub-CI-/Staging-/G07-Nachweis behauptet.

## Offene Folgetasks und Freigaben

P7-T2 implementiert River, Scope-Revalidierung vor Background-I/O, Budget-/Leasekoordination, Upserts/Watermark und aktive Cancellation. P7-T3 liefert S11, freiwilliges Angebot U36, Fortschritt U38 und die Löschoption in der Oberfläche. Bis dahin kein sichtbarer Aufbewahren-Einstieg und keine Behauptung laufender Synchronisation. Der Consent-/Credential-Zustand bleibt beim Logout erhalten; das ist hier die überprüfte Voraussetzung für den späteren Worker.

P8 muss neue Tabellen in Export/Kontolöschung aufnehmen; Ereignishistorie kaskadiert bereits bei Konto-Löschung. Vor S11-Release benötigt G07 tatsächliche Backup-/Logfristen, Restore-Abgleich von Löschungen/Widerrufen, Löschüberwachung und Datenschutzabgleich. Kein juristischer Freigabenachweis. Externe 1.0.0-Blocker bleiben EKD-Nutzungsbedingungen/Drittanbieter-Erlaubnis und UUID-Eigentümerwechsel. Betriebswerte sind gemäß übergeordneter Vorgabe entschieden und kein weiterer Nutzerentscheidungsblocker.
