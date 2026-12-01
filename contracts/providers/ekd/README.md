# EKD Customer API 0.64.6

Verbindliche Providerquelle für Adapter und Contract-Tests: [unveränderte OpenAPI-Spec](customer-api.spec.yaml), [Vertragsbericht mit Doku-/Live-/Ableitungsmarkierungen](contract.md) und [synthetische Fixtures](../../../tests/fixtures/ekd/README.md). Stand: 30.11.2026. Übernahme aus dem vom Orchestrator bereitgestellten Discovery-Paket; kein neuer Live-Aufruf und kein Zugriff auf dessen raw-Verzeichnis.

Originalquelle: https://developer.ekd-solar.de/customer-api.spec.yaml, `info.version: 0.64.6`, OpenAPI 3.0.0. SHA256 der unveränderten Quelldatei und der übernommenen Datei:

```text
d5d21593fe0327359b24762623f5e2a9fad2c7512057e4a91fcf60648bfd007b
```

Der Bytevergleich mit der Übergabequelle ist bestanden. Die öffentlichen Beispiel-UUIDs und das Key-Formatbeispiel innerhalb der Fremdspec stammen vom Provider und sind keine übernommenen Kundenidentitäten. Die Spec wird weder normalisiert noch zur Behebung von Upstream-Fehlern geändert. Keine Lizenz in `info.license`; daraus keine Freigabe für Drittanbieter-Verarbeitung oder Weiterverbreitung ableiten. Nutzungsrechte bleiben extern zu klären.

## Abweichungen und Grenzen

| Thema | Spec | Übergebener Live-Befund vom 30.11.2026 |
|---|---|---|
| stateOfCharge | `HistoryTotalResDto {value}` | `{total:null,timeline:[…]}` |
| now-Wärmegeräte | required, nullable | heatPumpPower/heatingRodPower fehlen vollständig |
| gridDraw/work week | Enum erlaubt week, Text nennt nur day | 501 |
| Default-Auflösung | nicht beschrieben | power/day 10 min, work/day 4 h |
| consumption resolution | nicht dokumentiert | 60m wird ignoriert |
| Datum | je Operation date oder date-time | bei getesteter consumption-Anfrage beide akzeptiert |
| Fehlerbody | ErrorResDto | fehlender Client-Header liefert minimale 401-Antwort |
| Fehlende Messungen | nullable Werte | ausschließlich null-Buckets bei total 0 möglich |
| Kundenidentität | keine stabile Kunden-ID vorgesehen | nur Anlagen-UUID erhalten; Rotation/Eigentümerwechsel ungeprüft |
| Rate-Limit | 60/h pro Account, Fenster rückt alle 15 Minuten weiter | nicht ausgereizt; 429/Retry-After und 304-Verbrauch ungeklärt |

Weitere Befunde, Einheiten, Zeitgrenzen und Einschränkungen stehen im Vertragsbericht. Dortige Aussagen über eine einzelne Anlage sind keine allgemeine Provider-Garantie. Das Vorzeichen von batteryPower bei Bewegung ist nur abgeleitet, Geräteinklusion und Messalter sind nicht bestätigt. Fehlend/null ist niemals eine gemessene Null.

## Reproduzierbare Prüfung

```sh
sha256sum contracts/providers/ekd/customer-api.spec.yaml
grep -rEn 'v1_[0-9]+_[A-Za-z0-9]{6,}' . --exclude-dir=node_modules --exclude-dir=.git
grep -rEn '[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}' tests/fixtures
npx --yes @redocly/cli@1.34.5 lint contracts/providers/ekd/customer-api.spec.yaml
git diff --check
```

Gepinntes Entwicklungswerkzeug gemäß [ADR-014](../../../docs/adr/014-provider-spec-validierung.md), kein Laufzeitpaket. Tatsächlicher Redocly-Lauf: **Exit 1, ein Fehler und acht Warnungen** mit unveränderter Standardkonfiguration:

- Fehler `operation-summary`: fehlende summary bei GET history/consumption/work (Spec Zeile 321).
- Warnung `info-license`: Lizenz fehlt (Zeile 732).
- Sieben Warnungen `no-invalid-media-type-examples`: 404-Beispiele ohne schema-pflichtiges errorCode (Zeilen 48, 139, 230, 311, 392, 475, 569).

Keine Ignore-Datei, keine Regelabsenkung, keine Änderung der Fremdspec. Der Validator meldete außerdem veraltete transitive Entwicklungspakete beim einmaligen npx-Download; diese wurden nicht in den Produktgraph aufgenommen. Die Provider-Lint-Prüfung ist ausdrücklich nicht grün. Eigene API-Contracts werden ab P2-T4 unabhängig und strikt geprüft.

[Abschluss-/Gate-Nachweis TASK-001](../../../docs/tasks/001-provider-discovery.md), [angenommener Kontoanker ADR-008](../../../docs/adr/008-kontoanker-anlagen-uuid.md), [Roadmap](../../../docs/tasks/000-v1-roadmap.md). Vor öffentlichem 1.0.0 extern blockierend: EKD-Nutzungsbedingungen/Drittanbieter-Erlaubnis und EKD-Auskunft zur UUID bei Eigentümerwechsel.

## Adapter

Implementierung unter `internal/provider/ekd`, interner Vertrag und synthetischer Simulator unter `internal/provider` bzw. `internal/provider/sim`. [ADR-016](../../../docs/adr/016-provider-adapter-simulator.md) dokumentiert Zeit-/Qualitätssemantik, feste Origin, Timeout und Bilanzprüfung. [TASK-007](../../../docs/tasks/007-provider-adapter-simulator.md) enthält lokale Nachweise. Der Adapter bestätigt keine bislang offenen Providerannahmen und ersetzt weder Scope- noch Budgetkoordination.

Anwendungsseitige Abrufkoordination: internal/budget und internal/provider/cached setzen Reservierung, 429-Pause und RAM-ETag-Cache gemäß [ADR-017](../../../docs/adr/017-budget-und-ram-cache.md) um. Keine neuen Providerannahmen oder Live-Aufrufe; Auth-/Routenanschluss separat. Nachweise: [TASK-008](../../../docs/tasks/008-budget-cache.md).

P3-T3-Implementierungsnachweis: [TASK-009](../../../docs/tasks/009-auth-login.md), [ADR-018](../../../docs/adr/018-auth-sitzungen.md). Server-Auth/Session/Scope implementiert; Kontoanker gemäß angenommenem ADR-008 unverändert. Kein Frontendformular oder Sync/SSE-Anschluss durch diesen Task.

P3-T4 ergänzt ausschließlich die Browser-Anmeldung an die bestehenden Produkt-API-Routen; keine neuen EKD-Endpunkte oder Providerannahmen. Die Schlüssel-Anleitung verwendet den belegten App-Pfad ab 1.21.1. Echte App-Bilder bleiben ein Release-Nachweis. E2E nutzt `internal/provider/sim`, echte Auth/PostgreSQL und ausschließlich synthetische Schlüssel, keine Live-Aufrufe. [TASK-010](../../../docs/tasks/010-auth-oberflaeche.md), [ADR-011](../../../docs/adr/011-qr-und-auth-browserpruefung.md).

P4-T1 verbindet NOW über Auth, P3-T2-Cache und das gemeinsame Konto-Budget mit SSE/Refresh. Keine zusätzlichen EKD-Endpunkte oder Live-Aufrufe. Flusszuordnungen bleiben bei unbekannter Batterie-/Geräte-/Kanalbeweislage unavailable; FetchedAt ist Abrufzeit. [ADR-019](../../../docs/adr/019-live-sse-koordinator.md), [TASK-011](../../../docs/tasks/011-live-sse.md).

P4-T3 verwendet für Tagesenergie die bereits belegten nativen Wh-Timelines (`history/common/work`, bei nachgewiesenen Geräten zusätzlich `history/consumption/work`). Keine neuen Providerannahmen; keine Schätzung von „selbst genutzt“ oder Geräteinklusion. Abbildung und Grenzen: [ADR-021](../../../docs/adr/021-jetzt-native-tageswerte.md). Kein neuer EKD-Live-Test in diesem Task.

P5-T3 nutzt dieselben belegten History-Operationen für explizite day/week/month/year-Anfragen. Kein zusätzlicher NOW-/Totals-Abruf, keine Jahres-Tagesfanouts und keine neue Providerannahme. E09 und Zeitmittel des Füllstands bleiben ohne bestätigte Messgrenzen/Zeitsemantik unbekannt. Native Buckets werden an Nacht-/Tarifgrenzen nicht aufgeteilt. [ADR-024](../../../docs/adr/024-kpi-katalog-live-api.md), [TASK-017](../../../docs/tasks/017-kpi-katalog-api.md).

P7-T1 ergänzt ausschließlich die interne Consent-/Credential-/Messwertgrundlage gemäß [ADR-013](../../../docs/adr/013-sync-einwilligung.md). Keine neue Providerannahme, kein Live-Aufruf, keine Rohantwort-Persistenz. Das 60-Minuten-Ziel mit Überlappung ist App-Planung innerhalb ADR-009, keine belegte EKD-Aktualisierungsfrequenz oder Historiengarantie. Worker und aktuelle Scope-Prüfung vor Background-I/O folgen separat.


P7-T2-Implementierungsnachweis R05/D06/U38/U39/U62: [TASK-022](../../../docs/tasks/022-sync-importworker.md). River 0.51.2 im Server und `--worker-only`, Migration 7/River-Tabellen, native Tagesimporte mit Monatscursor, DB-Lease und atomarem Consent-/Watermark-Fencing. Gemeinsames niedrig priorisiertes Konto-Budget, Fehlerpausen, bestätigter Keywechsel, autorisierter Status und DB-/heute-Live-Datenquelle. Keine neue Pflichtvariable oder Oberfläche; S11/Fortschrittsdarstellung bleibt P7-T3. Review und G07 separat.


P7-T3-Implementierungsnachweis: [TASK-023](../../../docs/tasks/023-aufbewahren-oberflaeche.md), [ADR-029](../../../docs/adr/029-aufbewahren-oberflaeche.md). Kontogebundenes Angebot ab zweiter Anmeldung und 90-Tage-Ablehnung, S11 mit versionierten Angaben, Monatsfortschritt/Widerruf, Logout-Hinweis und bestätigter Keywechsel samt Ablaufband. Bedarfsgebundene Sync-Beobachtungen (O01@1, Kernel 3) und längere Batterie-Rückblicke. Keine Migration, Abhängigkeit oder neue Pflichtvariable; Review/G07 und externe 1.0.0-Blocker bleiben offen.
