# V1-Roadmap ab P2 (überarbeitet, UX-zentriert)

Stand: 30.11.2026. Verbindliche Phasenliste gemäß Orchestrator-Auftrag. Grundlagen: [AGENTS.md](../../AGENTS.md), ADR-001 bis 006, [ADR-008](../adr/008-kontoanker-anlagen-uuid.md), TRD-001 bis 004 und [EKD-Vertrag](../../contracts/providers/ekd/README.md). P1 ist als `c26f9ea` committet; keine erneute P1-Implementierung in P2-T1. P1-CI/Deployment dadurch nicht nachgewiesen.

Übergeordnete Nutzerentscheidung vom 30.11.2026: keine Rückfragen, V1 vollständig und mit UX für Laien umsetzen. ADR-006/TRD-004 sowie ADR-008 Option (b)+(c) sind angenommen. Nachfolgende technische Planwerte werden in den jeweiligen ADR-Tasks begründet festgelegt, nicht erneut zur Nutzerentscheidung gestellt. Geplante ADRs und Akzeptanzprüfungen sind keine schon implementierten oder bestandenen Nachweise.

## Leitplanken

1. **Laien zuerst.** Jede Phase endet mit etwas, das ein Anlagenbesitzer ohne Technikwissen bedienen kann. Die Reihenfolge folgt dem Nutzerweg: Einstieg → Jetzt → Verlauf/Geld → Aufbewahren → Mehr.
2. **Belegter Vertrag statt Annahmen.** Der EKD-Adapter folgt `contracts/providers/ekd/` mit allen Abweichungen von der Spec. Der Simulator bleibt dauerhaft für Tests, E2E, Staging und die Beispiel-Anlage.
3. **Sicherheit vor Bequemlichkeit, aber nicht gegen sie.** Das Threat Model (ADR-007) kommt vor jeder Auth-Zeile. Passwort-Manager sind ausdrücklich erlaubt. Der Key bleibt im LIVE-Modus nur im Serverspeicher.
4. **Budget ist eine UX-Eigenschaft.** 60 Abfragen pro Stunde und Konto. Eigene Obergrenze 50/h, Live alle 2 min nur bei sichtbarem Tab, ein Upstream-Abruf für alle Tabs, Endpunktwahl nach Abrufanzahl (ADR-009).
5. **Kein Overengineering:** kein Web-Admin (CLI und geschützte Metriken reichen), kein öffentlicher KPI-Editor, KPI-Katalog nur so groß, wie die Oberfläche ihn braucht. Kein Redis, keine W/kW-Wahl, keine Prognosen. Die Pflichten aus AGENTS.md (DSL mit Prüfungen, Fencing, Verschlüsselung, Cross-Tenant-Tests) bleiben vollständig.
6. **Ehrliche Zahlen:** null ist nie 0, „mindestens“ und „etwa“ sind Pflicht, Ersparnis und „selbst genutzt“ bleiben gesperrt, bis die Bilanz bestätigt ist.
7. **DE/EN und Barrierefreiheit in jeder Phase.** Verbotswort-Prüfung (`npm run lint:i18n`) ab P3, axe, 320 px und 200 % ab P3 in jeder UI-Task.

## Neue Entscheidungen (ADR-Plan)

| ADR | Thema | Phase | Status beim Anlegen |
|---|---|---|---|
| 006 | UX-Leitlinien „Laien zuerst“ | P2-T1 | angenommen, übernommen in P2-T1 |
| 007 | Threat Model und Auth/Sitzungen | P2-T2 | angenommen nach Orchestrator-Review |
| 008 | Kontoanker über Anlagen-UUIDs (Ersatz für fehlende Kunden-ID) | P2-T3 | **angenommen, Option (b)+(c); EKD-Rückfrage offen** |
| 009 | [EKD-Abrufbudget](../adr/009-ekd-abrufbudget.md) | P2-T3 | angenommen, [Doku-/Gate-Nachweis](005-kontoanker-abrufbudget.md); Implementierung P3 |
| 010 | TS-Codegen und OpenAPI-Lint-Werkzeuge | P2-T4 | angenommen |
| 011 | QR-Code (bevorzugt serverseitiges SVG ohne neue Frontend-Abhängigkeit) | P3-T4 | angenommen |
| 012 | KPI-DSL (Vergleich CEL / expr / eigener Parser, mit Spike) | P5-T1 | angenommen |
| 013 | Einwilligung „Daten aufbewahren“ (Werte) | P7-T1 | Werte in P7-T1 begründet festlegen |
| 014 | Einmalige Validierung der unveränderten Provider-Spec | P2-T1 | angenommen; CLI 1.34.5, Fremdspec-Befunde dokumentiert |
| weitere | PWA-Service-Worker, Metrik-Exposition, Secret-Scanner | P4-T4, P8-T2, P9-T1 | je kurz |

## Kontoanker ohne Kunden-ID (Kurzfassung ADR-008)

Die EKD-API liefert keine Kunden-ID. Authentifiziert belegt sind nur die Anlagen-UUIDs (`GET /customer/installation`; eine unbekannte UUID ergab im Einzeltest 404; bekannter Fremd-Scope bleibt separat zu testen). Angenommen: Jede Anlagen-UUID gehört eindeutig zu einem Konto (UNIQUE provider+uuid). Ein Login mit der UUID-Menge S ergibt ein neues Konto, das bestehende Konto oder bei mehreren Konten einen Konflikt ohne Merge. Der Zugriff ist immer auf S ∩ Konto beschränkt. Ein Keywechsel mit gleicher Menge erhält die Konto-UUID; Zugriff auf gespeicherte Daten folgt zusätzlich dem Kontinuitätsschutz. Restrisiko Eigentümerwechsel: Gespeicherte Daten einschließlich Einstellungen/Tarifen sind mit einem unbekannten Key nur nach bestätigtem Keywechsel aus einer bereits autorisierten laufenden Sitzung zugänglich; sonst isoliertes LIVE. EKD-Rückfrage, ob die UUID neu vergeben wird, bleibt vor öffentlichem 1.0.0 blockierend. Keyhash, Präfixzahl und E-Mail sind als Anker ausgeschlossen.

## Phasenübersicht

| Phase | Ergebnis für Anwender | Tasks |
|---|---|---|
| P2 | Grundlagen festschreiben: EKD-Vertrag, UX-Regeln, Threat Model, Identität, Abrufbudget, API-Contract | P2-T1, P2-T2, P2-T3, P2-T4 |
| P3 | Anbindung und Anmeldung: EKD-Adapter, Budget, Sitzungen, geführter Einstieg | P3-T1, P3-T2, P3-T3, P3-T4 |
| P4 | „Jetzt“: Live-Energiefluss, App-Gerüst, Beispiel-Anlage | P4-T1, P4-T2, P4-T3, P4-T4 |
| P5 | Kennzahlen-Engine: DSL-ADR, Engine, UX-getriebener Katalog | P5-T1, P5-T2, P5-T3 |
| P6 | Verlauf, Geld und persönliche Einstellungen | P6-T1, P6-T2, P6-T3 |
| P7 | „Daten für mich aufbewahren“ (Sync mit Einwilligung) | P7-T1, P7-T2, P7-T3 |
| P8 | Mehr, Export, Löschen, Betrieb und Härtung | P8-T1, P8-T2 |
| P9 | V1-Abnahme und Release-Vorbereitung (G07) | P9-T1, P9-T2 |

Ablauf je Task (ADR-002): Claude legt `docs/tasks/NNN-…md` an, startet `codex exec` mit dem Brief unten, prüft Diff, Gates und Secrets, committet als `Leon Nonnast <leonnonnast@outlook.de>` (Conventional Commits, CHANGELOG) und gibt die nächste Task frei. Tasks einer Phase laufen nacheinander. Parallel laufen dürfen nur reine Doku-Tasks (P2-T2/P2-T3).

Gemeinsame Regeln für alle Briefs: kein echter EKD-Schlüssel und keine echte Anlagen-UUID in Code, Tests, Fixtures, Logs, Prompts oder Screenshots. Neue Abhängigkeiten nur per ADR mit exakter Version und Lizenzprüfung (`python3 scripts/licenses.py`). Keine deaktivierten Gates. Nachweise nur mit tatsächlich ausgeführten Befehlen.

## P2: Grundlagen festschreiben: EKD-Vertrag, UX-Regeln, Threat Model, Identität, Abrufbudget, API-Contract

### P2-T1: EKD-Vertrag und UX-Dokumente ins Repo übernehmen (TASK-001 abschließen)

Status: umgesetzt in dieser Änderung; Review durch den Orchestrator offen. Ergebnis: [Provider-Spec/Vertrag](../../contracts/providers/ekd/README.md), [synthetische Fixtures](../../tests/fixtures/ekd/README.md), [TRD-004](../trd/004-ux.md), [ADR-006](../adr/006-ux-laien-zuerst.md), angenommener [ADR-008](../adr/008-kontoanker-anlagen-uuid.md), aktualisierte R01/R04/L02 und Agentenregeln. Kein Code, Adapter, Secret oder neuer Live-Aufruf. Vollständige lokale Gate-Nachweise: [TASK-001](001-provider-discovery.md).

Verifikation: `sha256sum contracts/providers/ekd/customer-api.spec.yaml`, Quellenvergleich per `cmp`, Secret-/UUID-Prüfungen, `npx --yes @redocly/cli@1.34.5 lint contracts/providers/ekd/customer-api.spec.yaml`, `make format-check lint vet test web-check`, `make build`, `git diff --check`. Fremdspec-Befunde dokumentieren, Spec unverändert lassen.

### P2-T2: Threat Model und Auth-/Sitzungs-ADR (vor jeder Auth-Implementierung)

Repo: /home/leonnonnast/workspaces/private.nonnast.dev.ekd_board. AGENTS.md, ADR-001, ADR-005, ADR-006, TRD-001 R04/R06, TRD-004 (U06, U08, U09, U13, U14, U41, U59, U60) und contracts/providers/ekd/contract.md lesen. Reine Dokumentationsaufgabe.

ZIEL: docs/adr/007-threat-model-auth.md mit Threat Model (STRIDE-artig, knapp, tabellarisch) und verbindlichen Auth-/Sitzungsentscheidungen. Das ist die Voraussetzung für P3-T3.

INHALT (jeweils Bedrohung → Maßnahme → Test):
- Keydiebstahl: Transport nur per HTTPS POST; nie in URL, Log, Telemetrie, Browser-Storage, Bundle oder SSE-Payload. Im LIVE-Modus liegt der Key nur im Serverspeicher, verschlüsselt mit einem Prozessschlüssel, mit TTL gleich der Sitzungsdauer. Neustart bedeutet erneute Anmeldung (bewusst akzeptiert, U14).
- IDOR / Cross-Tenant: jede Route prüft die Anlage gegen den Sitzungs-Scope (= Anlagen-UUIDs, die der aktuelle Key liefert). Pflicht sind negative Tests.
- Session-Fixation: neue opaque ID bei jedem Login; in der DB nur SHA-256 der ID; Cookie __Host-, Secure, HttpOnly, SameSite=Lax; Leerlauf- und Absolut-Ablauf; Rotation. Konkrete Dauer festlegen und mit U14 abwägen. Vorschlag: 12 h Leerlauf, 7 Tage absolut; Key-TTL im Speicher gleich der Sitzung, maximal bis Neustart.
- CSRF: Double-Submit-Token oder Origin-/Sec-Fetch-Site-Prüfung für alle schreibenden Routen; begründet wählen.
- XSS: CSP aus P1 beibehalten, kein v-html, i18n-Texte ohne HTML.
- Leaks: no-store für private Antworten, Logs ohne Body/Query/Cookies, Fehler-Request-ID statt Details.
- Login-Missbrauch: Limits pro IP-Bucket (gehasht, kurzlebig) und global; Text aus TRD-004 §8; Key-Validierung erst nach Format-Vorprüfung (v1_<n>_<secret>), damit Müll keine EKD-Abfragen kostet.
- Widerrufsraces: Logout invalidiert Sitzung und Speicher-Key sofort; laufende SSE-Streams enden.
- Phishing (U59): eine Domain, Hinweistexte; keine Key-Übertragung per QR (U13, der QR enthält nur die öffentliche URL).
- Passwort-Manager erlaubt: autocomplete="current-password", verstecktes username-Feld mit festem Wert. Begründung für Laien-UX.
- Admin: kein Web-Admin in V1, nur CLI-Subcommands mit Server-Zugang (Railway-Shell) und geschützte /metrics per Bearer-Token aus der Env.
- Restrisiken und Annahmen, offene Punkte.

AKZEPTANZ: Jede Bedrohung aus AGENTS.md ist mit Maßnahme und konkretem Testnamen erfasst. Entscheidungen haben Alternativen und Konsequenzen. Kein Widerspruch zu AGENTS.md. Status: angenommen vorbehaltlich Review durch den Orchestrator. TRD-001 R04 verlinkt.

PFLICHT-VERIFIKATION: git diff --check; Review-Checkliste in docs/tasks/004-threat-model.md abhaken (jede AGENTS-Bedrohung zugeordnet).

TRD: TRD-001 R04, R06, R07; TRD-004 U08, U09, U13, U14, U59, U60.

### P2-T3: ADR Kontoanker ohne Kunden-ID und ADR Abrufbudget

Repo: /home/leonnonnast/workspaces/private.nonnast.dev.ekd_board. AGENTS.md (Identität, Rate-Limit), TRD-001 R04/R05, TRD-004 U62/U63/§10, contracts/providers/ekd/contract.md und ADR-007 lesen. Reine Doku.

BEFUND: EKD liefert KEINE stabile Kunden-ID. Belegt und authentifiziert sind nur die Anlagen-UUIDs aus GET /customer/installation. Eine unbekannte UUID ergab 404; bekannter Fremd-Scope ist damit nicht nachgewiesen. ADR-008 ist mit Option (b)+(c) angenommen; fehlende Kunden-ID blockiert die Implementierung nicht. Ein Merge über Keyhash, E-Mail oder Namen ist verboten.

A) docs/adr/008-kontoanker-anlagen-uuid.md, Status angenommen (bereits in P2-T1 übernommen); folgende Regeln in P2-T3 konkretisieren:
- Entscheidung: externalCustomerId wird ersetzt durch Anlagen-Anker. Tabelle provider_installation(provider, external_uuid) UNIQUE → account_id. Login mit der Menge S: keine beanspruchte UUID → neues Konto beansprucht alle (Transaktion mit Advisory-Locks auf sortierte UUIDs, damit parallele Erstlogins dasselbe Konto ergeben). Alle beanspruchten gehören zu genau einem Konto A → Login in A, neue UUIDs werden A zugeordnet. Mehrere Konten betroffen → kein Auto-Merge. Die Live-Sicht auf S bleibt möglich, Kontodaten (Einstellungen, aufbewahrte Daten) werden nicht geladen, dazu ein Audit-Event und der Text aus TRD-004 §8.
- Zugriff immer auf S ∩ Konto-Anlagen. Verschwindet eine UUID aus S, verschwindet sofort der Zugriff darauf.
- Keywechsel gilt für gespeicherte Daten nur bei bestätigter Fortsetzung aus einer bereits autorisierten laufenden Sitzung und geprüftem Scope; UUID-Übereinstimmung allein genügt nicht. Sechs Monate Gültigkeit sind eine Einzelbeobachtung, keine zugesicherte Laufzeit.
- Restrisiko Eigentümerwechsel: Ein neuer Besitzer derselben Anlage könnte Einstellungen und aufbewahrte Daten des Vorbesitzers sehen. Optionen bewerten: (a) akzeptieren und offenlegen, (b) aufbewahrte Daten nur zeigen, wenn der Keywechsel aus einer laufenden Sitzung bestätigt wurde, (c) EKD-Rückfrage, ob die UUID bei Eigentümerwechsel neu vergeben wird. Angenommen: (b) + (c). Gespeicherte Daten umfassen auch Einstellungen und Tarife; eine neue Sitzung mit unbekanntem Key ist kein Kontinuitätsnachweis. Extern blockierend bleibt die EKD-Antwort zum Eigentümerwechsel.
- Alternativen: Key-Präfixzahl (undokumentiert, wechselt vermutlich), Keyhash (verboten), E-Mail (nicht vorhanden).
- AGENTS.md und TRD-001 R04 sind in P2-T1 auf die angenommene Entscheidung angepasst; Widersprüche vermeiden.

B) docs/adr/009-ekd-abrufbudget.md, Status angenommen:
- Grundlage: 60/h pro Konto in vier 15-Minuten-Fenstern; 429 liefert errorCode rate_limit_exceeded; Retry-After bei 429 unbekannt; ETag/304 beobachtet.
- Eigene Obergrenze 50/h je Kontoanker, 10 als Reserve für Login und Nutzeraktionen. Zähler in PostgreSQL (account_id, bucket_start_15m, count), atomar per UPDATE … RETURNING, damit er Neustart und späteren separaten Worker übersteht. Vor dem Login bis zur Kontoauflösung ein In-Memory-Zähler pro Key-Fingerprint, der nicht persistiert wird.
- Prioritäten: Login > sichtbares Live > angeforderter Verlauf > Aufbewahren-Backfill.
- Live: nur bei mindestens einem sichtbaren Abonnenten; Intervall 2 min (30/h); ein Upstream-Abruf pro (Konto, Anlage), egal wie viele Tabs. Bei Budgetknappheit dehnt sich das Intervall, keine Fehlermeldung.
- Verlauf im LIVE-Modus: tenantgebundener In-Memory-Cache, abgeschlossene Zeiträume bis Sitzungsende, laufender Tag 5 min. If-None-Match nutzen; 304 konservativ als verbraucht zählen, bis das Gegenteil belegt ist.
- Endpunktwahl je Ansicht nach Abrufanzahl, z. B. Jahr = 1 Abruf common/work year. Tag = common/work 60m + consumption/work (nur wenn ein Gerät existiert) + stateOfCharge (nur bei Batterie).
- 429 → Pause bis zur nächsten 15-Minuten-Grenze plus Jitter. 5xx → begrenzter Backoff. 401/403 → Sitzung oder Sync pausieren.
- Backfill-Rechnung: Dauer für 1 Jahr Historie in Stunden, als Eingabe für den Einwilligungstext U38.

AKZEPTANZ: Beide ADRs mit Kontext, Entscheidung, Alternativen, Konsequenzen und Status. ADR-008 nennt die angenommene Option (b)+(c) und den offenen EKD-Klärungsbedarf ausdrücklich. ADR-009 enthält eine Budgettabelle je Szenario: 1 Anlage live + Tagesverlauf, 3 Anlagen, Backfill parallel zu Live.

PFLICHT-VERIFIKATION: git diff --check; die Budgettabelle summiert pro Szenario höchstens 50/h (im Task-Dokument nachgerechnet).

TRD: TRD-001 R04, R05; TRD-004 U20, U38, U62, U63.

### P2-T4: OpenAPI-Contract v1 und Codegen-Pipeline (Go + TypeScript)

Status: lokal implementiert und geprüft; [Nachweis TASK-006](006-api-contract.md), [ADR-010](../adr/010-api-contract-codegen.md). Orchestrator-Review/Commit und GitHub-CI-Nachweis offen.

Repo: /home/leonnonnast/workspaces/private.nonnast.dev.ekd_board. AGENTS.md, ADR-005 (oapi-codegen 2.9.0 gepinnt), ADR-007/008/009, TRD-001 R05/R06 und TRD-004 (§3, §8) lesen.

ZIEL: Contract First. api/openapi.yaml (OpenAPI 3.1 oder 3.0.3, begründet) beschreibt die gesamte V1-Produkt-API, die Codegenerierung läuft reproduzierbar und CI prüft Diff-Freiheit.

UMFANG:
- Routen (Präfix /v1, Cookie-Auth, CSRF-Header für schreibende Routen): POST /auth/login {apiKey}; POST /auth/logout; GET /me (Konto, Sitzungsablauf, Key-Ablauf validUntil, Sprache und Darstellung); GET /installations (Anlagen im Scope: id = interne UUID, Name, vorhandene Kanäle: pv, house, total_load, grid_import, grid_export, battery_charge, battery_discharge, battery_soc, wallbox, heat_pump, heating_rod); GET /installations/{id}/live/events (SSE: snapshot, update, status, heartbeat als typisierte Schemas); GET /installations/{id}/series?period=day|week|month|year&date=&channels=; GET /installations/{id}/kpis?period=&date=&ids=; GET /kpis/definitions (lokalisierte Erklärtexte); GET und PUT /installations/{id}/settings (Name, Schwellen); GET und PUT /installations/{id}/tariffs; GET und PUT /preferences (Sprache, Theme, Startseiten-Layout); GET und PUT /sync-consent; GET /sync-status; POST /export, GET /export/{id}; DELETE /account.
- Einheitliches Fehlerschema {code, requestId, retryAfterSeconds?}. Die codes entsprechen 1:1 der Zustandstabelle TRD-004 §8 (z. B. key_invalid, key_expired, no_installation, scope_revoked, provider_rate_limited, provider_unavailable, login_rate_limited, session_expired, account_conflict). Texte erzeugt nur das Frontend über i18n.
- Werte: number|null plus quality complete|partial|unavailable|invalid und coverage; Einheiten explizit (W, Wh, %, ct/kWh als skalierte Integer oder Dezimalstring). Zeitstempel UTC, timezone Europe/Berlin als Feld.
- Codegen: Go-Server-Interfaces und -Typen mit oapi-codegen 2.9.0 (strict server, chi) nach internal/api/gen. TS-Typen für web/src/api/gen über ein Werkzeug, das per ADR-010 (neu, kurz) mit Version und Lizenz gewählt wird, z. B. openapi-typescript plus openapi-fetch (MIT). Ein Lint-Werkzeug für die Spec per ADR pinnen.
- Makefile: generate, openapi-lint, generate-check (generieren, dann git diff --exit-code). CI um openapi-lint und generate-check erweitern.
- Nur Contract, Typen und Stub-Handler, die 501 liefern. Fachlogik folgt ab P3.

AKZEPTANZ: Spec lintet fehlerfrei; generierter Code kompiliert; make generate-check ist sauber; jede Route hat Fehlerantworten, Security und Cache-Control no-store für private Antworten dokumentiert; SSE-Eventschemas sind vorhanden; keine Route nimmt einen Key per Query oder Path an (Test oder Lint-Regel).

PFLICHT-VERIFIKATION: make openapi-lint && make generate-check && make format-check && make vet && make lint && make test && make vuln && make web-check

TRD: TRD-001 R05, R06; TRD-004 U05, U44, §8.

## P3: Anbindung und Anmeldung: EKD-Adapter, Budget, Sitzungen, geführter Einstieg

### P3-T1: Provider-Domäne, EKD-Adapter nach belegtem Vertrag, Simulator

Status: lokal implementiert; Pflicht-Go-/Web-/Build-Gates und Fuzzläufe bestanden. Live-Vertrag mit fünf Requests bestanden, Batterievorzeichen mangels Bewegung nicht bestätigt. Zusätzliche bestehende Lizenzgate-Lücke zu atob dokumentiert; Orchestrator-Review offen. [TASK-007](007-provider-adapter-simulator.md), [ADR-016](../adr/016-provider-adapter-simulator.md). Kein Server-/Budget-/Auth-Anschluss.

Repo: /home/leonnonnast/workspaces/private.nonnast.dev.ekd_board. AGENTS.md, contracts/providers/ekd/ (Spec, contract.md, README mit Abweichungen), tests/fixtures/ekd/, ADR-009 und TRD-001 R01/R02 lesen.

ZIEL: Fachunabhängige Provider-Schnittstelle (internal/provider) mit zwei Implementierungen: dem echten EKD-Adapter (internal/provider/ekd) und einem deterministischen Simulator (internal/provider/sim) für Tests, E2E und Demo.

UMFANG:
- Interface (klein, per context): ListInstallations, KeyInfo (validUntil), Now, History(kind work|power, scope common|consumption|soc, period, localDate, resolution), Totals. Ergebnis sind interne Kanäle (Liste aus TRD-001 R02) mit Einheit, Intervall [from,to) in UTC und Qualität. Fehlende Werte bleiben nil, nie 0.
- EKD-Adapter: Basis-URL fest https://product.ekd-iot.de/api/v1 (nicht nutzerbestimmbar). Header x-client-api-key und x-client-type: de.ekd.customer.apiclient. Timeouts, keine Redirects auf fremde Hosts. Der Key erscheint nie in Fehlern oder Logs (eigene redigierende Fehlertypen).
- Vorzeichen-Mapping laut contract.md: gridPower > 0 = grid_import, < 0 = grid_export; housePower, wallboxPower usw. negativ = Verbrauch, auf positive Last normalisieren; batteryPower > 0 = Entladung ist nur [Abgeleitet]. Bis zum bestätigenden Live-Contract-Test keine unbelegte Richtungsanzeige freigeben; die fehlende Bestätigung als Status erhalten.
- Abweichungen von der Spec: Fehlen heatPumpPower oder heatingRodPower, bedeutet das Kanal nicht vorhanden. stateOfCharge liefert eine Timeline. gridDraw-week gibt 501 → nicht nutzen. Standardauflösungen nicht verwenden, Auflösung immer explizit, wo erlaubt. Datum als YYYY-MM-DD in Europe/Berlin. Bei consumption/* wird resolution ignoriert.
- Gerätesichtbarkeit: Objekt oder null in consumption/* ergibt die Kanalliste der Anlage (für U16).
- Fehlerklassen: KeyInvalid (401 invalid_api_key), Unauthorized, Forbidden, NotFound (Scope), RateLimited, Unavailable (5xx/Timeout), NotImplemented, BadRequest. ETag/If-None-Match unterstützen.
- Simulator: Profile nur_pv, pv_batterie, pv_batterie_wallbox_waermepumpe, mehrere_anlagen, luecke_am_tag, nacht. Konfigurierbare Fehler (401, 403, 404, 429, 5xx, langsam > 3 s und > 15 s). Deterministisch per Seed, synthetische Daten, DST-Tage 23/25 h.
- Live-Contract-Test hinter Build-Tag ekdlive. Er liest den Key NUR aus /home/leonnonnast/.config/ekd_board/test.env (EKD_TEST_API_KEY), läuft nur mit EKD_LIVE_TESTS=1, nie in CI, verbraucht höchstens 10 Requests und schreibt keine Antworten auf die Platte.

AKZEPTANZ: Parser-Tests gegen alle Fixtures; Fuzztests für Parser und Intervalle (go test -fuzz, je 30 s lokal); Tests für fehlende Felder, null, Vorzeichenwechsel, Lücken, DST 23/25 h, Energiebilanz generation+gridDraw+batteryDraw ≈ consumption+gridFeed+batteryFeed als Plausibilitätsprüfung (Abweichung ergibt quality invalid, nie Korrektur); Zusammenhang 1000 W über 30 min = 0,5 kWh; der Adapter loggt nie Header. Kein echter Key im Repo.

PFLICHT-VERIFIKATION: make format-check && make vet && make lint && make test && make vuln; go test -run XXX -fuzz FuzzParseHistory -fuzztime 30s ./internal/provider/ekd; grep -rn 'x-client-api-key' internal | grep -v _test (nur der Header-Setter).

TRD: TRD-001 R01, R02, R05; TRD-004 U16, U44, U48.

### P3-T2: Kontoweites Abrufbudget, Coalescing und tenantgebundener Kurzzeit-Cache

Status: lokal umgesetzt und mit Race-/PostgreSQL-Tests geprüft; SQL-/Sicherheitsreview offen. [TASK-008](008-budget-cache.md), [ADR-017](../adr/017-budget-und-ram-cache.md). Kein Auth-/SSE-/Worker-Anschluss.

Repo: /home/leonnonnast/workspaces/private.nonnast.dev.ekd_board. AGENTS.md, ADR-008, ADR-009, internal/provider lesen.

ZIEL: ADR-009 umsetzen, damit kein Nutzer jemals ein 429 durch eigene Tabs oder Ansichten auslöst.

UMFANG:
- Migration: provider_budget(account_id, bucket_start, used), sqlc-Queries (sqlc 1.31.1 laut ADR-005, ab hier erstmals aktiv: sqlc.yaml, make generate erweitern).
- internal/budget: Reserve(ctx, account, priority) → ok | waitUntil. Gleitendes Fenster über vier 15-Minuten-Buckets, Obergrenze 50, Prioritäten laut ADR. Vor dem Login ein In-Memory-Zähler pro Key-Fingerprint (HMAC mit Prozessgeheimnis, nur im Speicher, nie persistiert, nie zur Identität genutzt).
- Ein 429 von EKD setzt das Konto bis zur nächsten 15-Minuten-Grenze plus Jitter in den Zustand ‚gebremst‘. Der Status ist für die UI lesbar (retryAfterSeconds).
- internal/provider/cached: Decorator mit singleflight pro (account, installation, request-key) und In-Memory-TTL-Cache, Schlüssel immer inklusive Konto und Scope-Generation. TTL laut ADR. Kein Persistieren von Energiedaten. Begrenzte Größe (LRU) und Löschung bei Logout oder Scope-Entzug.
- ETag: gespeichertes ETag nur im Speicher; ein 304 liefert den Cache-Eintrag.

AKZEPTANZ: Nebenläufigkeitstest mit 20 gleichzeitigen identischen Anfragen ergibt 1 Upstream-Call. Budgettest zeigt, dass der 51. Call in der Stunde blockiert oder verschiebt. Login-Priorität überholt Backfill. Cross-Tenant-Test: Konto B bekommt nie einen Cache-Eintrag von A, auch nicht bei gleicher Anlagen-UUID nach Scope-Entzug. PostgreSQL-Integrationstest für atomare Zähler mit parallelen Goroutinen. go test -race grün.

PFLICHT-VERIFIKATION: make generate-check && make format-check && make vet && make lint && make test && make postgres-test && make vuln

TRD: TRD-001 R04, R05; TRD-004 U62, U63.

### P3-T3: Anmeldung per Schlüssel, opaque Sitzungen, CSRF, Login-Limits, Kontoanker

Repo: /home/leonnonnast/workspaces/private.nonnast.dev.ekd_board. AGENTS.md, ADR-007 (Threat Model), ADR-008 (Kontoanker, angenommen mit Option b+c einschließlich Kontinuitätsschutz für alle gespeicherten Kontodaten), ADR-009, api/openapi.yaml lesen.

ZIEL: Sichere Anmeldung ohne Registrierung. Der Schlüssel ist das Einzige, was der Nutzer braucht.

UMFANG:
- Migrationen und sqlc: account, provider_installation (UNIQUE provider+external_uuid → account), installation (interne UUID, timezone Europe/Berlin, display_name null), session (id_hash, account_id, scope_installations, created, last_seen, expires_abs, expires_idle), preferences und installation_settings (für U41, leer anlegen), audit_event (ohne personenbezogene Payload).
- POST /v1/auth/login: Größenlimit, Leerzeichen und Zeilenumbrüche entfernen, Format v1_<n>_<secret> vorprüfen. Dann Budget (Login-Priorität), EKD ListInstallations und KeyInfo. Kontoauflösung laut ADR-008 atomar mit Advisory-Locks auf den sortierten UUIDs. Neue Session-ID (32 Byte zufällig), in der DB nur der Hash. Cookie __Host-session; CSRF-Mechanismus laut ADR-007. Der Key wird im LIVE-Modus AES-GCM-verschlüsselt mit einem prozesslokalen Zufallsschlüssel im Speicher gehalten (internal/credentials/memory), TTL = Sitzung, nie in der DB.
- Fehlercodes laut Contract: key_invalid, no_installation, login_rate_limited, provider_unavailable, provider_rate_limited, account_conflict (mehrere Konten: Live-Sicht ja, Kontodaten nein).
- Middleware: Sitzung laden, Leerlauf verlängern, Scope prüfen. Jede /installations/{id}-Route prüft id ∈ Scope ∩ Konto, sonst 404 (kein Existenz-Leak). Private Antworten mit Cache-Control: no-store.
- POST /v1/auth/logout: Sitzung und Speicher-Key löschen, SSE beenden (Hook für P4). GET /v1/me.
- Login-Limits pro IP-Hash-Bucket und global, ohne Klartext-IP in DB oder Log.

AKZEPTANZ (Tests verpflichtend): zwei Keys mit derselben UUID-Menge ergeben dasselbe Konto; 2 parallele Erstlogins ergeben 1 Konto; Konflikt bei zwei Konten ergibt keinen Merge; fremde Anlagen-ID ergibt 404; abgelaufene Sitzung ergibt 401 session_expired; Session-Fixation-Test (ein vorher gesetztes Cookie wird ersetzt); CSRF-Ablehnung; Key taucht in keinem Log auf (Test fängt den Logger ab); Logout macht den Key im Speicher unbrauchbar; Neustart ergibt erneute Anmeldung. Alles gegen den Simulator, PostgreSQL-Integration echt.

PFLICHT-VERIFIKATION: make generate-check && make format-check && make vet && make lint && make test && make postgres-test && make vuln; go test -race -run 'CrossTenant|Fixation|CSRF|Login' ./...

TRD: TRD-001 R04, R06, R07; TRD-004 U06, U08, U14, U41.

### P3-T4: Geführter Einstieg S01–S04: Landing-CTA, Schlüssel-Assistent, QR, Einfügen, Anlagenwahl

Implementierung/Nachweise: [TASK-010](010-auth-oberflaeche.md), [ADR-011](../adr/011-qr-und-auth-browserpruefung.md). Verbindliche Nutzerkorrektur: Standardformular mit Hilfesheet, CTA „Anlage verbinden“; Beispiel-Link erst bei nutzbarer Beispielansicht (ADR-015).

Repo: /home/leonnonnast/workspaces/private.nonnast.dev.ekd_board. AGENTS.md, docs/trd/004-ux.md (vollständig, vor allem §3.1, 3.2, 3.13, §4 S01–S04, §5 F1/F1b/F2/F3, §6–8), ADR-006, ADR-007 und web/src lesen.

ZIEL: Ein Laie kommt in unter 2 Minuten von der Startseite zu seiner Anlage, ohne Einwilligung, ohne Tutorial und ohne Pflichtangaben.

UMFANG:
- Landing (S01): Hauptknopf „Meine Anlage ansehen“, Zweitlink „Erst mal ein Beispiel ansehen“ (Ziel /beispiel, folgt in P4-T4), drei Vertrauenspunkte, Kurz-FAQ, Footer-Hinweis „Unabhängiges Angebot, nicht von EKD.“. GSAP-Verhalten aus P1 und L07 ≥ 90 beibehalten.
- S02 Schlüssel holen (1 von 2): Frage, ob die App auf diesem Gerät ist; nummerierte Schritte zum belegten Pfad „Mehr → Konfiguration API-Zugang“ (ab App 1.21.1); Aufklapper; Abkürzung „Ich habe meinen Schlüssel schon“. Bilder als Platzhalter mit Alt-Text plus Textliste, denn echte Screenshots sind ein offener Release-Punkt.
- Desktop-Brücke U13: QR-Code nur mit der öffentlichen URL /app/anmelden. Bibliothek per kurzem ADR-011 wählen (Version, Lizenz, Größe; Alternative: SVG serverseitig in Go erzeugen, ohne neue Frontend-Abhängigkeit, bevorzugt prüfen).
- S03 Einfügen: großes verdecktes Feld mit Augen-Symbol, Knopf „Einfügen“ (Clipboard-API, Fallback-Hinweis), autocomplete=current-password plus verstecktes username-Feld, drei Vertrauenszeilen, Phishing-Satz, Fortschritt in drei Schritten (U10) mit 3-s- und 15-s-Stufen, Fehlerkarte über dem Knopf mit Fokus und assertive-Ansage.
- S04 Anlagenwahl nur bei mehr als 1 Anlage; bei genau einer direkt weiter zu /app/jetzt (Platzhalterseite bis P4).
- Wiederkehr U14: Bei abgelaufener Sitzung kommt der Willkommenstext mit Passwort-Manager-Tipp.
- Zentrales Modul web/src/ux/states.ts: API-Fehlercode → i18n-Key und Aktion (TRD-004 §8), sonst nirgends.
- i18n DE (Sie) und EN vollständig. Verbotswort-Prüfung als Skript web/scripts/check-forbidden-words.ts plus npm run lint:i18n mit der Liste aus TRD-004 §7.2, in CI und make web-check.
- Generierter TS-Client aus P2-T4. Server-State per TanStack Query, nicht in Pinia. Kein Key in localStorage, sessionStorage, URL oder Query-Cache: das Feld wird nach dem Absenden geleert und nicht in einen reaktiven globalen Store übernommen.

AKZEPTANZ: Playwright-E2E gegen den Simulator: F1 Handy-Pfad, F1b Autofill, F2 Desktop mit sichtbarem QR, F3 alle Fehler (401, keine Anlage, 429, 5xx, Login-Limit, langsam > 15 s mit Abbrechen); 1 und mehrere Anlagen. Ein E2E-Test prüft, dass der Key nach dem Login in keinem Storage, keinem Cookie-Wert, keiner URL und keinem Request außer POST /v1/auth/login vorkommt. axe ohne kritische Befunde hell und dunkel; 320 px ohne horizontales Scrollen; Touch-Ziele ≥ 48 px. Lighthouse mobil ≥ 90 auf /.

PFLICHT-VERIFIKATION: make web-check; cd web && npm run lint:i18n && npm run test:e2e; make build && bash scripts/container-smoke.sh

TRD: TRD-002 L01–L07; TRD-004 U01, U03, U06–U14, U45, U46, U54, U57, U59, U60.

## P4: „Jetzt“: Live-Energiefluss, App-Gerüst, Beispiel-Anlage

### P4-T1: Live-Dienst und SSE mit budgetgesteuertem Polling

Repo: /home/leonnonnast/workspaces/private.nonnast.dev.ekd_board. AGENTS.md (SSE-Regeln), TRD-001 R05, ADR-009, internal/provider, internal/budget, Auth-Middleware lesen.

ZIEL: GET /v1/installations/{id}/live/events liefert ehrliche Live-Werte und hält das Budget ein.

UMFANG:
- internal/live: ein Poller pro (Konto, Anlage), der nur läuft, solange mindestens 1 Abonnent verbunden ist (Referenzzählung). Intervall 2 min laut ADR-009, dehnt sich bei Budgetknappheit. Erster Abruf sofort, gecoalesct mit dem Cache aus P3-T2.
- Events: snapshot (beim Verbinden und Reconnect), update, status (fresh, stale > 15 min, throttled mit retryAt, provider_unavailable, scope_revoked, session_ended), heartbeat alle 20 s. Monotone IDs pro Stream; kein persistentes Replay; ein Reconnect liefert einen neuen snapshot.
- Payload: Kanäle in W mit null statt 0 bei fehlenden Werten, fetchedAt (Abrufzeit; EKD liefert keinen Messzeitpunkt, deshalb Abrufzeit ehrlich als ‚Stand‘), Liste vorhandener Kanäle.
- Live-Satz-Bausteine NICHT im Frontend berechnen: Das Backend liefert eine Flusszusammenfassung (Quellen → Senken in W, z. B. Solar → Haus, Solar → Batterie, Solar → Netz, Netz → Haus, Batterie → Haus) aus einer getesteten, KPI-unabhängigen Zerlegungsfunktion. Kategorien als Enum für den Satztemplate-Key (z. B. covers_all_and_charges).
- Sicherheit: Scope bei Aufbau und bei jedem Tick prüfen, Ende bei Logout, Ablauf oder Entzug; begrenzter Sendepuffer; langsame Clients trennen; Shutdown-Hook (D06). Railway-Proxy-Timeout: Heartbeat < 30 s, im Task dokumentieren.
- POST /v1/installations/{id}/live/refresh für den Knopf „Aktualisieren“: unterliegt dem Budget und liefert sonst throttled.

AKZEPTANZ: 5 SSE-Clients (Tabs) derselben Anlage ergeben 1 Upstream-Abruf pro Intervall; der letzte Client trennt → Poller stoppt (Test mit Fake-Uhr); Logout beendet den Stream sofort; fremde Anlage ergibt 404 ohne Stream; 429 ergibt status throttled und Werte bleiben; Zerlegungstests für Nacht (pv 0 = echte 0), Einspeisung, Batterieladung, fehlende Batterie und fehlende Kanäle (null).

PFLICHT-VERIFIKATION: make generate-check && make format-check && make vet && make lint && make test && make postgres-test && make vuln; go test -race -run 'Live|SSE' ./internal/...

TRD: TRD-001 R04, R05; TRD-003 D06; TRD-004 U19, U20, U47, U62, U63.

### P4-T2: App-Gerüst und UX-Bausteine: Navigation, Statusband, Zahl, Erklärfenster, Fehlerkarte

Implementierungs-/Gate-Nachweis: [TASK-012](012-app-bausteine.md), [ADR-020](../adr/020-app-bausteine.md); lokal geprüft, Orchestrator-Review ausstehend.

Repo: /home/leonnonnast/workspaces/private.nonnast.dev.ekd_board. TRD-004 §3.1, 3.3, 3.10, 3.11 (U50/U51), 3.12, §6–8, ADR-006 und web/src lesen.

ZIEL: Wiederverwendbare, barrierefreie Bausteine, damit jede spätere Seite automatisch ehrlich, verständlich und zugänglich ist.

UMFANG (web/src/components/app/*, lokale shadcn-artige Komponenten ohne CLI laut ADR-005):
- AppShell: untere Leiste (Handy) bzw. linke Leiste (ab Tablet) mit Jetzt, Verlauf, Geld und Mehr (Icon und Text); Hilfe-„?“ immer an derselben Stelle oben rechts (U58); Anlagenumschalter nur bei mehr als 1 Anlage (U17).
- StatusBand: genau ein Band, nur bei Abweichung (offline, veraltet, gebremst mit Countdown, Störung beim Hersteller, Key läuft ab, Aufbewahren pausiert); Priorität dokumentiert; polite-Ansage nur bei Statuswechsel.
- Wert-Komponente (Zahl): genau drei Darstellungen nach U44 (normal, „mindestens …“, „–“ mit „kein Messwert“); lokalisierte Formatierung und Rundung nach U04 als reine Formatierfunktionen (keine KPI-Logik) mit Unit-Tests DE/EN.
- Explainer (Erklärfenster): Bottom-Sheet bzw. Popover mit drei Abschnitten aus Backend-Feldern (Definitionstext, Zeitraum, Zeitzone, Datenstand, Version, Vollständigkeit); fokusfangend, mit Escape schließbar.
- ErrorCard: drei Teile laut U45, Support-Details einklappbar und kopierbar.
- Skeletons in finaler Größe (U46), Offline-Erkennung (U47), Theme hell/dunkel/automatisch.
- Farbrollen und Muster als Tokens (U53) mit Kontrasttest (Skript, das die Tokens gegen 4,5:1 und 3:1 prüft).

AKZEPTANZ: Komponententests für alle Zustände; axe auf einer Storyboard-Route /app/_bausteine (nur in dev/test gebaut, nicht in Produktion); Tastaturtest des Erklärfensters; 200 % Schrift und 320 px ohne Abschneiden (Playwright-Screenshots und Overflow-Check); reduced motion. lint:i18n bleibt grün.

PFLICHT-VERIFIKATION: make web-check; cd web && npm run lint:i18n && npm run test:e2e

TRD: TRD-001 R06; TRD-004 U01, U04, U05, U15, U17, U18, U44–U47, U51, U53–U58.

### P4-T3: Seite „Jetzt“ (S05/S06): Live-Satz, Energiefluss, Heute bisher, Batterie, Geräte

Implementierungs-/Gate-Nachweis: [TASK-013](013-jetzt-dashboard.md), [ADR-021](../adr/021-jetzt-native-tageswerte.md); Orchestrator-Review ausstehend.

Repo: /home/leonnonnast/workspaces/private.nonnast.dev.ekd_board. TRD-004 §3.4, 3.6 (U30), S05/S06, F4, ADR-009, die Bausteine aus P4-T2 und die SSE-Schemas lesen.

ZIEL: Die Antwort auf „Was macht meine Anlage gerade, und war heute ein guter Tag?“ ist ohne Scrollen sichtbar.

UMFANG:
- SSE-Client (web/src/live): EventSource mit Same-Origin-Cookie; bei document.hidden schließen, bei Sichtbarkeit neu verbinden (neuer snapshot); Backoff-Reconnect; letzte Werte nur im Arbeitsspeicher.
- Live-Satz aus Backend-Kategorie plus i18n-Template (U19, U02).
- Energiefluss-SVG mit Knoten Solar, Haus, Batterie, Netz und Geräten als Unterknoten nur, wenn vorhanden; Pfeilrichtung und -stärke aus der Backend-Zerlegung; Animation nur ohne reduced motion (GSAP NICHT laden; CSS reicht, Begründung im Task); „Als Liste anzeigen“ (U55). S06 als Detailansicht.
- „Stand: vor X Min.“ mit absoluter Zeit für Screenreader, Knopf „Aktualisieren“ (U20).
- Karten nur bei Datengrundlage (U16, U23): Heute bisher (aus GET /series bzw. Provider-Tagessummen, im Backend gemappt, ohne Frontend-Formeln; „selbst genutzt“ fehlt bis zur bestätigten Bilanz), Batterie (Füllstand mit Symbol und Text), Geräte (U30). „Guter Moment“ und „Dieser Monat“ kommen in P6.
- Einmalige Sprechblase U12; die Merk-Flag wird über /preferences gespeichert, nicht im Browser-Storage.
- Backend: minimale GET /series-Implementierung für day/today mit Kanälen pv, total_load, grid_import, grid_export (provider-native Wh-Summen und Timeline, Coverage aus Intervallen). Die KPI-Engine ersetzt Summen in P5; hier nur Durchreichen mit Qualität.

AKZEPTANZ: E2E gegen den Simulator mit den Profilen nur_pv, pv_batterie und pv_batterie_wallbox_waermepumpe (U16: keine leere Batterie-/Gerätekarte); Nacht (Solar 0 als echte 0 mit Satz); fehlender Kanal ergibt „kein Messwert“; veraltet > 15 min; gebremst mit Countdown; offline; Tab verdeckt baut die Verbindung nachweislich ab (Request-Zählung im Simulator); zwei Tabs ergeben 1 Upstream-Abruf. axe hell/dunkel, 320 px, 200 %.

PFLICHT-VERIFIKATION: make generate-check && make test && make postgres-test && make web-check; cd web && npm run lint:i18n && npm run test:e2e

TRD: TRD-001 R05, R06; TRD-004 U02, U12, U16, U19–U21, U23 (Teil), U30, U44, U47, U55, U56, U62.

### P4-T4: Beispiel-Anlage (S13) und Hilfe (S14), öffentlich und offline-fähig

Implementierung und lokale Nachweise: [TASK-014](014-demo-hilfe-pwa.md), Entscheidung [ADR-022](../adr/022-oeffentliche-demo-offline.md); Orchestrator-Review ausstehend.

Repo: /home/leonnonnast/workspaces/private.nonnast.dev.ekd_board. TRD-004 U48, U59, S13, S14, F-Flows; TRD-001 R06 (PWA nur öffentliche statische Assets) lesen.

ZIEL: Unentschlossene probieren ohne Schlüssel aus, Ratlose finden Antworten ohne Login.

UMFANG:
- /beispiel: dieselben Seitenkomponenten wie Jetzt (später auch Verlauf und Geld) mit einem STATISCHEN synthetischen Datensatz als JSON-Asset, aus dem Simulator per Go-Generator erzeugt (make demo-data, reproduzierbar, in generate-check einbezogen). Er enthält einen Tag mit Lücke und einen Nachtzustand. Dauerhaftes Band „Beispiel – das ist nicht Ihre Anlage“ mit „Jetzt meine Anlage verbinden“. Keine API-Aufrufe, keine Cookies.
- /hilfe: „So finden Sie Ihren Schlüssel“ (verlinkbar, druckbar per Print-CSS), FAQ laut S14, „So erkennen Sie uns“, Glossar, Datenschutz in einfachen Worten (Entwurf, als Entwurf markiert).
- PWA: Manifest und Service Worker, der NUR öffentliche statische Assets, Landing, Hilfe und Demo cached; niemals /v1, SSE, Exporte oder Keys. Bibliothek oder eigener kleiner SW per ADR begründen; eigener SW ohne Abhängigkeit wird bevorzugt.

AKZEPTANZ: E2E: Demo offline (Playwright offline-Kontext) zeigt Jetzt; ein Test belegt, dass der Service Worker /v1/* nie cached (Request-Interception und Cache-Storage-Inspektion); Hilfe ohne Cookies; axe; lint:i18n grün; Lighthouse mobil ≥ 90 für /beispiel und /hilfe.

PFLICHT-VERIFIKATION: make generate-check && make web-check; cd web && npm run lint:i18n && npm run test:e2e; make build && bash scripts/container-smoke.sh

TRD: TRD-001 R06; TRD-004 U48, U58, U59, S13, S14.

## P5: Kennzahlen-Engine: DSL-ADR, Engine, UX-getriebener Katalog

### P5-T1: ADR KPI-DSL und Zeitreihenmodell (mit Spike)

Status: Entscheidung, Schema und gemessener temporärer Spike dokumentiert; Orchestrator-/KPI-Review offen. [ADR-012](../adr/012-kpi-dsl.md), [TASK-015](015-kpi-dsl-spike.md). Keine Engine-/CLI-Implementierung in diesem Task.

Repo: /home/leonnonnast/workspaces/private.nonnast.dev.ekd_board. AGENTS.md (Daten und KPI), TRD-001 R02/R03, TRD-004 §3.4–3.7, §9 (KPI-Definitionen mit lokalisierten Erklärtexten, Schwellen-Standardwerte U31) und contracts/providers/ekd/contract.md lesen.

ZIEL: docs/adr/012-kpi-dsl.md entscheidet die Ausdruckssprache für die deklarative, versionierte KPI-Engine. Leitfrage: der kleinste sichere Weg zu den UX-relevanten Kennzahlen, ohne die AGENTS-Pflichten zu verletzen (AST-, Typ- und Einheitenprüfung, DAG, Testvektoren, Ressourcenlimits, kein I/O, kein eval, kein implizites Jetzt).

UMFANG:
- Optionen vergleichen: (a) cel-go (Apache-2.0; Typprüfung, Kostenlimits, Custom Functions für Reihen und Einheiten), (b) expr-lang/expr (MIT), (c) eigener kleiner Parser. Kriterien: Sicherheit, Einheiten-Typisierung, Fehlermeldungen, Abhängigkeitsgröße, Lizenz, Testbarkeit. Ein Spike in einem Wegwerf-Branch oder unter internal/kpi/spike mit 3 Beispiel-KPIs (E01 Solarstrom, E09 Netzanteil als Quote aus aggregierten Zählern, B05 min/max Füllstand); den Spike danach entfernen oder in P5-T2 überführen.
- YAML-Schema der Definition festlegen: id, version, name/description/explain{was, wie} DE/EN im Glossar-Ton, inputs (Kanal, kind power|energy|percent, Einheit), formula, result unit, quality rules (Mindest-Coverage, Verhalten bei Nullnennern), assumptions, thresholds mit Standardwerten (z. B. Batterie voll ≥ 95 %, leer ≤ 5 %, Nachtfenster 22–6 Uhr; begründen), testVectors.
- Zeitreihenmodell: [start,end) in UTC, Europe/Berlin-Grenzen, native Energieintervalle bevorzugt, Integration nur mit expliziter Methode und maxGap, Coverage = gemeinsame gültige Dauer / angeforderte Dauer; Status complete, partial, unavailable, invalid.
- Registry und Aktivierung: Definitionen in der DB (kpi_definition: id, version, hash, yaml, status, activated_at), atomare Aktivierung und Rollback per CLI-Subcommand (server kpi import|activate|rollback); kein öffentlicher Editor, kein Web-Admin. Damit ist ‚dynamisch ohne Go-Build‘ erfüllt.
- Bilanzbestätigung: Kriterien, wann E10 (selbst genutzt) und die Ersparnis freigeschaltet werden. Vorschlag: Die Live-Bilanzgleichung aus contract.md muss über N Tage innerhalb einer Toleranz liegen. Bis zur Freigabe als Definition mit status=disabled.

AKZEPTANZ: Das ADR hat Optionen, Bewertung, Entscheidung, Konsequenzen, Versionen und Lizenz; das Schema liegt als JSON-Schema unter contracts/kpi/definition.schema.json; die Spike-Ergebnisse mit Messwerten (Kompilierzeit, Laufzeit bei 35 040 Punkten = 1 Jahr in 15 min) sind dokumentiert.

PFLICHT-VERIFIKATION: make format-check && make vet && make lint && make test && make vuln (falls Spike-Code bleibt); git diff --check

TRD: TRD-001 R02, R03; TRD-004 U02, U05, U31, U51, §9.

### P5-T2: KPI-Engine: Parser, Typ- und Einheitenprüfung, DAG, Coverage, Registry mit Rollback

Repo: /home/leonnonnast/workspaces/private.nonnast.dev.ekd_board. ADR-012, contracts/kpi/definition.schema.json, AGENTS.md (Daten und KPI) und TRD-001 R02/R03 lesen.

ZIEL: Eine produktionsreife, fachlich isolierte Engine (internal/kpi), unabhängig von HTTP, DB, Vue und EKD.

UMFANG:
- Laden und Validieren von YAML gegen das Schema; Kompilieren nach ADR-012; Typ- und Einheitenprüfung (W, Wh, kWh, %, h, ct/kWh, €) mit expliziter Konvertierung; Ablehnen unbekannter Referenzen und Zyklen (DAG mit gepinnten Versionen); Limits für AST-Größe, Punktezahl, Abhängigkeitstiefe und Laufzeit per context.
- Auswertung: Eingabe ist ein Series-Bundle (Kanal → Intervalle mit Wert und Qualität) plus Zeitraum, Zeitzone, Datenstand und Schwellen. Ausgabe ist KpiResult {value, unit, coverage, status, assumptions, definitionVersion, hash, dataAsOf}. Null und Nullnenner explizit, nicht-endliche Zahlen ergeben invalid, keine stillen Hochrechnungen; Quoten aus aggregierten Zählern und Nennern.
- Dimensionen Stunde, Tag, Woche, Monat und Jahr mit DST-korrekten lokalen Grenzen.
- Registry: Migration kpi_definition, Import, Aktivierung (atomar, nur nach bestandenen Testvektoren), Rollback; unveränderliche Historie; CLI-Subcommands im Server-Binary: server kpi import <dir>, activate <id>@<version>, rollback <id>, list. Separat autorisiert über Shell-Zugang, nicht über HTTP.
- Fuzz-Tests für Parser und Auswertung.

AKZEPTANZ: Testvektoren aus AGENTS.md (1000 W über 30 min = 0,5 kWh; 2/10 = 20 %); DST-Tag 23 h und 25 h; Nullnenner; Lücken ergeben partial plus Coverage; ungültiger Ausdruck, Einheitenfehler, Zyklus und unbekannte Referenz werden mit verständlicher Meldung abgelehnt; Aktivierung mit falschem Testvektor wird abgelehnt; Rollback stellt die vorherige Version atomar her (PostgreSQL-Integrationstest); Ressourcenlimit bricht teure Ausdrücke ab.

PFLICHT-VERIFIKATION: make generate-check && make format-check && make vet && make lint && make test && make postgres-test && make vuln; go test -run XXX -fuzz FuzzCompile -fuzztime 30s ./internal/kpi

TRD: TRD-001 R02, R03; AGENTS DoD ‚dynamische Definition ohne Go-Build‘.

### P5-T3: KPI-Katalog V1 (UX-getrieben) und KPI-/Series-API

Repo: /home/leonnonnast/workspaces/private.nonnast.dev.ekd_board. TRD-001 R03, TRD-004 (U21, U22, U25, U26, U29, U30, U34, U35, U50, U51, §7 Glossar), ADR-012, internal/kpi und api/openapi.yaml lesen.

ZIEL: Genau die Kennzahlen liefern, die die Laien-Oberfläche braucht, plus die Detailkennzahlen der Ebene 4. Nicht mehr.

UMFANG (kpi/definitions/*.yaml, eingebettet als Startbestand und per CLI importierbar):
- Muss: E01 Solarstrom, E02 Verbrauch, E03 aus dem Netz, E04 eingespeist, E05 Spitzenleistung Solar, E07 Durchschnitt pro Stunde/Tag, E08 Nachtverbrauch, E09 Netzanteil (Fazit-Satz U25 ‚… nicht aus dem Netz‘), B01 bis B03 Batterie geladen/entladen, B04 Füllstand im Schnitt, B05 min/max, V01 Geräteenergie je vorhandenem Gerät, Geld-Kennzahlen: Netzkosten = Σ Import × zeitgültiger Preis, Vergütung = Σ Export × Vergütung (Decimal oder skalierte Integer).
- Soll: B06/B07 (Batterie voll vor Sonnenuntergang bzw. leer vor Mitternacht für „Passt meine Batterie?“), V03 aktive Dauer, C04/C05 als zeitliche Beobachtung.
- Gesperrt bis zur Bilanzbestätigung (status disabled, Erklärtext vorhanden): E10 selbst genutzt, Ersparnis, U35 „gelohnt“.
- Jede Definition mit DE/EN-Texten {was, wie} im Glossar-Ton ohne verbotene Wörter (lint:i18n auch auf die YAML-Texte anwenden) und mit Testvektoren aus synthetischen Reihen.
- API: GET /v1/kpis/definitions (lokalisiert per Accept-Language bzw. Präferenz), GET /v1/installations/{id}/kpis, GET /v1/installations/{id}/series (jetzt vollständig: day/week/month/year, Kanalwahl nach Anlage, Fazit-Satz-Template-Key plus Werte aus KPIs). Datenquelle im LIVE-Modus: Provider über Budget und Cache (Endpunktwahl laut ADR-009); im Sync-Modus später die DB (Schnittstelle vorbereiten, nicht implementieren).
- Antwort enthält dataAsOf, Zeitraum, Zeitzone, Version und Hash für das Erklärfenster.

AKZEPTANZ: Alle Muss-KPIs haben bestandene Testvektoren; der Vergleich mit Fixture-Summen (total/common/work) liegt innerhalb von 0,1 Wh; E2E-taugliche Simulator-Profile liefern sinnvolle Sätze; ein Test belegt, dass das Frontend-Bundle keine Formeln enthält (Grep-Check auf KPI-IDs in Rechenausdrücken ist schwer; stattdessen ein Review-Punkt plus Test, dass alle Sätze aus API-Werten kommen); Cross-Tenant-Tests für die KPI- und Series-Routen.

PFLICHT-VERIFIKATION: make generate-check && make test && make postgres-test && make web-check; ./bin/server kpi import kpi/definitions --dry-run nach make build; cd web && npm run lint:i18n

TRD: TRD-001 R03, R06; TRD-004 U02, U21, U25, U26, U29, U34, U35, U50, U51.

## P6: Verlauf, Geld und persönliche Einstellungen

### P6-T1: Seite „Verlauf“ (S07) mit Zeitumschalter, Diagramm + Tabelle, ehrlichen Lücken, Vergleichen

Repo: /home/leonnonnast/workspaces/private.nonnast.dev.ekd_board. TRD-004 §3.5, 3.6, S07, U50–U55, die Bausteine aus P4-T2, die API aus P5-T3 und ADR-005 (ECharts 6.1.0) lesen.

ZIEL: Vergangenes verstehen und vergleichen, ohne Datumsformulare und ohne Fachbegriffe.

UMFANG:
- Zeitumschalter Tag | Woche | Monat | Jahr mit ‹ Zeitraum › (Pfeile, Wischen als Zusatz, Titel antippbar mit Kalender, Zukunft gesperrt); der Zustand steht in der URL-Query (nur Zeitraum, nie Daten).
- Fazit-Satz aus API-Template; Diagramm (Tag als Kurven, sonst Balken; Solarstrom und Verbraucht als Hauptreihen, Netz und Batterie zuschaltbar); Legende mit Farbe UND Muster; ECharts lazy nur auf dieser Route laden, mit ARIA-Beschreibung; Tabellenansicht für jedes Diagramm (U55).
- Lücken schraffiert mit „keine Messwerte“; Summen mit „mindestens“; leerer Zeitraum mit „Zum letzten Tag mit Daten“; DST ohne Sonderhinweis.
- Zahlenkarten U26 nur für vorhandene Kanäle; Abschnitte Batterie und Geräte; „Genauer ansehen“ mit Detail-KPIs (Ebene 4).
- Vergleichen (Soll U27): Vorzeitraum oder Vorjahr; gestrichelte Reihe plus Satz; Hinweis bei Lücken im Vergleichszeitraum. Das Budget beachten: Vergleich lädt nacheinander, mit Ladezustand.
- Hinweis auf „Daten aufbewahren“ bei langen Rückblicken erst ab P7 einhängen (Slot vorsehen).

AKZEPTANZ: E2E mit Simulator-Profilen inklusive Lückentag, DST-Tag und leerem Zeitraum; Tabellenansicht per Tastatur erreichbar; axe; 320 px und 200 %; reduced motion ohne Chart-Animation; der Bundle-Split ist nachgewiesen (ECharts nicht im Startbundle; Größe im Task dokumentiert).

PFLICHT-VERIFIKATION: make web-check; cd web && npm run lint:i18n && npm run test:e2e; make test

TRD: TRD-001 R06; TRD-004 U24–U28, U29 (Abschnitt), U30, U44, U50, U53–U56.

### P6-T2: Strompreise (S10), Seite „Geld“ (S08) und Einstellungen im Konto (U41)

Repo: /home/leonnonnast/workspaces/private.nonnast.dev.ekd_board. TRD-004 §3.7, §3.9 (U40, U41), S08, S10, F6, TRD-001 R02 (Tarife zeitgültig, ohne Überlappung, Geld als Decimal) und P5-T3 lesen.

ZIEL: „Was bringt mir das?“ ehrlich beantworten; Einstellungen gehen auch im Modus „Nur anschauen“ nicht verloren.

UMFANG:
- Backend: tariff(installation_id, valid_from, import_ct_per_kwh, export_ct_per_kwh als skalierte Integer, z. B. Hundertstel-Cent) mit Exclusion-Constraint gegen Überlappung; GET/PUT /tariffs; installation_settings (display_name, thresholds); preferences (locale, theme, home_layout, dismissed_hints, offer_declined_until). Alles konto- und anlagengebunden; Cross-Tenant-Tests.
- S10: zwei Felder mit Alltagsfragen und Hilfen, deutsches Komma, Euro-Eingabe (0,35) wird als 35 ct erkannt und angesagt; eingeklappt: Gültig seit und weitere Zeiträume; Fehler inline mit erhaltener Eingabe.
- S08: Einladung ohne Preise (U32); Hauptsatz Vergütung und Netzkosten (U34); Aufschlüsselung Menge × Preis = Betrag; Monatsbalken in €; Ersparnis und „gelohnt“ nur, wenn die KPI freigegeben ist, sonst Zeile weg und Begründung im Erklärfenster.
- Jetzt-Karte „Dieser Monat“ (U23) mit Euro bzw. Einladung; Rücksprung nach dem Speichern zur auslösenden Karte (F6).
- Anlagenname „Umbenennen“ (U17) und einmaliger Hinweis „Ihre Einstellungen merken wir uns. Messwerte und Schlüssel nicht.“
- Datenschutzerklärungs-Entwurf um die Einstellungs-Speicherung ergänzen (als Entwurf markiert).

AKZEPTANZ: Unit-Tests für Eingabe-Parsing (0,35 / 35 / 35,5 / ungültig), Tarifwechsel mitten im Monat (zeitgültige Multiplikation), Überlappung abgelehnt, Rundung € ganzzahlig nur in der Anzeige; E2E F6; Logout und neuer Login mit gleichem Konto ergeben die erhaltenen Einstellungen; mit anderem Konto sind sie nicht sichtbar.

PFLICHT-VERIFIKATION: make generate-check && make test && make postgres-test && make web-check; cd web && npm run lint:i18n && npm run test:e2e

TRD: TRD-001 R02, R03, R06; TRD-004 U17, U23, U32–U35, U41.

### P6-T3: Startseite anpassen, „Guter Moment …?“, „Passt meine Batterie?“

Repo: /home/leonnonnast/workspaces/private.nonnast.dev.ekd_board. TRD-004 U22, U23, U29, U31, U49 und die vorhandenen Jetzt-/Verlauf-Komponenten lesen.

ZIEL: Interessierte Nutzer bekommen Tiefe, ohne dass Laien mehr Komplexität sehen.

UMFANG:
- U49 Startseite anpassen: Karten an/aus, Reihenfolge per Ziehen UND per Knöpfen „Nach oben“/„Nach unten“, „Auf Standard zurücksetzen“, automatisches Speichern in preferences.home_layout; Karten ohne Datengrundlage ausgegraut mit Grund.
- U22 Live-Teil: Satz aus dem Live-Backend (Einspeisung = Überschuss vorhanden bzw. Netzbezug); keine Prognose. Der Muster-Teil (‚meist zwischen 11 und 15 Uhr‘) nur mit aufbewahrten Daten, also hinter einem Feature-Gate bis P7.
- U29 „Passt meine Batterie?“ als Karte und Verlaufsabschnitt aus B05–B07 (Soll-KPIs aus P5-T3), Mini-Kalender mit Punkt je Tag (mit Text- und Tabellenalternative); reine Beobachtung, keine Kaufempfehlung. Im LIVE-Modus 30 Tage = 1 Abruf month bzw. Tagesreihen nach Budget; ist das zu teuer, Hinweis auf Aufbewahren (Slot).
- U31 Schwellen unter „Mehr → Meine Anlage → Erweitert“ mit Standardwerten aus den KPI-Definitionen.

AKZEPTANZ: E2E: Layout bleibt über Logout und Login erhalten; Tastaturbedienung der Reihenfolge; Karten erscheinen nur bei Datengrundlage; die Budgetrechnung für die Batterie-Karte steht im Task und hält ADR-009 ein; axe.

PFLICHT-VERIFIKATION: make test && make web-check; cd web && npm run lint:i18n && npm run test:e2e

TRD: TRD-004 U22, U23, U29, U31, U49, U62.

## P7: „Daten für mich aufbewahren“ (Sync mit Einwilligung)

### P7-T1: Einwilligungs-ADR, verschlüsselte Credentials, Consent-Modell mit Generation/Fencing

Repo: /home/leonnonnast/workspaces/private.nonnast.dev.ekd_board. AGENTS.md (LIVE/SYNC, Verschlüsselung, Widerruf), ADR-007, ADR-008, ADR-009, TRD-001 R04/R05, TRD-004 §3.8, S11 und F5 lesen.

ZIEL: Rechtssichere, verständliche Grundlage für freiwilliges Aufbewahren.

UMFANG:
- docs/adr/013-sync-einwilligung.md: Zweck, Umfang (Messwerte als Energieintervalle plus SoC, verschlüsselter Schlüssel; Rohantworten nur, wenn begründet, mit kurzer Retention), Frequenz (Vorschlag: Inkrement alle 60 min mit Überlappung, Backfill nach Budget), Retention (Vorschlag: solange aktiv; nach Beenden Löschung innerhalb von 7 Tagen, Backups laut Betriebsdoku), Widerruf. Die Werte werden im Rahmen der autorisierten Umsetzung begründet in ADR-013 festgelegt und im versionierten Consent sichtbar; keine weitere Nutzerentscheidung erforderlich.
- Migrationen: sync_consent(account_id, version, text_hash, granted_at, revoked_at, generation), stored_credential(account_id, ciphertext, nonce, key_version, created_at), energy_interval, measurement (laut TRD-001 R02, eindeutig je Konto/Anlage/Kanal/Intervall), sync_state(installation, stream, watermark, lease_owner, lease_until).
- internal/credentials/stored: AES-256-GCM mit zufälliger Nonce, AAD = account_id + key_version; Master-Key aus der Env CREDENTIAL_MASTER_KEY (bereits validiert in P1), Keyversion für Rotation; CLI server credentials rotate-master.
- Consent-API GET/PUT /v1/sync-consent mit versioniertem Text (DE/EN aus i18n, Hash in der DB). Widerruf erhöht die generation; jeder Schreib-Commit prüft die generation in derselben Transaktion (Fencing).
- Beenden mit Option „Gespeicherte Daten auch löschen“ (Standard: ja), Löschpfad transaktional.

AKZEPTANZ: Kryptotests (Manipulation von Ciphertext und AAD wird erkannt, falsche Keyversion schlägt fehl); Fencing-Test: ein Commit nach Widerruf schlägt fehl (zwei Transaktionen nebenläufig); nach dem Widerruf existiert kein Credential mehr; Logout lässt Sync laufen, Widerruf stoppt ihn; Consent-Text-Hash wird gespeichert; kein Key im Log.

PFLICHT-VERIFIKATION: make generate-check && make format-check && make vet && make lint && make test && make postgres-test && make vuln

TRD: TRD-001 R02, R04, R05; TRD-004 U36–U39.

### P7-T2: River-Jobs: Backfill, Inkrement, Leases, Watermark, Pausieren, Keywechsel

Repo: /home/leonnonnast/workspaces/private.nonnast.dev.ekd_board. ADR-005 (River 0.51.2, MPL-2.0-Pflichten), ADR-009, ADR-013, AGENTS.md (Idempotente Imports, Leases, River-Payloads) und internal/provider/budget lesen.

ZIEL: Zuverlässiges Abholen der Historie innerhalb des Budgets, ohne Doppelzählung.

UMFANG:
- River im Serverprozess mit kontrolliertem Start und Shutdown (D06); später separat startbar (Flag --worker-only). Die MPL-Pflichten laut ADR-005 umsetzen (Quellhinweis und Lizenz in den Notices).
- Jobs: backfill(installation, month), increment(installation). Payload enthält NUR Referenz-IDs, keine Secrets und keine Daten. Ein aktiver Job pro Konto/Anlage/Strom per DB-Lease. Budgetpriorität niedrigste; neuester Monat zuerst (U38: Fortschritt nach Monaten).
- Endpunktwahl: common/work Tag mit 60m (oder 15m, begründen), consumption/work nur bei vorhandenen Geräten, stateOfCharge nur bei Batterie. Idempotente Upserts plus Watermark-Update atomar in einer Transaktion mit Consent-Generation-Prüfung.
- Inkrement mit Überlappung (laufender Tag wird überschrieben, bis er abgeschlossen ist). 429 → Neuplanung nach ADR-009; 401/403 → Sync pausiert, Status für die UI, kein Retry-Sturm; 404 einer Anlage → Scope entzogen, Anlage pausieren.
- Keywechsel: neuer Key aus einer laufenden Sitzung desselben Kontos (ADR-008), dann neu verschlüsseln, Scope revalidieren und fortsetzen.
- Die KPI- und Series-Datenquelle bei aktivem Sync: abgeschlossene Zeiträume aus der DB, der laufende Tag weiter live; das Erklärfenster zeigt den Datenstand.
- GET /v1/sync-status (pro Anlage: Monate erledigt/offen, pausiert mit Grund, geschätzte Restdauer).

AKZEPTANZ: Integrationstests mit Simulator und PostgreSQL: Doppel-Import ergibt keine Duplikate; zwei Worker ergeben einen aktiven Job (Lease); Absturz mitten im Job hinterlässt den Watermark unverändert; Widerruf während des Jobs verhindert den Commit; 401 pausiert; Budget wird nie überschritten, und Live hat Vorrang (Szenario-Test); DST-Monat korrekt; Shutdown < 10 s.

PFLICHT-VERIFIKATION: make generate-check && make format-check && make vet && make lint && make test && make postgres-test && make vuln; python3 scripts/licenses.py

TRD: TRD-001 R05; TRD-003 D06; TRD-004 U38, U39, U62.

### P7-T3: UI „Daten aufbewahren“: Angebot, Einwilligung (S11), Fortschritt, Beenden, Schlüssel-Ablauf

Repo: /home/leonnonnast/workspaces/private.nonnast.dev.ekd_board. TRD-004 §3.8, U40, U43, U60, S11, F4, F5, F10, §8 sowie ADR-013 lesen.

ZIEL: Aufbewahren ist ein faires Angebot, nie eine Hürde und nie eine Drohung.

UMFANG:
- Angebotslogik U36: ruhige Karte erst ab der zweiten Anmeldung (Zähler im Konto), Hinweis im Verlauf bei langen Rückblicken oder Vergleichen, Eintrag unter „Mehr“; nie im Login-Ablauf, nie als Pop-up; „Nein danke“ sperrt für 90 Tage (preferences.offer_declined_until).
- S11: Vorher/Nachher-Spalten, fünf Angaben aus dem versionierten Text, Häkchen nicht vorausgewählt, zwei gleich gewichtete Knöpfe, Version sichtbar.
- Fortschritt U38 nach Monaten aus /sync-status; Status unter Mehr; Band „Aufbewahren pausiert“ bei 401/403 mit „Neuen Schlüssel einfügen“.
- Beenden U39 mit vorausgewähltem „Gespeicherte Daten auch löschen“ und Folge-Text; Abmelden mit Unterzeile bei aktivem Aufbewahren (F10).
- „Mein Schlüssel“: läuft ab am … (aus /me), Band 14 Tage vorher (U43), „Neuen Schlüssel einfügen“ innerhalb der Sitzung (Keywechsel-Flow; Konflikt-Text bei anderem Konto).
- Muster-Teil von U22 und lange Batterie-Auswertungen bei aktivem Sync freischalten.

AKZEPTANZ: E2E F5 komplett (Angebot ab 2. Login, Einwilligung, Fortschritt, Beenden mit Löschen, danach keine Daten mehr per API); Ablehnung sperrt das Angebot für 90 Tage (Uhr simuliert); Logout bei aktivem Sync lässt den Job weiterlaufen; Keywechsel mit fremdem Konto ergibt Konflikttext; axe; lint:i18n.

PFLICHT-VERIFIKATION: make test && make postgres-test && make web-check; cd web && npm run lint:i18n && npm run test:e2e

TRD: TRD-001 R04; TRD-004 U22, U36–U40, U43, U60, U61.

## P8: Mehr, Export, Löschen, Betrieb und Härtung

### P8-T1: Seite „Mehr“ (S12), Export und vollständige Kontolöschung

Repo: /home/leonnonnast/workspaces/private.nonnast.dev.ekd_board. TRD-001 R06, TRD-004 U40, U42, S12 und AGENTS.md (Export/Löschung, Admin) lesen.

ZIEL: Alles Seltene an einem ruhigen Ort; Nutzer behalten die volle Kontrolle über ihre Daten.

UMFANG:
- S12 mit den Gruppen aus U40 (Meine Anlage, Strompreise, Daten aufbewahren, Mein Schlüssel, Darstellung inkl. Sprache, Theme, Startseite, Meine Daten, Hilfe, Abmelden).
- Export POST /v1/export → Job (River oder synchron mit Größenlimit, begründen) → GET /v1/export/{id}: ZIP mit CSV (lokalisierte Spaltennamen plus maschinenlesbare Variante) und einer LIESMICH-Datei mit Berechnungsweg, Datenstand, Version, Zeitzone in Klartext; enthält Einstellungen, Tarife, Consent-Historie und aufbewahrte Daten; tenantgebunden, no-store, Link mit kurzer Gültigkeit, nicht im PWA-Cache.
- DELETE /v1/account zweistufig in der UI mit einer Liste dessen, was gelöscht wird; das Backend löscht Sitzungen, Credentials, Jobs (abbrechen plus Fencing), Caches, Messwerte, Einstellungen, Tarife und Audit-Bezüge (pseudonymisiert) transaktional; Abschlussmeldung mit Backup-Frist aus der Betriebsdoku.

AKZEPTANZ: Löschtest prüft nach DELETE jede Tabelle auf 0 Zeilen für das Konto (generischer Test über alle tenantgebundenen Tabellen, schlägt bei neuen Tabellen ohne Löschregel fehl); Export eines fremden Kontos ergibt 404; der Export enthält keinen Key; E2E Export und Löschen; axe.

PFLICHT-VERIFIKATION: make generate-check && make test && make postgres-test && make web-check; cd web && npm run test:e2e

TRD: TRD-001 R06; TRD-004 U40, U42.

### P8-T2: Betrieb und Härtung: Metriken, Logs, Security-Header, Restore, Staging

Repo: /home/leonnonnast/workspaces/private.nonnast.dev.ekd_board. TRD-001 R07, TRD-003 (D01–D10), ADR-003, ADR-007, docs/operations.md und docs/system-infra.md lesen.

ZIEL: Betriebsreife ohne zusätzliche Infrastruktur (kein Redis, kein Kubernetes).

UMFANG:
- /metrics im Prometheus-Format, geschützt per Bearer-Token aus der Env (METRICS_TOKEN, in der Config-Validierung ergänzen): API-Latenz und -Fehler, EKD-Calls nach Endpunktklasse und Status, 429-Zähler, Budgetauslastung (aggregiert, ohne Konto-Label), Job-Lag, SSE-Verbindungen, DB-Größe. Keine personenbezogenen Labels. Bibliothek per ADR (prometheus/client_golang, Apache-2.0) oder schlanke eigene Exposition; begründen.
- CSP/HSTS/Permissions-Policy für die neuen Routen prüfen; Eingabegrößenlimits; Rate-Limit für /v1 global; Panic-Recovery mit Request-ID.
- Restore-Probe: scripts/restore-test.sh (pg_dump, Restore in eine frische DB, Migrationen und Smoke); Doku zu Backup-Retention und Löschfristen.
- Staging-Konzept: Railway-Umgebung „staging“ mit eigener DB im selben Postgres (ADR-003-konform) und Simulator-Provider per Env PROVIDER=sim; Produktion erzwingt PROVIDER=ekd. Doku in operations.md; Deployment führt der Orchestrator bzw. Nutzer durch.
- Container-Smoke erweitern (Login gegen Simulator, SSE-Heartbeat, Metriken nur mit Token).

AKZEPTANZ: Metriken ohne Token ergeben 401; kein Label enthält Konto, Anlage oder IP (Test); Restore-Test grün gegen postgres:18.3-alpine3.23; Header-Tests; operations.md vollständig (Variablen, Rotation des Credential-Master-Keys, Rollback, Restore, Staging).

PFLICHT-VERIFIKATION: make format-check && make vet && make lint && make test && make postgres-test && make vuln && make web-check; bash scripts/restore-test.sh; make build && bash scripts/container-smoke.sh

TRD: TRD-001 R07; TRD-003 D01–D10.

## P9: V1-Abnahme und Release-Vorbereitung (G07)

### P9-T1: Vollständige E2E-, Barrierefreiheits- und Sicherheitsabnahme

Repo: /home/leonnonnast/workspaces/private.nonnast.dev.ekd_board. AGENTS.md (DoD, G01–G07), TRD-001, TRD-004 §11 und alle Tasks P2–P8 lesen.

ZIEL: Den nachweisbaren V1-Stand herstellen; Lücken werden geschlossen oder offen ausgewiesen.

UMFANG:
- E2E-Matrix (Playwright, Chromium plus WebKit-Mobile; Firefox, falls mit gepinnter Version stabil) gegen den Simulator: F1, F1b, F2, F3 (alle Fehler aus TRD-004 §8), F4, F5 mit Widerruf, F6, F10, U16-Profile, Export, Löschung, Demo offline, zwei Tabs, Scope-Entzug während SSE, zwei Keys desselben Kontos, parallele Erstlogins, Keywechsel mit fremdem Konto.
- Barrierefreiheit: axe auf allen Screens hell und dunkel (0 kritische/ernste Befunde), Reflow 320 px, 200 % Schrift, reduced motion, Tastatur-Durchgang per Skript; Checkliste für manuelle Screenreader-Durchgänge (VoiceOver, TalkBack, NVDA) in docs/verification/ vorbereiten.
- Sicherheit: Cross-Tenant-Testsuite über alle /v1-Routen generiert aus der OpenAPI (jede Route mit fremder ID ergibt 404/403); Secret-Scan (gitleaks o. ä. per ADR gepinnt) in CI; npm audit, govulncheck und Lizenzinventar aktualisiert; Header-Check.
- Verbotswort-Check über i18n und KPI-Texte; Textreview-Checkliste DE/EN.
- Lighthouse mobil für /, /beispiel, /hilfe, /app/jetzt (Simulator) mit dokumentierten Werten.
- DE/EN-Handbuch (docs/manual.md, Nutzerhandbuch in Alltagssprache) und README aktualisieren; CHANGELOG; Version 0.9.0.

AKZEPTANZ: Alle automatisierten Prüfungen grün und in docs/tasks/<nr>-v1-abnahme.md mit echten Befehlsausgaben belegt; offene manuelle Punkte stehen als Liste mit Verantwortlichem (Nutzer) da; nichts wird als bestanden ausgewiesen, was nicht gelaufen ist.

PFLICHT-VERIFIKATION: make openapi-lint && make generate-check && make format-check && make vet && make lint && make test && make postgres-test && make vuln && make web-check; cd web && npm run lint:i18n && npm run test:e2e; bash scripts/restore-test.sh; make build && bash scripts/container-smoke.sh; python3 scripts/licenses.py

TRD: TRD-001 R01–R07; TRD-002; TRD-003; TRD-004 §11.

### P9-T2: Release-Kandidat: autorisierter Live-Contract-Lauf, Usability-Test-Paket, Rechts- und Freigabeunterlagen

Repo: /home/leonnonnast/workspaces/private.nonnast.dev.ekd_board. AGENTS.md (G07), docs/tasks/001-provider-discovery.md, ADR-008, ADR-013 und TRD-004 §10/§11 lesen.

ZIEL: Alles vorbereiten, was der Nutzer für die Freigabe von 1.0.0 braucht. Codex führt keine Deployments aus. Live-Läufe sind nur separat markiert, opt-in mit EKD_LIVE_TESTS=1, ausschließlich mit EKD_TEST_API_KEY aus /home/leonnonnast/.config/ekd_board/test.env und maximal zehn Requests je Lauf zulässig; niemals Key/Präfix oder Rohantworten ausgeben oder speichern. Kein Zugriff auf raw/ der Übergabe.

UMFANG:
- scripts/ekd-live-contract.sh: führt go test -tags ekdlive aus; der Key kommt ausschließlich aus /home/leonnonnast/.config/ekd_board/test.env (EKD_TEST_API_KEY), aktiviert nur mit EKD_LIVE_TESTS=1; höchstens 10 Requests; die Ausgabe ist redigiert. Prüfpunkte: Vorzeichen batteryPower bei Ladung bzw. Entladung (Anleitung: tagsüber mit ladender Batterie ausführen), ob 304 das Kontingent belastet (Hinweis: nur mit Zählmethode prüfbar, sonst offen lassen), Bestätigung der Fixtures.
- docs/verification/usability-test.md: Leitfaden für mindestens 5 Laien (davon mindestens 2 über 60) und 2 interessierte Nutzer; Aufgaben, Messgrößen (Median < 2 min bis Energiefluss), Protokollvorlage ohne Schlüssel und personenbezogene Daten; Hinweis, Testschlüssel danach zu rotieren.
- docs/release/v1-freigabe.md: Checkliste G07 (Staging-Smoke, Migration/Restore, Datenschutz, Rechtstexte, Rollback) und die externen Blocker (EKD-Nutzungsrechte/Drittanbieter-Erlaubnis und UUID bei Eigentümerwechsel), angenommene ADR-008-Entscheidung (b+c), festgelegte ADR-013-Werte sowie noch zu erbringende G07-/App-/Datenschutz-/Betriebsnachweise.
- Rechtstext-Entwürfe (Impressum, Datenschutz) auf den Endstand bringen: LIVE, Einstellungen U41, Aufbewahren, Export/Löschung, Unabhängigkeitshinweis; klar als Entwurf bis zur rechtlichen Prüfung markiert; kein zusätzlicher Architektur-Entscheidungsvorbehalt.

AKZEPTANZ: Das Skript bricht ohne Env sauber ab und schreibt nie den Key; die Freigabe-Checkliste verweist auf jeden Nachweis; alle offenen Blocker sind mit Verantwortlichem gelistet; Version bleibt 0.x, bis der Nutzer freigibt.

PFLICHT-VERIFIKATION: bash scripts/ekd-live-contract.sh (ohne Env, erwartet sauberen Abbruch mit Hinweis); make test && make web-check; git diff --check

TRD: TRD-001 R01, R07; TRD-003 D09; TRD-004 §10, §11.

## Externe Blocker vor öffentlichem 1.0.0

- EKD-Nutzungsbedingungen und Drittanbieter-Erlaubnis sind ungeklärt (Nutzer/Orchestrator holt belastbare Auskunft ein). Auch die Übernahme der Fremdspec begründet keine Nutzungslizenz.
- EKD muss klären, ob Anlagen-UUIDs bei Eigentümerwechsel neu vergeben werden. ADR-008 Option (b)+(c) ist angenommen; gespeicherte Kontodaten bleiben ohne bestätigte Kontinuität gesperrt.

## Offene technische Nachweise und geplante Arbeiten

- Stabile Kunden-ID NICHT belegt; durch den angenommenen Anlagenanker ersetzt, kein offener Nutzerentscheid.
- Vorzeichen von now.batteryPower bei Bewegung und Kontingentverbrauch von 304 ungeprüft. Bis zum Nachweis keine unbelegte Richtungsanzeige, 304 konservativ zählen. 429-Retry-After ist unbekannt.
- App-Menütexte/Screenshots für S02 verifizieren; ohne Bilder bleibt der neutrale Textpfad möglich. Usability-, Screenreader-, Sicherheits-, Restore- und G07-Nachweise in P9 erbringen.
- Consent-Werte in P7-T1/ADR-013 begründen, Datenschutz und Rechtstexte im Rahmen der Umsetzung fertigstellen.
- P1-Commit c26f9ea ist vorhanden; GitHub-CI, Branchschutz und Railway-Betriebsnachweise werden dadurch nicht behauptet.
- Produktive Testschlüssel nach Tests rotieren; keine Schlüssel/Präfixe/Kundendaten in Artefakten. Live-Zugang ausschließlich wie oben angegeben.

## Usability-Meilensteine

- Nach P3: Klick-Test des Einstiegs mit 2–3 Laien gegen Staging/Simulator (früh, günstig).
- Nach P4: Test „Was macht meine Anlage gerade?“ mit der Beispiel-Anlage.
- In P9: vollständiger Test laut TRD-004 §11 (mindestens 5 Laien, davon mindestens 2 über 60, plus 2 interessierte Nutzer), danach Schlüssel rotieren.

P5-T2-Implementierungsnachweis: [TASK-016](016-kpi-engine-registry.md), [ADR-023](../adr/023-kpi-engine-registry.md). Begrenzter ausführbarer Kern nach ADR-012 mit Schema-/Einheiten-/DAG-/Intervallprüfung, lokaler Kalenderdimension und Shell-Registry samt Migration 4/atomarem Manifest-Rollback implementiert und lokal geprüft. Erweiterte Masken-/Fenster-/Hysterese-/Tariffunktionen werden bis zum geprüften Ausbau abgelehnt. Kein aktivierter Katalog oder KPI-API-/Dashboard-Anschluss; Orchestrator-/KPI-/SQL-Review bleibt offen.

P5-T3-Implementierungsnachweis: [TASK-017](017-kpi-katalog-api.md), [ADR-024](../adr/024-kpi-katalog-live-api.md). Startkatalog und autorisierte LIVE-KPI-/Series-API, exakter Geldkern, Dashboard-Fazit aus API-Werten. Kein Sync-DB-Adapter oder Tarifformular; B06/B07 ohne belegte Voraussetzungen offen.

P6-T1-Implementierungsnachweis: [TASK-018](018-verlauf.md), [ADR-025](../adr/025-verlauf-native-intervalle.md). Verlauf mit Zeitnavigation, nativen Diagrammen/Tabellen, Backend-Karten/Erklärungen und seriellen Vergleichen. ECharts bleibt außerhalb von Startimporten und öffentlichem Vorabladen. Keine neue Migration oder Pflichtvariable; Retention-Angebot bleibt P7 vorbehalten.

P6-T2 lokal implementiert: [TASK-019](019-tarife-geld-einstellungen.md), [ADR-026](../adr/026-tarife-und-einstellungen.md). Strompreise/Geld/Monatskarte und erhaltene Kontoeinstellungen; Orchestrator-/SQL-/KPI-/Security-Review und G07 bleiben offen.


P6-T3-Teilnachweis U22/U23/U29/U31/U49/U62: [TASK-020](020-startseite-vertiefung.md), [ADR-027](../adr/027-startseite-und-batteriebeobachtungen.md). Kontogebundene Reihenfolge mit Ziehen/Knöpfen und Reset, Backend-Netzrichtung, Monats-Batteriebeobachtung ohne Tagesfanout sowie erweiterte Schwellen aus Definitionsvorgaben. B06/B07 bleiben fachlich gesperrt; kein P7-Muster-/Aufbewahren-Angebot.

P7-T1-Teilnachweis: [TASK-021](021-sync-einwilligung.md), [ADR-013](../adr/013-sync-einwilligung.md). Versionierte DE/EN-Consent-API, AES-256-GCM-/Rotations-CLI, Migration 6 und transaktionaler Widerruf mit DB-Fencing. Keine neue Pflichtvariable; S11/U36/U38 und Importworker bleiben P7-T2/T3. Generatorreproduktion bytegleich, Git-Teil des Generate-Gates bis zum Orchestrator-Commit rot. Keine Betriebs-/Releasefreigabe behauptet.


P7-T2-Implementierungsnachweis R05/D06/U38/U39/U62: [TASK-022](022-sync-importworker.md), [ADR-028](../adr/028-sync-importworker.md). River 0.51.2 im Server und `--worker-only`, Migration 7/River-Tabellen, native Tagesimporte mit Monatscursor, DB-Lease und atomarem Consent-/Watermark-Fencing. Gemeinsames niedrig priorisiertes Konto-Budget, Fehlerpausen, bestätigter Keywechsel, autorisierter Status und DB-/heute-Live-Datenquelle. Keine neue Pflichtvariable oder Oberfläche; S11/Fortschrittsdarstellung bleibt P7-T3. Review und G07 separat.


P7-T3-Implementierungsnachweis: [TASK-023](../../docs/tasks/023-aufbewahren-oberflaeche.md), [ADR-029](../../docs/adr/029-aufbewahren-oberflaeche.md). Kontogebundenes Angebot ab zweiter Anmeldung und 90-Tage-Ablehnung, S11 mit versionierten Angaben, Monatsfortschritt/Widerruf, Logout-Hinweis und bestätigter Keywechsel samt Ablaufband. Bedarfsgebundene Sync-Beobachtungen (O01@1, Kernel 3) und längere Batterie-Rückblicke. Keine Migration, Abhängigkeit oder neue Pflichtvariable; Review/G07 und externe 1.0.0-Blocker bleiben offen.

P8-T2 lokal implementiert: [TASK-025](025-betriebsreife.md), [ADR-031](../adr/031-betriebsreife-und-metriken.md). Geschützte Metriken, API-Schutz/Recovery, Migrations-CLI, disposable Restore-/Simulator-Containerprobe und getrenntes Staging-Konzept. Neues Pflichtsecret METRICS_TOKEN für Produktion/Staging; kein Deployment/Variablenwechsel. Reale Retention/Staging/G07 separat.
