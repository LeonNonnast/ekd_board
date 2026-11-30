# TASK-004: Threat Model und öffentliche Texte

Status: implementiert und lokal geprüft, **Orchestrator-Review ausstehend**, 30.11.2026. Keine Commits, Pushes, Deployments oder EKD-Live-Requests.

Ergebnis: [ADR-007](../adr/007-threat-model-auth.md) ist angenommen vorbehaltlich Orchestrator-Review und Voraussetzung für P3-T3. Die dort benannten Auth-/Scope-/Consent-Tests sind Implementierungsaufträge, keine bereits ausgeführten Sicherheitstests.

## Review-Checkliste (Dokumentprüfung)

- [x] Keydiebstahl → HTTPS-POST, Ausschluss von Client-/Log-/SSE-Leaks, LIVE-AEAD/Prozessschlüssel/TTL/Neustart; Tests `TestLoginRejectsInsecureTransport`, `TestLiveCredentialExpiryAndRestart`, `auth-key-no-client-persistence`.
- [x] IDOR/Cross-Tenant → Route/Query/Cache/Job/Export mit Tenant und aktuellem Anlagen-Scope; negative Tests `TestRoutesRejectForeignInstallation`, `TestRepositoryRejectsCrossTenant`, `TestJobRejectsForeignScope`.
- [x] Session-Fixation → neue opaque ID, nur SHA-256 in DB, __Host-Cookieattribute, 12h/7d-Ablauf und Rotation; Tests `TestLoginReplacesSuppliedSession`, `TestSessionCookieAttributes`, `TestSessionIdleAndAbsoluteExpiry`.
- [x] CSRF → begründete Origin-/Sec-Fetch-Site-Entscheidung einschließlich Login und Logout; Tests `TestUnsafeRoutesRejectCrossOrigin`, `TestLoginRejectsMissingOrNullOrigin`.
- [x] XSS → P1-CSP, kein v-html, i18n ohne HTML; Tests `TestSecurityHeaders`, `auth-untrusted-labels-render-as-text`, `i18n-no-html`.
- [x] Leaks → no-store, begrenzte Logfelder ohne private Inhalte, Request-ID-Fehler; Tests `TestPrivateResponsesNoStore`, `TestLogsExcludeSecretsAndProviderErrors`, `TestErrorsExposeRequestIDOnly`.
- [x] Widerrufsraces → sofortige Sitzungssperre/Keyentfernung/SSE-Ende, getrenntes SYNC-Fencing; Tests `TestLogoutFencesInflightResponse`, `TestConsentRevocationFencesRunningCommit`, `TestLogoutDoesNotRevokeSync`.
- [x] Weitere AGENTS-Vorgaben zu Consent, persistierter Verschlüsselung, Scope-Revalidierung, Providerbudget und unbekannten Keys erfasst; ADR-008 bleibt verbindlich. Kein Keyhash als Kontoanker/Mergekriterium; Verifier ausschließlich als separater Kontinuitätsnachweis.
- [x] Login-Missbrauch mit konkreten IP-/Globallimits, Größen-/Formatvorprüfung und §8-Text; Phishing, QR ohne Key, Passwort-Manager und CLI-/Metrikschutz jeweils mit konkreten Tests erfasst.
- [x] Alternativen, Konsequenzen und Restrisiken dokumentiert; U14 abgewogen; R04/R06/R07 verlinkt. Nur externe Releaseblocker Nutzungsbedingungen und UUID-Eigentümerwechsel; technische Gates/Review bleiben erforderlich.
- [x] Nutzerkorrekturen zu Laien-UX, Info-Sheets, Smartphone und Darstellungs-Presets in ADR-006/TRD-004 übernommen.
- [x] Landing/Metadaten DE/EN von Kosten-/Werbeversprechen und Entwicklungsstatus bereinigt; nicht verfügbare Funktionen und Login-CTAs ausgeblendet, `/app/login` ohne Formular als Landingpage.
- [x] Impressum mit vorgegebenen Anbieterangaben; Datenschutz DE/EN zu Railway/PostgreSQL/Logs/Sitzungs-Cookie/EKD/Einwilligung/Export/Löschung/Rechten, ohne unbelegte Zusagen zu Hostingregion oder abgeschlossenen Verträgen. Quellen in der Seite verlinkt: [Railway Privacy](https://railway.com/legal/privacy), [DPA](https://railway.com/legal/dpa), [LfD-Kontakt](https://www.lfd.niedersachsen.de/startseite/wir_uber_uns/kontakt_und_anfahrt/kontakt-und-anreise-56182.html), abgerufen 30.11.2026. Host-Log-/Backupfristen vor Inbetriebnahme mit tatsächlichem Betrieb abgleichen; keine Fristen erfinden.

- [x] ADR-015 umgesetzt: Positionierungstexte und Szenen 1–6 DE/EN, Titel/Meta, TRD-002 L02/TRD-004 S01; Trackingfreiheitszusage aus Datenschutz entfernt. Katalogtest um „kein Tracking“/„no tracking“ und entsprechende Tracker-Formulierungen ergänzt; Komponententests prüfen Szenentexte und Speicherhinweis, E2E prüft Hero/Metadaten.

## Ausgeführte Gates

Finale Toolchain: Go 1.27.4 aus go.mod, Node 24.22.3 unter `/tmp/node-v24.22.3-linux-x64/bin`. Der erste Lauf mit System-Node 22.22.1 meldete Engine-Warnungen; mit gepinnter Version wiederholt. Keine Dependency geändert.

| Befehl | Ergebnis |
|---|---|
| `make format-check lint vet test web-check build` (Node-PATH wie oben) | Exit 0; Go-Lint ohne Befunde, Web-Lint ohne Warnungen, Typprüfung/Build erfolgreich, Go-Race-Tests erfolgreich; Vitest 5 Tests bestanden. npm audit bei npm ci: 0 Schwachstellen. |
| `make build` nach letzter Absatzabstands-Korrektur | Exit 0, Vue-Build und eingebettetes Go-Binary erfolgreich. |
| `cd web && npm run test:e2e` (Node-PATH wie oben) | Exit 0; 6 Tests bestanden. Ein zuvor mehrdeutiger Selektor für die Sprachauswahl wurde präzisiert; keine Prüfung deaktiviert. |
| `git diff --check` | Exit 0. |
| `make postgres-test` | Nicht betroffen: keine Datenbank-/Migrationsänderungen; allgemeiner Go-Test ersetzt ausdrücklich keinen echten DB-Nachweis. |

E2E erzeugt unter `web/test-results/public-public-pages-layout-{360,768,1280,iphone,pixel}/` je Profil 8 DE/EN-Vollseitenbilder (`/`, `/app/login`, `/impressum`, `/datenschutz`) plus eine dunkle Landingansicht. iPhone-13-/Pixel-7-Profile mit Chromium-Emulation, keine Behauptung eines Tests auf echter Hardware oder Safari. Überlauf und 48-px-Touch-Ziele automatisiert geprüft, keine API-/externen Assetanfragen oder Cookies auf den öffentlichen Seiten. Landing-Screenshots 360/768/1280 und mobile Rechtstexte visuell auf Abstände/Umbruch geprüft. Die Screenshots sind generierte, nicht versionierte Review-Artefakte.

Nicht Bestandteil dieses Nachweises: Auth-Implementierung/-Tests, neue OpenAPI-/SQL-Artefakte, Live-Contract-Aufrufe, GitHub-CI, Deployment oder G07-Freigabe. Bestehender Provider-Spec-Lintfehler aus TASK-001 bleibt unverändert dokumentiert. npm meldet das bestehende Installationsskript von vue-demi als nicht durch allowScripts abgedeckt; keine Freigaberegel geändert.


## Nachbesserung ADR-015 (30.11.2026)

Review-Befunde zu Hero/Unterzeile, Szenen 2–5 DE/EN, Titel/Meta, Trackingfreiheitszusage und Test-Verbotsliste behoben. TRD-002 L02 und TRD-004 S01 einschließlich Querverweis in Abschnitt 9 ausgerichtet; CHANGELOG ergänzt. Bestehende Kontoanker-Regeln in AGENTS.md/TRD-001 R04 geprüft: ADR-008 Option (b)+(c) bereits übernommen. Kein Eingriff in Auth, Datenbank, Migrationen oder Dependencies.

Erneut auf dem nachgebesserten Stand mit Node 24.22.3 (`PATH=/tmp/node-v24.22.3-linux-x64/bin:$PATH`) ausgeführt:

| Befehl | Ergebnis |
|---|---|
| `make format-check lint vet test web-check build` | Exit 0; Go-Lint 0 Befunde, Web-Lint ohne Warnungen, Go-Race-Tests erfolgreich, 5/5 Komponententests, Typprüfung und Single-Binary-Build erfolgreich; npm audit 0 Schwachstellen. Bestehende vue-demi-Installationsskriptwarnung unverändert. |
| `cd web && npm run test:e2e` | Exit 0; 6/6 bestanden, einschließlich aktualisiertem Hero DE/EN und Titel/Meta. Screenshots erneut für 360/768/1280 px, iPhone 13 und Pixel 7 erstellt; Landing DE in allen fünf Profilen visuell geprüft: Abstände und Umbruch ohne Überlappungen. |
| `git diff --check` | Exit 0. |
| `make postgres-test` | Nicht betroffen, keine DB-/Migrationsänderungen. |

Secret-Präfixprüfung aller getrackten/ungetrackten, nicht ignorierten Dateien: kein Treffer für das vom Review benannte Präfix. Keine EKD-Live-Requests und kein Zugriff auf raw/. Kein Commit, Push, CI- oder Deployment-Nachweis. Orchestrator-Review bleibt ausstehend; externe Releaseblocker bleiben EKD-Nutzungsbedingungen und UUID-Verhalten bei Eigentümerwechsel.

## Nachbesserung Diagrammbeschriftungen (30.11.2026)

Verbliebenen Review-Befund behoben: Diagramm verwendet „Sonne“ und „Batterie“ (DE) sowie „Sun“ (EN), passend zur Szenenüberschrift und ADR-015. CHANGELOG ergänzt; keine DB-, Auth- oder Dependency-Änderungen.

Erneut mit Standard-PATH (Node 22.22.1) ausgeführt:

- `make format-check lint vet test web-check build`: Exit 0; Go-Race-Tests, 5/5 Komponententests, Typprüfung und Builds erfolgreich. npm meldet Engine-Warnungen für die ältere Node-Patchversion; Audit: 0 Schwachstellen.
- `cd web && npm run test:e2e`: Exit 0; 6/6 bestanden. Screenshots erneut erzeugt, Landing DE bei 360/768/1280 px sowie iPhone 13 und Pixel 7 visuell geprüft: Beschriftungen ohne Überlappungen.
- `make postgres-test`: nicht betroffen, keine DB-/Migrationsänderungen.

Kein Commit, Push, Deployment oder EKD-Live-Aufruf. Orchestrator-Review und externe Releaseblocker unverändert.

## Offene Review-Punkte

Orchestrator-Review vom 30.11.2026 (Gates erneut ausgeführt und grün). Diese Punkte sind nicht blockierend und noch offen:

- `docs/adr/007-threat-model-auth.md` (Abschnitt „Scope“): verweist auf „ADR-009“ für Budgetprioritäten, das Dokument existiert noch nicht (laut Roadmap geplant als `docs/adr/009-ekd-abrufbudget.md`). Beim Anlegen von ADR-009 verlinken oder bis dahin als ausstehend kennzeichnen.
- `web/src/i18n.ts` (`privacySections`, „Speicherdauer, Export und Löschung“, DE): „Auskunft zu den für Sie relevanten Fristen erhalten Sie dort ebenfalls“ – „dort“ bezieht sich grammatisch auf das Hosting statt auf die Kontaktadresse; EN sagt korrekt „at that address“. DE angleichen („über die Kontaktadresse“).
- `docs/manual.md`: nennt im DE-Teil „Speicher“ und im EN-Teil „solar panels“, die Landing-Grafik zeigt „Sonne“/„Batterie“ bzw. „Sun“/„Battery“. Handbuchbegriffe an die sichtbaren Beschriftungen angleichen.
