# TASK-005: Kontoanker und EKD-Abrufbudget (P2-T3)

Status: Dokumentation abgeschlossen und lokal geprüft, **Orchestrator-Review ausstehend**, 30.11.2026. Reine Doku; kein Commit, Push, Deployment, EKD-Zugriff oder Zugriff auf das raw-Verzeichnis der Übergabe.

## Umfang und Entscheidungen

- [ADR-008](../adr/008-kontoanker-anlagen-uuid.md): Nutzerentscheidung (b)+(c) bleibt angenommen. Eindeutiger Anlagenanker, sortierte transaktionale Advisory-Locks, kein Auto-Merge, Scope-Schnittmenge und Audit-/Konflikttext präzisiert. Unbekannter Key mit gleicher UUID erhält ohne bestätigten Wechsel aus einer autorisierten Sitzung keine gespeicherten Kontodaten; Umsetzung des Credential-Verifiers folgt ADR-007.
- [ADR-009](../adr/009-ekd-abrufbudget.md): angenommen. Gemeinsame 50/h-Grenze, PostgreSQL-Buckets/atomare Reservierung, Vorauflösungs-Limiter samt Grenzen, Prioritäten, sichtbares Live, Cache-/Endpunktregeln, Fehlerpausen und Backfill-Rechnung dokumentiert.
- AGENTS.md, TRD-001 R04/R05, TRD-004 U20/U38/U62/U63/§8–10, Providervertrag, README und CHANGELOG abgeglichen. Keine Laufzeit-, Schema-, Dependency- oder UI-Änderung.

Evidenzkorrekturen gegenüber dem ursprünglichen Brief: Belegt ist 404 für eine unbekannte UUID, kein Test einer bekannten fremden Anlage. 429 wurde nicht ausgelöst; fehlendes Retry-After bei 429 bleibt unbekannt. Die Kunden-ID ist durch die angenommene ADR-008 ersetzt, kein offener Nutzerentscheid oder eigener Implementierungsblocker. Die zehn Requests Abstand zum Providerlimit sind Reserve, kein Aufschlag auf die eigene 50er-Grenze.

## Budget nachgerechnet

Annahme: ein aktiver Key, vier zusätzliche Scope-Requests/h, zwei Requests für Login/Nutzeraktionen. Zusätzliche Keys, Retries oder Aktionen verbrauchen freie Plätze oder verdrängen niedrigere Prioritäten.

| Szenario | Rechnung (Live + Verlauf + Scope + Login/Aktion + Backfill) | Summe/h | Grenze |
|---|---|---:|---:|
| Eine Anlage live + Tagesdetails | 30 + 12 + 4 + 2 + 0 | 48 | ≤ 50 |
| Drei Anlagen live + Tagesdetails | 30 + 9 + 4 + 2 + 0 | 45 | ≤ 50 |
| Backfill parallel zu Live | 30 + 3 + 4 + 2 + 11 | 50 | ≤ 50 |
| Nur Backfill | 0 + 0 + 4 + 2 + 44 | 50 | ≤ 50 |

Ein Jahr Tagesdetails mit belegtem Gerät und Batterie: 365 × 3 = 1.095, Schaltjahr 366 × 3 = 1.098 Requests. Ohne Live: 1.095/44 = 24,89 h bzw. 1.098/44 = 24,95 h → 25 belegte Stundenfenster. Mit Live: 1.095/11 = 99,55 h bzw. 1.098/11 = 99,82 h → 100 Fenster. Drei Anlagen ohne Live: 3.285/44 = 74,66 h bzw. 3.294/44 = 74,86 h → 75 Fenster. Näherungswerte unter den ADR-Annahmen, keine Zusage über Retention oder Abschlusszeit.

Die vier Budgetzeilen wurden mit Python aus der ADR-Tabelle gelesen: Summe der fünf Kostenfelder = deklarierte Summe ≤ 50 und Rest = 50 − Summe, alle Assertions bestanden. Reproduzierbar ab Repositorywurzel:

```sh
python3 - <<'PY'
from pathlib import Path
import re
prefixes = ('| 1 Anlage live', '| 3 Anlagen live', '| Backfill parallel', '| Nur Backfill')
rows = [r for r in Path('docs/adr/009-ekd-abrufbudget.md').read_text().splitlines() if r.startswith(prefixes)]
assert len(rows) == 4
for row in rows:
    fields = [c.strip() for c in row.strip('|').split('|')]
    costs = [int(re.match(r'\d+', c).group()) for c in fields[1:6]]
    total = int(fields[6].replace('*', ''))
    assert sum(costs) == total <= 50
    assert int(fields[7]) == 50 - total
    print(fields[0], costs, total)
PY
```

## Ausgeführte Gates

Go 1.27.4 gemäß go.mod. Der erste erfolgreiche Lauf verwendete System-Node 22.22.1 und meldete Engine-Warnungen. Deshalb Web-Gates und Gesamtbuild anschließend mit der bereits vorhandenen gepinnten Node-Version 24.22.3 (`PATH=/tmp/node-v24.22.3-linux-x64/bin:$PATH`) erneut ausgeführt; keine Toolchain-/Dependency-Datei verändert.

| Befehl | Ergebnis |
|---|---|
| `make format-check lint vet test web-check` | Exit 0; Go-Lint 0 Befunde, Vet/Race-Tests bestanden; Web-Typprüfung/Lint/5 Unit-Tests/Build bestanden. Erster Web-Lauf mit Engine-Warnungen wie oben. |
| `make web-check build` mit Node 24.22.3 | Exit 0; npm ci, Typprüfung, Lint, 5 Unit-Tests, Vue-Build und eingebettetes Go-Binary bestanden; npm audit: 0 Schwachstellen. |
| Python-Budgetrechnung oben | Bestanden; alle vier Szenarien ≤ 50/h, Summen und Rest stimmen. Backfill-Divisionen separat mit Python nachgerechnet. |
| Lokale Links in geänderten Markdown-Dateien | Ziele vorhanden. |
| `git diff --check` | Exit 0. |
| `make postgres-test` | Nicht betroffen/nicht ausgeführt: keine DB-/Migrationsänderung. Go-Tests ohne TEST_DATABASE_URL sind kein PostgreSQL-Nachweis. |
| `cd web && npm run test:e2e` / Geräte-Screenshots | Nicht betroffen/nicht ausgeführt: keine UI-/Seitenänderung. Die geänderten Texte sind Anforderungen für spätere Implementierung. |

Lokale Logs der Befehlsläufe: `/tmp/ekd-p2-t3-gates.log`, `/tmp/ekd-p2-t3-build.log` (nicht versioniert). Kein erfolgreicher GitHub-CI-Lauf oder Deployment wird daraus abgeleitet.

## Offene Punkte und Übergabe

Vor öffentlichem 1.0.0 extern blockierend: EKD-Nutzungsbedingungen/Drittanbieter-Erlaubnis und EKD-Antwort zur Anlagen-UUID bei Eigentümerwechsel. Kein weiterer Nutzerentscheid offen. Technisch ungeklärt bleiben insbesondere 304-Kontingent, 429-Header und Scope-/Mehranlagenverhalten; konservative Regeln stehen in ADR-008/009.

Orchestrator prüft die Dokumententscheidung und committet. P3 implementiert Kontoauflösung, Kontinuität und Budget samt negativen Tenant-/Konkurrenz-/Neustarttests. P7 implementiert Consent, Backfill-Fortschritt und Fencing; Einwilligungsfrequenz/Retention folgen in ADR-013. Diese Laufzeitnachweise sind hier nicht erbracht. G07 und übrige technische Abnahmen bleiben vor Veröffentlichung verpflichtend.
