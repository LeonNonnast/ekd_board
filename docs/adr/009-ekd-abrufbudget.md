# ADR-009: EKD-Abrufbudget

Status: **angenommen**, 30.11.2026, gemäß Orchestrator-Auftrag P2-T3. Dokumentiert die verbindliche Abrufstrategie; keine Budget-, Cache- oder Worker-Implementierung in dieser Änderung.

## Kontext

Die [unveränderte Spec 0.64.6](../../contracts/providers/ekd/customer-api.spec.yaml) beschreibt 60 Requests/h je Providerkonto, gezählt über die letzten vier Viertelstunden; das Fenster rückt alle 15 Minuten weiter. 429 hat `errorCode: rate_limit_exceeded`. Ein Retry-After-Header ist dort nicht dokumentiert. Im [übergebenen Live-Bericht](../../contracts/providers/ekd/contract.md) wurde kein 429 ausgelöst: „429 ohne Retry-After“ ist daher **keine Live-Tatsache**. ETag und 304 wurden beobachtet; deren Kontingentverbrauch ist unbekannt.

[ADR-008](008-kontoanker-anlagen-uuid.md) ersetzt die fehlende Provider-Kunden-ID durch den internen Kontoanker; alle zugehörigen Keys, Anlagen, Tabs und Jobs teilen dessen Budget. Der Provider kann weitergehende Zusammenhänge haben, die wir nicht erkennen (z. B. disjunkte Scopes getrennter Konten). Abrufe außerhalb dieser Anwendung sind nicht messbar. Die Reserve verhindert deshalb nicht jeden 429. [ADR-007](007-threat-model-auth.md) verlangt spätestens alle 15 Minuten eine frische Scope-Prüfung vor privater Datenfreigabe; auch diese Abrufe kosten Budget.

## Entscheidung

### Grenze und atomare Reservierung

Eigene Obergrenze **50 Requests je Kontoanker über vier UTC-15-Minuten-Buckets**, nicht je Anlage oder Key. Die übrigen **10/h** des dokumentierten Providerlimits bleiben Reserve für Login/Nutzeraktionen und externe Konkurrenz. Sie sind kein zusätzlich freigegebenes App-Budget: Auch ein Login oder manueller Refresh darf die eigene 50er-Grenze nicht überschreiten. Innerhalb der 50 haben diese Aktionen Vorrang; Backfill muss Platz lassen. Kein Nachholen ausgefallener Polls als Burst.

PostgreSQL-Zähler mit `UNIQUE(account_id, bucket_start_15m)` und nicht negativem `count`. Vor jedem Versand in einer kurzen Transaktion einen gemeinsamen Konto-Lock erwerben, aktuelle und drei vorherige Buckets summieren, den aktuellen Bucket gegebenenfalls mit Null anlegen und nur bei Summe < 50 atomar per `UPDATE … RETURNING` erhöhen. Ein bedingtes Update allein auf einem Bucket schützt die Fenstersumme nicht: Der Konto-Lock muss alle Bucket-Wechsel, Reservierungen und Nachbuchungen serialisieren. Bei mehreren betroffenen Kontoankern Locks sortiert erwerben und auf alle betroffenen Budgets anrechnen; keine Kontodaten dafür an den Client geben. Abgelaufene Buckets erst außerhalb des aktiven Fensters entfernen. Server und später separater Worker nutzen dieselbe Reservierung; DB-Ausfall verweigert Abrufe, kein RAM-Fallback für aufgelöste Konten.

Reservierung vor I/O, niemals eine DB-Transaktion während des HTTP-Aufrufs offen halten. Jeder Versuch zählt, auch Timeout, Fehler, Scope-/Metadatenabruf, Retry und **304**. Bei unklarer Auslieferung nicht erstatten. Zähler überstehen Neustarts; ein Prozessabsturz nach Reservierung verbraucht konservativ einen Platz. Budget-Metadaten enthalten keine Credentials oder Energiedaten und benötigen keinen Sync-Consent.

**Vor Kontoauflösung:** Zusätzlich zu ADR-007-IP-/Globallimits kurzlebiger In-Memory-Zähler pro Key-Fingerprint (HMAC mit zufälligem Prozessschlüssel, kein Keyhash als Identität, keine Persistenz/Logs). Ebenfalls höchstens 50 Versuche über vier Viertelstunden, TTL spätestens 60 Minuten nach letzter Nutzung, höchstens 10.000 Einträge; volle Tabelle verweigert neue Validierungen. Nur eine Serverreplik gemäß ADR-007; Neustart verliert diesen Vorauflösungszähler, daher kein Ersatz für das DB-Kontobudget. Nach erfolgreicher Auflösung alle bisher noch nicht angerechneten Validierungsabrufe atomar den passenden Kontobuckets zurechnen, bevor weitere Abrufe erlaubt werden. Parallele unbekannte Keys können das Kontolimit vor Auflösung bereits verbraucht haben; solche Nachbuchungen nicht verwerfen oder auf 50 kappen, sondern weitere Abrufe bis zur Freigabe sperren. Diese unvermeidbare Vorauflösungsgrenze ausdrücklich simulieren, keine strikte Provider-Garantie behaupten. Bei Neustart keine leere Kontotabelle als Beweis eines freien Providerbudgets behandeln; nach Verlust der Budgetdaten eine Stunde pausieren. Horizontale Skalierung benötigt zuerst einen gemeinsamen Vorauflösungs-Limiter.

### Priorität, Sichtbarkeit und Scope

Reihenfolge: **Login > sichtbares Live > angeforderter Verlauf > Aufbewahren-Backfill**. Erforderliche Scope-Prüfungen gehören zur jeweiligen Aktion und werden zuerst reserviert; Background-Sync muss seine eigene Berechtigung ebenfalls revalidieren. Ein abgelaufener Scope sperrt Datenfreigabe auch bei leerem Budget. Revalidierungen desselben Credentials zusammenfassen; fremde oder unterschiedlich berechtigte Credentials nicht durch ein fremdes Scope-Ergebnis autorisieren. Die Tabelle unten nimmt einen aktiven Key an; zusätzliche Keys können zusätzliche Scope-Requests benötigen und reduzieren das übrige Budget.

Live nur bei mindestens einem **sichtbaren** Abonnenten der Anlage, Richtwert **2 Minuten** (30/h je Anlage), keine Zusage zur Messfrequenz. Sichtbarkeit per Browser-Lifecycle melden; Verbindungsabbruch/abgelaufene Sichtbarkeits-Lease entfernt Nachfrage. Ohne sichtbare Nachfrage kein Live-Polling. Separat eingewilligter Sync ist davon unabhängig. Ein Koordinator je `(Konto, Anlage)` bündelt Tabs und berechtigte Keys. Ausgabe an jeden Empfänger nur mit eigener gültiger Sitzung, Kontinuität und S ∩ Konto-Anlagen; isoliertes LIVE hat eigenen Zugriffskontext, niemals gespeicherte Daten oder Einstellungen mitverteilen. Gleichzeitige manuelle Aktualisierungen bündeln, keine direkte Umgehung des Koordinators.

Bei Budgetknappheit Intervalle verlängern und Anlagen fair bedienen. Drei sichtbare Anlagen können nicht je 30/h erhalten; das Beispielszenario nutzt je **6 Minuten**, also zusammen 30/h. Priorisierter Verlauf kann dafür eine spätere Live-Aktualisierung erfordern. Kein Fehlerstil für planbare Verzögerungen; tatsächliche Abrufzeit und nächsten Versuch gemäß U20/U63 anzeigen. Verdeckte Tabs halten keine Nachfrage künstlich aktiv.

### LIVE-Verlauf und Endpunktwahl

Nur explizit angeforderte Zeiträume laden. RAM-Cache an Tenant, Sitzung/isolierten Zugriffskontext, aktuelle Berechtigung, Anlage, Endpunkt, Parameter und Zeitzone binden. Abgeschlossene Zeiträume höchstens bis Sitzungsende, laufender Tag **5 Minuten**; dies ist eine Cache-TTL, kein automatisches Pollingintervall. Unter Speicherdruck früher verwerfen. Bei Logout, Scope-Entzug oder Credential-Wechsel invalidieren; keine diskbasierten privaten Caches. Auch Cache-Treffer benötigen gültige Berechtigung. ETag im selben Cachekontext halten und bei erneutem Abruf `If-None-Match` senden; 304 nur mit vorhandenem zulässigem Body verwenden, konservativ als Abruf zählen. Keine stille Nutzung persistierter Sync-Historie im LIVE-Modus.

Ansicht und benötigte Auflösung bestimmen die minimale Endpunktmenge:

| Ansicht | Abrufe je Anlage bei leerem Cache | Grenze |
|---|---|---|
| Jahresübersicht | 1 × `history/common/work`, `period=year` | Monats-Buckets, keine Tagesdetails versprechen |
| Tagesenergie | 1 × `history/common/work`, `period=day`, `resolution=60m` | native Wh statt Leistungsintegration |
| Gerätewerte zum Tag | zusätzlich 1 × `history/consumption/work`, `period=day` | nur bei belegter Gerätefähigkeit und angeforderter Geräteansicht; 60m wurde live ignoriert, native Auflösung beibehalten |
| Batterieverlauf zum Tag | zusätzlich 1 × `history/stateOfCharge`, `period=day`, `resolution=15m` | nur bei belegter Batterie und angeforderter Detailansicht |

Fehlende/null Gerätefelder beweisen keine Abwesenheit; keine Gerätefähigkeit erfinden. Jahressummen brauchen nicht 365 Tagesabfragen. Für Tagesdetails eines ganzen Jahres reicht die Jahresantwort dagegen nicht. Keine zusätzlichen Metadatenabfragen je Poll ohne Bedarf.

### Fehler und Wartezeiten

- **429:** kontoübergreifend für dessen Keys/Jobs Versand pausieren bis zur nächsten UTC-Viertelstundengrenze plus zufälligem Jitter von 1–15 Sekunden. Falls gültiges Retry-After vorhanden, den späteren Zeitpunkt wählen. Persistierter `blocked_until` je Konto verhindert Umgehung durch Neustart/Worker. Eine Grenze garantiert keine Freigabe: nach Ablauf genau einen priorisierten Versuch zulassen, erneuter 429 setzt die Pause fort. Keine Retry-Schleife außerhalb des Budgets.
- **5xx/Netzfehler:** höchstens drei Wiederholungen mit exponentiellem Backoff 2/4/8 Sekunden und Jitter bis zur jeweiligen Wartezeit, gültiges Retry-After als Mindestpause. Timeout/Cancellation der Aktion beachten; jede Wiederholung neu reservieren. Danach bis zur nächsten angeforderten/geplanten Aktion warten; bei Live nicht für jeden Tab separat wiederholen. Keine pauschalen Retries von 4xx oder 501.
- **401/403:** betroffenen Sitzungszugriff sofort sperren, Caches verwerfen, Streams beenden; Sync für dieses Credential pausieren. Kein automatischer Keyersatz, keine Ersatz-Credentials aus Sync für den Browser. Fortsetzung nur nach ADR-007/008. Budgetknappheit kann diese Sicherheitsregeln nicht lockern.

### Budgettabelle und Backfill-Dauer

Planfälle pro aktivem Vier-Bucket-Fenster, **ein aktiver Key**, ein Login-/Nutzeraktionsbudget von zwei zusätzlichen Requests; die vier Scope-Requests kommen konservativ hinzu. Retries/weitere Aktionen müssen ungenutzte Plätze verwenden oder niedriger priorisierte Abrufe ersetzen. Alle Zeilen enthalten diese Kosten, nicht nur Datenendpunkte. Die nicht verplanten zehn Provider-Requests werden nie addiert.

| Szenario | Live | Tagesverlauf | Scope | Login/Nutzeraktion | Backfill | Summe/h | Frei bis 50 |
|---|---:|---:|---:|---:|---:|---:|---:|
| 1 Anlage live + Tagesdetails | 30 (2 min) | 12 (4 angeforderte Sätze × 3 Endpunkte) | 4 | 2 | 0 | **48** | 2 |
| 3 Anlagen live + Tagesdetails | 30 (je 10, 6 min) | 9 (je 1 Satz × 3 Endpunkte) | 4 | 2 | 0 | **45** | 5 |
| Backfill parallel zu 1 Anlage live | 30 | 3 (1 Satz) | 4 | 2 | 11 | **50** | 0 |
| Nur Backfill, 1 Anlage | 0 | 0 | 4 | 2 | 44 | **50** | 0 |

Backfill für **ein Kalenderjahr Tagesdetails**, eine Anlage mit belegtem Gerät und Batterie: `D × (1 common/work + 1 consumption/work + 1 stateOfCharge) = 3D`. Bei 365 Tagen **1.095 Requests**, bei 366 Tagen **1.098**. Ohne Geräte-/Batteriereihe entsprechend `D × (1 + g + b)`, g/b jeweils 0 oder 1. Mehrere Anlagen addieren ihre Bedarfe, teilen aber dasselbe Restbudget. Bereits importierte Intervalle abziehen; keine Doppelzählung durch Wiederaufnahme.

Bei 44 Backfill-Requests/h: `1095/44 = 24,89 h`, `1098/44 = 24,95 h`, also jeweils **25 belegte Stundenfenster**. Parallel zum obigen Live-Fall bei 11/h: `1095/11 = 99,55 h`, `1098/11 = 99,82 h`, also **100 Stundenfenster**. Drei vergleichbare Anlagen benötigen 3.285 bzw. 3.294 Requests, ohne Live rechnerisch 74,66 bzw. 74,86 h (75 Fenster). Reine Jahresübersicht: nur ein Datenrequest je Anlage, kein gleichwertiger Tagesimport.

Das sind Planrechnungen bei konstant verfügbarem Restbudget, keine Abschlussgarantien und kein Beleg für ein Jahr Provider-Retention. Fensterlage, Login/Scopes mehrerer Keys, Fehler, weitere Ansichten, Importüberlappungen und externe EKD-Nutzung ändern die Dauer. U38 zeigt eine laufend angepasste ungefähre Dauer aus verbleibenden Requests und verfügbarer Rate; bei Pause keine falsche endliche Restzeit. Consent muss Umfang und Laufzeit vorab verständlich benennen; Frequenz/Retention entscheidet ADR-013, dieses ADR erteilt keinen Consent.

## Alternativen

- 60/h vollständig verplanen: lässt keinen Abstand für unbekannte Konkurrenz/Providerzählung.
- Pro Key/Tab/Anlage limitieren: überschreitet bei gemeinsamer Provideridentität das Kontolimit.
- Nur RAM-Zähler: Neustart und separater Worker vervielfachen Budget; nur vor Kontoauflösung zulässig.
- Redis: zusätzliche Infrastruktur entgegen V1; PostgreSQL wird ohnehin für Konten und Jobs benötigt.
- Starres Zwei-Minuten-Polling für alle Anlagen oder automatisches Neuladen aller Tagesdetails alle fünf Minuten: passt nicht in 50/h.
- 304 als kostenlos behandeln, Provider-Key-Präfix als Budgetidentität oder nur Jahressummen als Tageshistorie speichern: jeweils unbelegt bzw. fachlich falsch.

## Konsequenzen und Nachweise

Mehrere Anlagen und zusätzliche Keys verlangsamen Aktualisierung/Backfill. Fehlende Kontinuität entsperrt durch gemeinsame Budgetkoordination keine Altdaten. Cacheverlust erhöht Bedarf, aber nie das zulässige Budget. Keine neue Bibliothek, keine Migration, keine Änderung an Provider-Spec oder Laufzeitcode.

P3-T2 muss Vier-Bucket-Grenzen, atomare Konkurrenz, Neustart/Worker, Vorauflösung/Nachbuchung, Prioritäten/Retry-Kosten, mehrere Tabs/Keys/Anlagen, Cache-/Scope-Isolation, Sichtbarkeitsverlust und 429 ohne/mit Retry-After simulieren. P7 ergänzt Importfortschritt/Consent/Fencing. Hier nur Dokumentprüfung und Budgetrechnung gemäß [TASK-005](../tasks/005-kontoanker-abrufbudget.md); kein Provideraufruf. Externe 1.0.0-Blocker bleiben Nutzungsbedingungen und UUID-Verhalten bei Eigentümerwechsel.

## Implementierungsvermerk 30.11.2026

P3-T2 setzt Reservierung, Vorauflösungszähler, Nachbuchung, persistente 429-Sperre und RAM-Cache gemäß [ADR-017](017-budget-und-ram-cache.md) um. Dort sind Row-Lock/Upsert statt Advisory-Lock, Prioritätsreserven und Pool-/Cache-Grenzen konkretisiert. Lokale Nachweise: [TASK-008](../tasks/008-budget-cache.md). Auth-, Nachfrage-, SSE- und Worker-Anschluss bleiben Folgetasks; die obigen Aussagen zu fehlender Implementierung beziehen sich auf den ursprünglichen P2-Dokumentationsstand.

P4-T1 verbindet die Nachfragekoordination gemäß [ADR-019](019-live-sse-koordinator.md): ein Poller je Konto/Anlage, zwei Minuten mal aktive Anlagenzahl, Wartezeit bei Budgetpause und gebündelter manueller Refresh. Browser-Sichtbarkeitsanbindung erfolgt im Dashboardtask; der SSE-Contract verlangt Schließen verdeckter Ansichten.
