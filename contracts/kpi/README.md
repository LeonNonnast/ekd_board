# KPI-Definitionsvertrag v1

[ADR-012](../../docs/adr/012-kpi-dsl.md) entscheidet Syntax, Einheiten, Zeitreihen, Qualität und Registry. [definition.schema.json](definition.schema.json) ist JSON Schema Draft 2020-12 für die JSON-Repräsentation genau eines YAML-Dokuments. `$id` ist ein URN, kein bereitgestellter HTTP-Endpunkt. [Spike-Nachweis](../../docs/tasks/015-kpi-dsl-spike.md).

Die synthetischen Kandidaten [E01](examples/e01.yaml), [E09](examples/e09.yaml) und [B05](examples/b05.yaml) sind Strukturbeispiele, kein aktivierter Katalog. E09 zeigt 2/10 = 20 % statt des falschen Mittelwerts 55 % aus 1/1 und 1/9. Seine Messgrenzen-Annahme ist als evidenzpflichtig deklariert; ohne Bestätigung muss die spätere Engine unavailable liefern. `testVectors.confirmedAssumptions` simuliert solche Nachweise ausschließlich im synthetischen Test; im Betrieb liefert sie nur der autorisierte serverseitige Evidenzkontext. B05 ist ein Bereich `{min,max}` mit einer gemeinsamen Einheit. Geld-Testwerte sind exakte Dezimalstrings; Tarif-Inputs folgen vor dem Geld-Katalog in einem Schema-Nachtrag.

`name` und `description` sind DE/EN-Objekte. `explain.was`, `explain.wie` und `explain.vollstaendigkeit` liefern die drei Abschnitte des Erklärfensters. Zeitraum, Zeitzone, tatsächlicher Datenstand, Berechnungsversion und Lücken ergänzt der Server aus dem Ergebnis. Keine Frontend-Formeln. `thresholds` enthält explizite Standardwerte; persönliche Einstellungen sind ein separat versionierter Auswertungskontext. JSON-Schema-defaults ändern kein Dokument.

`inputs` bindet Alias an normalen Kanal/kind/Einheit; `dependencies` bindet KPI-Alias an ID/Version/SHA-256. Mindestens eines davon ist erforderlich. `status` ist candidate oder disabled; Aktivierung geschieht ausschließlich durch die künftige CLI. E10, Ersparnis und „gelohnt“ bleiben gemäß ADR-012 gesperrt; ihre vollständigen Definitionen gehören zum Katalogtask P5-T3.

Das Schema prüft Struktur, Längen, Enums und kind/Einheiten-Paare. Es führt keine Formeln aus. Zusätzlich verpflichtend vor Import/Aktivierung: striktes YAML ohne Aliase/Duplicate Keys, kalendergültige Zeitstempel/IANA-Zonen, positive Intervalle/keine Überlappungen, Einheiten-/AST-/DAG-Prüfung, passende Testvektor-Aliase/Ergebnisformen, leer < voll, verschiedenes Nachtbeginn/-ende, Ressourcenlimits und ausgeführte Vektoren. Ein `requiresEvidence`-Flag allein ist kein Nachweis; der Server braucht den zur Anlagen-/Quellsemantik passenden Evidenzstand. Keine Kundenwerte in Definitionen oder Vektoren.

Lokale Strukturprüfung (hier mit bereits vorhandenem Python jsonschema 4.19.2 und PyYAML 6.0.3; keine neuen Produktabhängigkeiten):

```sh
python3 - <<'PY'
import json
from pathlib import Path
import jsonschema
import yaml
schema = json.loads(Path('contracts/kpi/definition.schema.json').read_text())
jsonschema.Draft202012Validator.check_schema(schema)
validator = jsonschema.Draft202012Validator(schema, format_checker=jsonschema.FormatChecker())
for path in sorted(Path('contracts/kpi/examples').glob('*.yaml')):
    validator.validate(yaml.safe_load(path.read_text()))
    print(path, 'OK')
PY
```

Dies ist keine produktionsgeeignete YAML-Importpipeline: safe_load allein lehnt beispielsweise Duplicate Keys nicht ab. Der tatsächliche Go-Import mit Schema-/Semantikprüfung und die dauerhafte Gate-Anbindung folgen P5-T2. Unbekannte Felder und frei gesetzte Registry-Status sind schon strukturell verboten.

P7-T3 erweitert den geprüften Kern auf Kernelversion 3: `observedWindow(energy, minimumDays, majorityShare)` liefert einen lokalen Stundenbereich (`h`, `range`) aus nativen Wh-Intervallen. Beide Grenzwerte müssen Konstanten sein (mindestens 7, höchstens 366 Tage; Anteil > 0,5 bis 1). Alleinstehender Aggregat-Ausdruck ohne Abhängigkeiten, höchstens 367 × 24 Stunden. Keine Aufteilung stundenübergreifender Intervalle; lokale DST-Doppelstunden zählen je Datum zusammen. Definition O01@1 nutzt 7 Tage, 60 % und 95 % Coverage. Hash/Version und Testvektoren gehören wie bisher zum Registry-Import. [ADR-029](../../docs/adr/029-aufbewahren-oberflaeche.md).
