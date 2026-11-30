# EKD Customer API – Vertragsbericht

## Quellen und Evidenzgrenzen

- [Doku] Offizielle Quelle: https://developer.ekd-solar.de/customer-api.spec.yaml, OpenAPI 3.0.0, `info.version: 0.64.6`; unverändert unter [customer-api.spec.yaml](customer-api.spec.yaml), Prüfsumme im [README](README.md).
- [Live] Übergebener Discovery-Bericht vom 30.11.2026, ca. 16:58–17:00 UTC: ein autorisierter Key, eine Anlage, 30 GET-Requests einschließlich eines absichtlich ungültigen Keys, kein 429. Diese Befunde stammen vom Orchestrator; bei dieser Übernahme wurde kein Live-Test wiederholt.
- [Abgeleitet] Kennzeichnung: `[Doku]` bezeichnet Spezifikationsbefunde, `[Live]` ausschließlich berichtete Beobachtungen, `[Abgeleitet]` Schlussfolgerungen, konservative Produktregeln oder noch zu prüfende Annahmen. Beobachtungen einer Anlage garantieren kein allgemeines Providerverhalten.
- [Abgeleitet] [Fixtures](../../../tests/fixtures/ekd/) bewahren Antwortformen, enthalten aber synthetische Identitäten, Zeitangaben und Messwerte; sie sind keine Messnachweise. Rohantworten und Keys werden nicht übernommen.

## 1. Dokumentierter Vertrag [Doku]

- [Doku] Basis-URL `https://product.ekd-iot.de`; Präfix `/api/v1`. Authentifizierung mit `x-client-api-key` und Pflicht-Header `x-client-type: de.ekd.customer.apiclient`. Key-Form `v1_<zahl>_<secret>`.
- [Doku] Alle dokumentierten Operationen sind GET. Ein explizites Kunden-ID- oder Scope-Feld ist in der Spec nicht vorhanden. `GET /customer/installation` liefert ein Array von Objekten mit `uuid`; mehrere Anlagen sind strukturell vorgesehen.
- [Doku] `GET /customer/apiAccess` liefert `documentationUrl`, `apiKeyRedacted`, `apiKeyCreatedAt`, `apiKeyValidUntil` (nullable). Die Bedeutung der Zahl im Key-Präfix ist nicht dokumentiert.
- [Doku] `GET /installation/{installationIdOrUuid}/now/all/power` liefert `pvPower`, `housePower`, `gridPower`, `batteryPower`, `wallboxPower`, `heatPumpPower`, `heatingRodPower`, `batterySoc`: laut Spec required und nullable. Leistungen in W, Füllstand in %. Verbraucher negativ; Netz positiv bei Bezug. Batterie positiv bei „draw > feed“.

| Pfad relativ zu `/api/v1` | Dokumentierter Zweck/Vertrag |
|---|---|
| `/customer/installation` | [Doku] Anlagen-UUIDs |
| `/customer/apiAccess` | [Doku] Key-Metadaten |
| `/installation/{installationIdOrUuid}/now/all/power` | [Doku] Momentanleistung |
| `/installation/{installationUuid}/history/common/power` | [Doku] gemeinsame Leistungsreihen |
| `/installation/{installationUuid}/history/common/work` | [Doku] gemeinsame Energiereihen |
| `/installation/{installationUuid}/history/consumption/power` | [Doku] Leistungsreihen je Verbraucher |
| `/installation/{installationUuid}/history/consumption/work` | [Doku] Energiereihen je Verbraucher |
| `/installation/{installationUuid}/history/gridDraw/work` | [Doku] Netzbezug; Enum enthält week, Beschreibung beschränkt auf day |
| `/installation/{installationUuid}/history/stateOfCharge` | [Doku] Füllstand; Response als `HistoryTotalResDto {value}` referenziert |
| `/installation/{installationUuid}/total/common/work` | [Doku] Energiesummen |

- [Doku] History: `period` = day/week/month/year, `date` erforderlich; je Operation als date oder date-time beschrieben. `resolution` = 15m/60m bei common optional, bei stateOfCharge Pflicht, bei consumption nicht dokumentiert.
- [Doku] Gemeinsame History-Reihen: `generation`, `consumption`, `batteryFeed`, `batteryDraw`, `gridFeed`, `gridDraw`. Verbrauchsreihen: `house`, `heatPump`, `heatingRod`, `wallbox`.
- [Doku] `HistoryDataResDto`: `total`, `timeline[]` mit `fromTimestamp`, `toTimestamp`, `value`; fehlende Werte können null sein. Energie in Wh; `total` auch bei Leistungsreihen als gesamte Arbeit in Wh beschrieben. Keine Pagination-Parameter dokumentiert.
- [Doku] 60 Requests pro Stunde und Account, gleitend über vier Viertelstunden; Überschreitung: 429 mit `rate_limit_exceeded`. Daraus folgt keine zugesicherte Mess- oder Abruffrequenz.

## 2. Übergebene Live-Beobachtungen (30.11.2026) [Live]

### Authentifizierung und Identität [Live]

- [Live] Beide Header erforderlich; ohne `x-client-type`: 401 mit lediglich `error.message = Unauthorized`, `error.statusCode = 401`. Ungültiger Key: 401, `invalid_api_key`, „Supplied api key is invalid“.
- [Live] Key-Metadaten enthielten Erstell-/Ablaufzeit als ISO-8601 UTC mit Millisekunden; beobachteter Abstand sechs Monate. Keine stabile Kunden-ID; Anlagenliste enthielt genau eine UUID. Kein Name, keine Adresse, Zeitzone, kWp oder Speichergröße in den untersuchten Antworten.
- [Live] Eine unbekannte Anlagen-UUID ergab 404 „Not found“. Die numerische `installationId` wurde in den untersuchten Antworten nicht geliefert. Ein Scope-Entzug oder Zugriff auf eine bekannte fremde Anlage wurde damit nicht nachgewiesen.
- [Live] GET mit Origin-Header lieferte kein `Access-Control-Allow-Origin`. Die untersuchte Antwort enthielt keinen Cache-Control-Header, aber schwaches ETag; `If-None-Match` ergab 304.

### Endpunkte und Antwortformen [Live]

- [Live] Alle zehn oben aufgeführten Endpunkte antworteten in den getesteten Varianten mit 200; `/history/gridDraw/work` lieferte bei week stattdessen 501. Im geprüften Material keine Pagination.
- [Live] `now/all/power`: PV und Batterie beim Test 0 W, Haus negativ und Netzbezug positiv; Füllstand vorhanden. `heatPumpPower` und `heatingRodPower` fehlten vollständig. Die beobachteten Leistungswerte waren Vielfache von 100 W; zwei Abrufe etwa eine Minute auseinander unterschieden sich. Kein Messzeitstempel in der Antwort.
- [Live] Gemeinsame History: `total` in Wh auch bei power; `value` bei power in W, bei work in Wh. Tagessummen aus common/history und total/common/work stimmten im Bericht bis auf weniger als 0,1 Wh überein.

| Anfrage | Beobachtung |
|---|---|
| common/power, day, 15m | [Live] 96 Viertelstunden; Summe aus Leistung × 0,25 h entspricht total in Wh |
| common/power, day, ohne resolution | [Live] 144 Zehnminuten-Buckets |
| common/power, laufender Tag, 15m | [Live] nur bis einschließlich laufendem Bucket; keine Zukunfts-Buckets |
| common/work, day, 60m | [Live] 24 Stunden-Buckets |
| common/work, day, ohne resolution | [Live] 6 Vierstunden-Buckets |
| common/work, week | [Live] Tages-Buckets, Montag bis Sonntag |
| common/work, month | [Live] Wochen-Buckets, an Monatsgrenzen gekappt; laufende Woche eingeschlossen |
| common/work, year | [Live] Monats-Buckets bis laufendem Monat; ältere Monate ohne Daten mit null |
| common/work, day vor Datenbeginn | [Live] 24 Buckets mit value null, aber total 0 |
| consumption/power, day | [Live] 144 Zehnminuten-Buckets; house vorhanden, heatPump/heatingRod null, wallbox vorhanden mit 0 |
| consumption/work, day | [Live] 6 Vierstunden-Buckets; date als YYYY-MM-DD und UTC-date-time akzeptiert; resolution=60m ignoriert |
| gridDraw/work, day, 15m | [Live] 96 Buckets in Wh |
| gridDraw/work, week | [Live] 501 not implemented |
| stateOfCharge, day/15m bzw. week/60m | [Live] 96 bzw. 168 Buckets; `{total:null,timeline:[…]}` statt `{value}`; Werte in % |
| stateOfCharge, ohne resolution | [Live] 400 „Validation failed (enum string is expected)“ |

- [Live] History-Reihen waren nicht negativ. Nachts deckten batteryDraw und gridDraw den Verbrauch bei generation 0. Die berichtete Tagesbilanz erfüllte `generation + gridDraw + batteryDraw = consumption + gridFeed + batteryFeed`.
- [Live] Tagesgrenzen lagen im November bei 23:00 UTC des Vortags, im Sommerbeispiel bei 22:00 UTC. Jahres-Buckets zeigten saisonal wechselnde UTC-Grenzen. Zeitstempel enthielten UTC, Millisekunden und Z. Übergangstage mit 23/25 Stunden wurden nicht getestet.
- [Live] Kein 429 provoziert; keine Rate-Limit- oder Retry-After-Header in den untersuchten 200/4xx-Antworten. Ob 429 Retry-After liefert und ob 304 das Kontingent belastet, bleibt unbekannt.

### Fehler [Live]

- [Live] Typische Form: `{timestamp,path,error:{code,statusCode,message,errorCode}}`; fehlender Client-Header wich davon ab. `path` kann die Anlagen-UUID und Query enthalten. Die entsprechende synthetische Fixture verwendet deshalb nur den berichteten minimalen Fehlerbody; zusätzliche Metadaten der Übergabe-Fixture wurden entfernt.

| Fall | Status und Code |
|---|---|
| Ungültige resolution / fehlende SoC-resolution | [Live] 400, unknown |
| Ungültiger Key | [Live] 401, invalid_api_key |
| Fehlender Client-Header | [Live] 401, kein errorCode |
| Unbekannte UUID | [Live] 404, unknown |
| gridDraw/work week | [Live] 501, unknown |

## 3. Ableitungen und verbindliche Grenzen [Abgeleitet]

- [Abgeleitet] Keine Bedeutung der Key-Präfixzahl, Identitätsstabilität bei Rotation oder beim Eigentümerwechsel aus dem Einzeltest ableiten. Kontoanker ist gemäß angenommenem [ADR-008](../../../docs/adr/008-kontoanker-anlagen-uuid.md) die authentifiziert gelieferte Anlagen-UUID; Historien-/Einstellungszugriff braucht den dort beschriebenen Kontinuitätsnachweis. Keine Hashbildung über die gesamte Anlagenmenge als Identität.
- [Abgeleitet] Serverintegration verwenden; keine Keys im Browser-Storage oder Bundle. LIVE nur temporäre serverseitige Credentials, keine persistierten Keys/Messwerte; verschlüsselte persistierte Credentials erst nach separatem SYNC-Consent. Fehlendes CORS in einer Antwort beweist keine allgemeine CORS-Policy.
- [Abgeleitet] `gridDraw` = Bezug, `gridFeed` = Einspeisung, `batteryFeed` = Laden, `batteryDraw` = Entladen passen zur berichteten Energiebilanz. Das Vorzeichen von `now.batteryPower` bei Bewegung ist live unbestätigt: positiv = Entladung bleibt Ableitung, keine Freigabe für eine unbelegte Richtungsanzeige.
- [Abgeleitet] PV, Haus, Netz, Batterie, Füllstand und Wallbox sind in den getesteten Formen verfügbar. Wärmegeräte sind unbestätigt. Fehlende/null Felder bedeuten unbekannt/nicht gemeldet; keine sichere Aussage „Gerät nicht vorhanden“. Gerätefähigkeiten nur bei ausreichender Evidenz anzeigen.
- [Abgeleitet] `house` war bei ruhender Wallbox gleich common.consumption. Die Inklusivität von housePower sowie Geräte-Doppelzählung unter aktiver Last bleiben ungeprüft; keine universelle Summenformel aus diesem Fall ableiten.
- [Abgeleitet] Vielfache von 100 W belegen keine garantierte Rundung. Ohne Messzeitstempel bleibt das Messalter unbekannt; Abrufzeit separat anzeigen. Fehlendes total/total 0 bei ausschließlich null-Buckets ist keine gemessene Nullenergie.
- [Abgeleitet] Europe/Berlin passt zu den beobachteten Grenzen, wird aber nicht von der API geliefert. Als explizite Anlagenkonfiguration behandeln, nicht weltweit behaupten. DST 23/25 h sowie halb offene Intervalle [start,end) sind durch gesonderte Tests abzusichern.
- [Abgeleitet] 304 bis zum Gegenbeleg als Budgetverbrauch zählen; 429/Retry-After robust behandeln. Keine fixe Abruffrequenz allein aus 60/h ableiten; Budgetkoordination und Priorisierung sind in [ADR-009](../../../docs/adr/009-ekd-abrufbudget.md) angenommen: eigene Grenze 50/h je Kontoanker, 2-min-Live-Richtwert mit Streckung, PostgreSQL-Buckets und nachfragegebundene Caches. Kein Retry-After bei 429 ist belegt; Fallback nächste Viertelstundengrenze plus Jitter, vorhandenen gültigen Header zusätzlich beachten. Live-Abrufe nur bei aktiver Nachfrage, Caches nur kurzlebig und tenant-/scopegebunden; dauerhaftes Speichern nur mit Consent.
- [Abgeleitet] Fehlerbodies nie ungefiltert protokollieren/anzeigen. Read-only-Operationen ersetzen keine Scope-/Tenant-Prüfung. Mehranlagen, reduzierte Scopes und Keyrotation benötigen Simulator- und separat autorisierte Live-Tests.

## 4. Offene Punkte [Abgeleitet]

- [Abgeleitet] Vor öffentlichem 1.0.0 blockierend: EKD-Nutzungsbedingungen/Drittanbieter-Erlaubnis und EKD-Auskunft, ob Anlagen-UUIDs bei Eigentümerwechsel neu vergeben werden; verantwortlich für externe Klärung: Nutzer/Orchestrator.
- [Abgeleitet] Keine stabile Kunden-ID belegt; durch ADR-008 (angenommen, Option b+c) als Implementierungsblocker abgelöst. UUID-Stabilität bei Eigentümerwechsel bleibt ausdrücklich ungeklärt.
- [Abgeleitet] Technisch offen: batteryPower-Vorzeichen bei Bewegung, 304-Kontingent, 429-Header, Retention/Korrekturen, Geräteinklusion, Rechteentzug, Mehranlagen und DST-Übergangstage. Konservative Regeln erlauben Weiterarbeit, keine Behauptung bestandener Nachweise.
- [Abgeleitet] Neue Live-Tests ausschließlich opt-in (`EKD_LIVE_TESTS=1`, separat markierter Contract-Test), Key nur aus `/home/leonnonnast/.config/ekd_board/test.env` (`EKD_TEST_API_KEY`), maximal zehn Requests je Lauf; keine Ausgabe oder Speicherung des Keys/Präfixes, keine Rohantworten und kein Zugriff auf das raw-Verzeichnis der Übergabe.
