# ADR-012: Begrenzte CEL-Ausdrücke für versionierte Kennzahlen

Status: entschieden im Auftrag P5-T1, 30.11.2026; Orchestrator-/KPI-Review ausstehend. Engine, Migration und CLI folgen in P5-T2, Katalog/API in P5-T3. Keine Produktfunktion wird durch dieses ADR freigeschaltet.

Grundlagen: [TRD-001 R02/R03](../trd/001-v1.md), [TRD-004 U02/U05/U31/U51 und §9](../trd/004-ux.md), [ADR-006](006-ux-laien-zuerst.md), [EKD-Vertrag](../../contracts/providers/ekd/contract.md), [ADR-021](021-jetzt-native-tageswerte.md). Strukturvertrag: [JSON-Schema](../../contracts/kpi/definition.schema.json), [Beispiele und Validierungsgrenzen](../../contracts/kpi/README.md), [Spike und Messwerte](../tasks/015-kpi-dsl-spike.md).

## Kontext

Die Oberfläche braucht Summen, Anteile und beobachtete Füllstandsgrenzen mit verständlichen Erklärungen. Weitere Definitionen müssen ohne Go-Build importierbar sein. Eine beliebige Skriptsprache wäre dafür unnötig. Weder CEL noch Expr liefert von sich aus Energieintervalle, physikalische Einheiten, gemeinsame Coverage oder Herkunftsnachweise. Diese Fachsemantik bleibt ein kleiner, deterministischer Go-Funktionskern ohne HTTP-/DB-/Provider-Abhängigkeit.

## Optionen und Bewertung

| Kriterium | (a) cel-go 0.31.0 | (b) expr-lang/expr 1.17.8 | (c) eigener kleiner Parser |
|---|---|---|---|
| Sicherheit | geprüfter AST, statische Typen, CEL-Kostenlimit; eigene Funktionen zusätzlich begrenzen | statischer Compiler, AST-/Builtin-Begrenzung; eigene Funktionen und VM-Arbeit zusätzlich begrenzen | vollständige Kontrolle, aber Lexer/Parser/Fehlerpfade selbst absichern |
| Einheiten | zusätzlicher Dimensionspass und geprüfte Funktionssignaturen nötig | ebenfalls zusätzlicher Dimensionspass nötig | direkt ausdrückbar, gesamte Typinferenz selbst bauen |
| Fehler | Quellposition und Typfehler vorhanden; fachliche Codes ergänzen | Quellposition und Typfehler vorhanden; fachliche Codes ergänzen | alle Quellpositionen/Diagnosen selbst bauen |
| Größe | Spike: 8 externe tatsächlich kompilierte Module, 173 Pakete inkl. Standardbibliothek | Moduldatei ohne weitere require-Einträge; deutlich kleinerer Ausgangsgraph | keine Parser-Abhängigkeit, dafür eigener Wartungsumfang |
| Lizenz | Apache-2.0 mit BSD-3-Clause für übernommene proto.Equal-Logik; transitiver Graph siehe Nachweis | MIT | eigener proprietärer Code; keine Fremdparser-Lizenz |
| Testbarkeit | getrenntes Compile/Program, checked AST und Kosteninstrumentierung | getrenntes Compile/Run, AST und Bytecode | sämtliche Parser-/Typ-/Evaluatortests selbst bereitstellen |
| Bewertung | gewählt: Kostenkontrolle und überprüfbarer AST rechtfertigen den größeren Graph | tragfähige Alternative bei höherem Gewicht auf Abhängigkeitsgröße | verworfen: zusätzlicher Parser trägt nichts zur Energie-Fachlogik bei |

Die Bibliothekseigenschaften wurden anhand der gepinnten Quellen geprüft: [CEL README](https://github.com/cel-expr/cel-go/blob/v0.31.0/README.md), [CEL Optionen](https://github.com/cel-expr/cel-go/blob/v0.31.0/cel/options.go), [Expr Optionen](https://github.com/expr-lang/expr/blob/v1.17.8/expr.go). Es wurde nur CEL ausgeführt; die Tabelle behauptet keinen vergleichenden Laufzeitbenchmark.

## Entscheidung und Versionen

DSL `cel-kpi/v1`, Definitionsschema `schemaVersion: 1`, fachliche Definitionen mit monoton steigender positiver Ganzzahl `version`. Gewählt wird **github.com/google/cel-go v0.31.0**, Apache-2.0 mit BSD-3-Clause-Hinweis für common/types/pb/equal.go ([Lizenz](https://github.com/cel-expr/cel-go/blob/v0.31.0/LICENSE)). Diese konkret gemessene Version verwendet den alten Modulpfad; ein Pfad-/Versionswechsel erfordert einen neuen Abhängigkeitsnachweis. Keine Behauptung, dies sei die neueste Version. YAML-Decoder für P5-T2: **go.yaml.in/yaml/v3 v3.0.4**, MIT/Apache-2.0 gemäß mitgelieferter Lizenz; er liegt bereits im Spike-Graph und unterstützt strikte Feldprüfung. Keine Alias-/Tag-Funktionalität wird benötigt. YAML ist nur eine Transportdarstellung des JSON-Schemas.

Produkt-go.mod/go.sum bleiben hier unverändert. P5-T2 übernimmt die Pins, aktualisiert Notices und prüft den dann tatsächlich aufgelösten Gesamtgraph inklusive bestehender höherer Versionen. Das ist keine Freigabe ungeprüfter transitiver Upgrades. Ein JSON-Schema-Validator ist mit diesem ADR noch nicht als Laufzeitbibliothek ausgewählt; Auswahl/Pin/Lizenz gehören vor dessen Einbau in P5-T2 in einen Entscheidungsnachtrag.

### Import- und Compile-Pipeline

1. UTF-8/YAML genau eines Dokuments lesen, maximal 64 KiB je Definition, 256 Definitionen/8 MiB je Import. Duplicate Keys, Aliase, Anker, explizite Tags, Merge-Keys, unbekannte Felder und nichtendliche Zahlen ablehnen. Schema ohne Remote-Referenzen prüfen. Keine Dateien/URLs aus YAML nachladen.
2. Metadaten/DE+EN/Einheiten, eindeutige Input-/Dependency-Aliase, Vektor-Inputs und Schwellen semantisch prüfen. `nightStart != nightEnd`, leer < voll. Zeitstempel kalendergültig, start < end, IANA-Zone vorhanden. Eingangs- und erwartete Ergebnisformen müssen zur Definition passen.
3. CEL-Umgebung nur aus deklarierten Eingängen, gepinnten KPI-Abhängigkeiten und diesem Funktionskern erzeugen. `ClearMacros()`: keine Comprehensions, map/filter, Listenproduktion oder Rekursion. Kein Zugriff auf Go-Objekte, Methoden, Reflection, Umgebungsvariablen, Dateien, Netzwerk, Zufall, Uhr oder dynamische Ausdrucksauswertung. Keine `dyn`-Inputs. Zeit kommt ausschließlich aus dem Auswertungskontext. Verbotene AST-Knoten/Funktionen auch dann ablehnen, wenn CEL sie allgemein versteht.
4. CEL-Typprüfung und separater Dimensionspass auf dem checked AST. Fehler enthalten Definition/Version, Feld und Quellposition sowie stabilen Code, z. B. `unit_mismatch`, `unknown_reference`, `cycle`, `resource_limit`. Keine privaten Eingangswerte in Diagnosen. Der Spike belegt, dass `sumEnergy(soc)` ohne diesen Pass trotz CEL-Zahlentyp kompilieren würde.
5. Abhängigkeitsgraph aus expliziten Referenzen aufbauen; unbekannte ID/Version/Hash, doppelte Aliase und Zyklen ablehnen. Topologisch prüfen/kompilieren, transitive Artefakte vor Aktivierung vollständig erzeugen. Keine Referenz auf „latest“ oder implizit aktive Versionen. Jeder Testvektor muss innerhalb seiner Toleranz stimmen. `confirmedAssumptions` gilt nur im synthetischen Vektor und muss auf deklarierte Annahmencodes verweisen; Produktionsnachweise stammen ausschließlich aus dem serverseitigen Evidenzkontext. Grenzfälle als zusätzliche Engine-Tests sind verpflichtend, auch wenn ein YAML sie nicht enthält.

### Typen und Funktionskern

Es gibt `Series<power,W>`, `Series<energy,Wh>`, `Series<percent,%>` sowie dimensionsgebundene Skalare und `Range<T>`. Eingangskanäle sind ein normalisierter interner Kanal, kein EKD-Pfad. Produktionsbindungen sollen Reihen als unveränderliche typisierte Handles kapseln; im Spike waren es `list<double>` plus Dimensionspass. Keine KPI-spezifischen Switches. Der Funktionskern arbeitet nach Typ/Einheit, Definitionen nach Daten.

| Ausdruck/Funktion | Signatur und Semantik |
|---|---|
| `sumEnergy(s)` | energy/Wh-Reihe → Wh, ausschließlich gültige gemeinsam abgedeckte ganze Intervalle |
| `toKWh(e)` | Wh → kWh, explizite Division durch 1000 |
| `ratioPercent(n,d)` | gleiche Dimension/Einheit → %, 100 × aggregierter Zähler / aggregierter Nenner; d=0 → unavailable/null |
| `extrema(s)` | Prozentreihe → Range<%> mit min/max; beobachtete gemeldete Werte, keine Zwischenwerte erfinden |
| `+`, `-`, Vergleich, `&&`, `||`, `!`, `?:` | gleiche Dimension bei Addition/Vergleich und beiden Auswahlzweigen; Logik nur bool; Skalarfaktor dimensionslos |
| `*`, `/` | geprüfte Dimensionsexponenten; keine implizite Prozent-/Wh-/kWh-Mischung; Division durch 0 → unavailable |
| `integrate(s, method, maxGapSeconds)` | W-Reihe → Wh, Methode/Gap als geprüfte Literale identisch zur Input-Policy; kein Default |
| `timeMean(s)`, `peak(s)`, `duration(mask)` | zeitgewichteter Mittelwert, beobachtete Spitze bzw. gültige Dauer in h |
| `window(s,start,end)`, `localWindow(s,startTime,endTime)` | explizite UTC-Grenzen bzw. lokales Uhrzeitfenster innerhalb des Kontexts; kein implizites Heute |
| `align(a,b)`, `where(s,mask)` | gemeinsame ganze Intervalle und gültige Maskenzeiten; keine Hochrechnung |
| `hysteresis(s,on,off,minDurationSeconds)`, `cycles(mask)` | linearer Zustandsautomat, reset an Lücken; zusammenhängende beobachtete Läufe, keine Batteriegesundheitsaussage |
| `tariffCost(energy,tariffs)` | native Wh × explizit zeitgültiger Dezimalpreis; exakte Dezimal-/skalierte Integerrechnung, keine CEL-double-Geldrechnung |
| Dependency-Alias `kpi_<name>` | deklarierte ID/Version/Hash, identischer Zeitraum/Datenstand/Schwellenkontext; Qualität und Coverage fortpflanzen |

Nur die ersten vier Funktionen wurden gespikt. Die übrigen Signaturen sind der begrenzte Ausbauvertrag für P5-T2/T3. Fehlende Funktionen werden beim Import abgelehnt; kein unsicherer Fallback. Typisierung und AST-Whitelist werden für jede Erweiterung mit Positiv-/Negativvektoren ergänzt. Tariflisten stammen aus expliziten Auswertungsinputs, nicht aus einem DB-Zugriff innerhalb einer Formel. EUR-Ergebnisse werden im Definitionsvertrag als exakte Dezimalstrings erwartet; keine binären Fließkomma-Testwerte für Geld. Tarif-Testdaten und weitere fachliche Inputtypen werden vor dem Geld-Katalogimport durch einen versionierten Schema-Nachtrag ergänzt.

### Ressourcen

Harte Obergrenzen pro Definition: Formel 4096 Zeichen, 256 AST-Knoten, AST-Tiefe 32, 16 Kanalinputs, 32 direkte Dependencies, transitive DAG-Tiefe 16 und 128 verschiedene Knoten. Pro Auswertung insgesamt maximal 1.000.000 eingelesene Intervalle und 100.000 je Kanal (auch Schaltjahre und feinere Native-Auflösung; 35.040 ist nur das Benchmarkprofil), maximal 64 MiB neue Arbeitsdaten und 5.000.000 abgerechnete Arbeitseinheiten über den gesamten DAG. Jede betrachtete Intervallzelle und erzeugte Zelle zählt, auch innerhalb eigener Funktionen und wiederholter Durchläufe. Vor Allokation/Materialisierung reservieren; kein kartesisches Produkt. Größere Anfragen ablehnen oder außerhalb der Engine in explizite reproduzierbare Teilfenster zerlegen; Quoten anschließend aus Zählern/Nennern aggregieren.

CEL `CostLimit(1_000_000)` zusätzlich je Programm. CEL zählt eigene Funktionsschleifen nicht automatisch vollständig: Bindings belasten das gemeinsame Arbeitsbudget und prüfen context mindestens alle 256 Punkte. Aufrufende Dienste setzen ein früheres Deadline-Limit fort; Engine spätestens 2 s je Bundle, Compile/Validierung spätestens 5 s je Definition. Die Parameter sind Schutzgrenzen, keine zugesagten Antwortzeiten. Kompilierte Programme/typisierte Serien dürfen keine mutable globale Zustände enthalten. Begrenzter Cache nach Definition+Hash+DSL-Version, höchstens 256 Programme/32 MiB; private Ergebnis-Caches nur tenant-/scopegebunden nach bisherigen Regeln. Der Spike misst diese Produktionsgrenzen nicht.

### Zeitreihen, Qualität und Reproduzierbarkeit

Alle Intervalle `[start,end)` in UTC; Zeitraum, IANA-Zone und `dataAsOf` explizite Pflichtinputs. Europe/Berlin ist konfigurierter Anlagenstandard, keine von EKD gelieferte Tatsache. Lokale Tages-/Wochen-/Monats-/Jahresgrenzen kalenderbasiert in UTC umrechnen: 23/25 Stunden zählen tatsächlich, nicht als 24. Nachtfenster 22–06 über Mitternacht gehört zum lokalen Startdatum; Übergangsstunden nach tatsächlicher Dauer zählen. Kein astronomischer Sonnenuntergang aus einem Uhrzeitfenster ableiten.

Native Wh-Intervalle vor W-Integration. Energie eines teilweise geschnittenen Provider-Buckets darf nicht proportional verteilt werden. Für gemeinsame Summen/Quoten nur zusammenpassende vollständige Intervalle verwenden; feinere vollständig enthaltene Intervalle dürfen zu einer gröberen gemeinsamen Grenze aggregiert werden. Nicht auflösbare Schnitte sind Lücken. Power-Integration verlangt `step_left` oder `trapezoid` und explizites maxGap, überschreitet keine Lücke/Resets. 1000 W über 30 min ergeben 500 Wh = 0,5 kWh. Punktmessung wird nicht unbegrenzt gehalten. Prozent-Intervallwerte bleiben beobachtete Providerwerte; Zeitgewichtung/Halten nur bei explizit bestätigter Intervallsemantik. Summen aus house + Geräten sind ohne Inklusionsnachweis verboten; `total_load` allein ist kein Geräte-Summierungsauftrag.

Coverage = Dauer der Schnittmenge gültiger benötigter Intervalle / Dauer des angefragten Intervalls. Ein einzelner fehlender notwendiger Input reduziert alle gemeinsam berechneten Summen. Keine Mittelwerte von Tagesquoten; E09 aus neu aggregierten gemeinsamen Zählern/Nennern, nur bei bestätigter gleicher Messgrenze und behandelter Netzladung. Anteile außerhalb 0–100 werden ohne belegte andere Semantik invalid, nicht geklemmt.

- `complete`: volle gültige Dauer, alle Voraussetzungen erfüllt, keine Schätzung.
- `partial`: positive gemeinsame Dauer, mindestens `quality.minCoverage` (Standard 0,95), aber weniger als volle Dauer oder explizit integrierte/geschätzte Werte. Summe ist beobachtete Untergrenze bei nichtnegativen Energiekanälen; Quoten und Extrema sind Teilbeobachtungen und werden nicht als „mindestens“ bezeichnet.
- `unavailable`: keine gemeinsame gültige Dauer, unter Mindest-Coverage, Nullnenner oder nicht bestätigte Voraussetzung; value=null, Coverage der vorhandenen gültigen Dauer bleibt sichtbar.
- `invalid`: widersprüchliche Intervalle, Überlappungen, unmögliche Werte (z. B. SoC außerhalb 0–100), nichtendliches Ergebnis oder verletzte Bilanz. value=null; weder Reparatur noch stilles Auslassen. Ungültige Definitionen erreichen die Laufzeit nicht.

Null-Werte erzeugen Lücken; bekannte gemessene Null bleibt gültig. Identische Duplikate sind vor der Engine idempotent zu deduplizieren, widersprüchliche Duplikate invalid. Kein Zählerdelta über Reset. Datenstand, Zeitraum, Zeitzone, Definitionsversion/Hash, DSL-/Funktionskernversion, aufgelöste Dependency-Hashes und wirksame Schwellen samt Konfigurationsversion stehen im Ergebnis/Export. Reproduzierbarkeit benötigt denselben Input-Snapshot; LIVE persistiert deswegen keine Messwerte. Fehlende Snapshotaufbewahrung ist keine Erlaubnis zur verdeckten Speicherung.

### YAML, Erklärung und U31

Das Schema erzwingt `id`, `version`, `name`, `description`, `explain.{was,wie,vollstaendigkeit}` jeweils DE/EN, Kanal/kind/Einheit, Formel, Ergebnisform/-einheit, Qualitätsregeln, Annahmen, Schwellen und Testvektoren. Einheiten sind endlich aufgelistet. Standardwerte müssen im Dokument stehen; JSON-Schema `default` befüllt nichts. Aktivierung prüft Glossar und sichtbare Verbotswörter zusätzlich. Keine HTML-/Markdown-Ausführung. Frontend bekommt lokalisierte Erklärungen und Backend-Ergebnisse, keine auszuwertende Formel. Laufzeit ergänzt Zeitraum, Zeitzone, Datenstand, Version und tatsächliche Lücken in U51; Presets ändern keine Rechnung.

Standard voll ≥95 %, leer ≤5 %: Produktkonvention für Beobachtungen nahe den Anzeigegrenzen, keine technische Ladegrenze oder Gesundheitsdiagnose. Nacht 22:00–06:00: verständliches festes lokales Beobachtungsfenster, kein Sonnenstand. Standard-Coverage 95 % erlaubt ausgewiesene kleine Lücken, keine Hochrechnung; strengere Definitionen dürfen 100 % fordern. Änderungen nur unter Erweitert, leer < voll und gültiges ungleiches Zeitfenster; pro Anlage versioniert und im Ergebnis festgehalten. Wirkliche Semantikänderungen/Formeln/Defaults erhöhen die Definitionsversion; persönliche Overrides ändern die separat gepinnte Konfigurationsversion.

### Registry, CLI und atomare Aktivierung

P5-T2 implementiert `kpi_definition(id, version, hash, yaml, status, activated_at)` mit PK(id,version), unveränderlichen Bytes/Hash je Version. Hash ist SHA-256 der exakten gespeicherten UTF-8-YAML-Bytes; Formatänderung braucht deshalb ebenfalls neue Version. `status` in der DB: imported/disabled/active/inactive. YAML erlaubt nur candidate/disabled und kann sich nicht selbst aktiv setzen. Zusätzlich versionierte Registry-Generationen mit vollständigem ID→Version/Hash-Manifest und Aktivierungs-/Rollback-Audit; sie halten die Aktivierungshistorie getrennt von `activated_at`. Keine Migration in diesem Task.

- `server kpi import <dir> [--dry-run]`: deterministische Dateiliste, alle Struktur-/Typ-/Einheiten-/DAG-/Vektortests vor Transaktion; importiert nur Definitionen, aktiviert nichts. Identische Bytes idempotent; anderer Inhalt bei gleicher ID/Version ist Konflikt. disabled bleibt gesperrt.
- `server kpi activate <id>@<version>`: vollständiges abhängiges Manifest vorbereiten und prüfen. Transaktion mit Registry-Lock, Vergleich der gelesenen Generation und atomarem Austausch des aktiven Manifests; keine teilweise aktive Abhängigkeitsmenge. YAML-disabled und fehlende fachliche Evidenz verhindern Freigabe. Bereits laufende Auswertung pinnt die bisherige Generation bis zum Ende.
- `server kpi rollback <id>`: vorheriges erfolgreiches vollständiges Manifest wiederherstellen, unter denselben Validierungen/Locks. Wenn die Änderung andere IDs betrifft, diese im CLI-Plan ausweisen und zusammen zurücksetzen; keine Mischung mit neueren Abhängigkeiten. Keine gültige Vorgängergeneration → Fehler ohne Mutation.
- `server kpi list`: IDs/Versionen/Hash/Status/Generation anzeigen, keine Kundendaten. Nur autorisierter Server-/Shell-Zugang; kein öffentlicher Editor, Web-Admin oder HTTP-Import. Fehler verlassen die DB unverändert.

Jeder Serverprozess liest vor neuem Bundle die aktive DB-Generation und kompiliert/cachet das vollständige Manifest vor dessen Nutzung. Keine allein prozesslokale Aktivierungsnachricht als Wahrheit. Bei fehlgeschlagenem Laden keine Mischung/kein stiller Fallback auf andere Version; Anfrage unavailable. So wirken neue Definitionen ohne Go-Build und ein Rollback ist pro Bundle konsistent. Die ausführbare Engine bleibt versionsgebunden; neue native Funktionen brauchen weiterhin Go-Review/Build.

### Bilanzbestätigung und gesperrte Herkunftskennzahlen

E10 bedeutet laut TRD-001 die Quote `(PV − Export) / PV × 100`, keine Energiemenge. Selbst genutzte Energie für Geld ist eine eigene Definition; Quote × Tarif wäre dimensionsfalsch. E10, Ersparnis und „gelohnt“ werden in P5-T3 mit YAML-/DB-status disabled geliefert. Diese Entscheidung erteilt keine pauschale Freigabe.

Notwendige numerische Evidenz je Anlage und Adapter-/Messsemantikversion: **7 aufeinanderfolgende vollständige lokale Tage**, alle sechs nativen Kanäle gemeinsam 100 % gültig; weder integrierte Werte noch offene Tages-Buckets. `generation + gridDraw + batteryDraw ≈ consumption + gridFeed + batteryFeed`: Tagesresiduum ≤ max(100 Wh, 2 % des größeren Bilanzschenkels) und je gemeinsamer nativer Zelle ≤ max(10 Wh, 2 %). Fehlender Tag startet die Folge neu. Schwellen sind konservative Produkt-Plausibilität, keine bestätigte EKD-Messgenauigkeit. Geänderte Quelle/Messgrenze oder spätere Verletzung entzieht die Evidenz; keine Werte „passend“ korrigieren.

**Diese Gleichung reicht allein nicht aus.** Sie beweist weder Solarherkunft der Batterie noch Verluste, SOC-Überträge über Zeitraumgrenzen oder Geräteinklusion. Zusätzlich braucht es dokumentierte Provider-/Contract-Evidenz zur Messgrenze, zur Netzladung/Batterieherkunft, zum Export aus Batterien und zu periodischen Speicheränderungen. Ohne diese Herkunftszuordnung bleibt PV−Export nur „nicht eingespeist“, darf also nicht als im Haushalt genutzter Solarstrom oder vermiedene Bezugskosten erscheinen. Nach Review neue candidate-Definitionsversion importieren, Voraussetzungen maschinenprüfbar pro Anlage/Zeitraum führen und erst dann aktivieren; globale Aktivierung ersetzt diese Laufzeitprüfung nicht. Ersparnis zusätzlich nur mit zeitgültigen Preisen und korrekter zeitlicher Zuordnung, als „etwa“; keine Periodenmittelpreise bei Tarifwechseln. Keine zusätzlichen Hintergrundabrufe für diese Bestätigung: LIVE angeforderte Daten im RAM; dauerhafter Evidenz-/Messdatenbestand nur mit entsprechendem SYNC-Consent.

## Konsequenzen und Nachweise

Der größere CEL-Graph wird akzeptiert, weil Parser/Typdiagnosen/Kosteninstrumentierung bereits vorliegen. Dimensionspass, sichere Zeitreihenfunktionen, DAG-/Registry-Transaktionen und Qualitätsfortpflanzung bleiben eigene sicherheitsrelevante Arbeit. Spike-Ergebnisse sind eine Machbarkeitsmessung, keine Produktionsabnahme. P5-T2 muss Nullnenner, Einheiten, Manipulations-/Ressourcenfälle, DST 23/25 h, Cross-Tenant-Grenzen und PostgreSQL-Aktivierung/Rollback prüfen; P5-T3 liefert den vollständigen DE/EN-Katalog und U51-Anschluss. Unveränderte externe 1.0.0-Blocker: EKD-Nutzungsrechte und UUID bei Eigentümerwechsel. Keine neue Pflichtvariable, keine Railway-Änderung.

## Implementierungsnachtrag P5-T2 (30.11.2026)

[ADR-023](023-kpi-engine-registry.md) präzisiert Validator/Produktpins, Handles, Laufzeitgrenzen, fachliche Freigabe und Registry-Adapter. `internal/kpi`, Migration 4, `internal/kpiregistry` und die Shell-CLI sind implementiert; [TASK-016](../tasks/016-kpi-engine-registry.md) enthält lokale Nachweise. Der begrenzte ausführbare Funktionssatz ist dort ausdrücklich aufgelistet. Erweiterte Masken-/Fenster-/Hysterese-/Tariffunktionen werden bis zu ihrer geprüften Erweiterung abgelehnt. Kein Katalog ist dadurch aktiviert und die Jetzt-Ansicht wird noch nicht umgestellt.
