# ADR-026: Kontogebundene Tarife und Euroansicht

Status: im Auftrag umgesetzt, 30.11.2026; Sicherheits-/SQL-/KPI-Review durch Orchestrator ausstehend.

## Kontext

U41 verlangt erhaltene Einstellungen auch beim Anschauen. ADR-024 enthält exakte Tarifrechnung, aber keinen autorisierten Preisbestand. Die neueren Nutzerkorrekturen verbieten unpräzise Nicht-Speicher-Versprechen und Entwurfslabels im Frontend.

## Entscheidung

- Migration 5 speichert Preise als Hundertstel-Cent pro kWh, fehlende Preisart als SQL NULL. Bestehende REST-Dezimalstrings bleiben erhalten, höchstens zwei Nachkommastellen. Halb offene UTC-Zeiträume; ein offenes Ende bedeutet unbegrenzt. Beide Preisarten teilen die Gültigkeitsgrenzen. PUT ersetzt den kompletten Bestand atomar; Überschneidungen werden mit 409 abgewiesen. PostgreSQL-Exclusion-Constraint über Anlagen-UUID und tstzrange, dafür mitgeliefertes PostgreSQL-btree_gist (PostgreSQL-Lizenz, Version an PostgreSQL 18 gebunden, keine zusätzliche Go-/npm-Abhängigkeit). Extension bleibt bei Rollback als gemeinsam nutzbare Infrastruktur installiert.
- Konto- und Anlagen-Fremdschlüssel, explizite Kontofilter, vorgeschaltete Scope-Prüfung und Sitzungs-/Antwort-Fencing gelten auch für Einstellungen. Schreibzugriffe sperren den Kontodatensatz transaktional. Einmalige Hinweisbestätigungen werden monoton vereinigt, damit ein älterer Tab sie nicht zurücksetzt. Isoliertes LIVE liest weder Preise noch Namen noch Präferenzen.
- Vorhandene installation_settings und preferences werden genutzt. Name wird transaktional mit installation.display_name geschrieben, damit die Anlagenliste ihn liefert. Die Schwellen batteryEmptyPercent/batteryFullPercent werden paarweise als Prozent mit 0 ≤ leer < voll ≤ 100 validiert und mit Konfigurationshash an den Engine-Kontext gegeben; ein leeres Array nutzt Definitionsstandards. Nachtgrenzen bleiben bei den jeweiligen aktiven Definitionsstandards. Weitere IDs werden abgelehnt.
- Geld bleibt im KPI-Kern: native Intervalle werden mit dem jeweils gültigen Preis ausgewertet; Tarifgrenzen innerhalb eines Buckets werden weiterhin ausgelassen. Keine Gleichverteilung. Frontend rundet ausschließlich die Anzeige auf ganze Euro. Die Aufschlüsselung wertet pro Preisart/-zeitraum die Energie- und Gelddefinition aus; Monatsbalken werten denselben Datenbestand je lokalem Monat aus, ohne weitere Providerabrufe. Die normale Mindestabdeckung bleibt wirksam. Keine Freigabe von SAVINGS/RETURN oder Herkunftsannahmen.
- Kein Entwurfslabel in Rechtstexten. Einmaliger Hinweis benennt Kontospeicherung und vorübergehenden Schlüssel im Serverspeicher ausdrücklich. Keine neue Pflichtvariable, keine Railway-Änderung oder Live-Abfrage.

## Alternativen

Floatpreise verworfen wegen Rundungsfehlern. Überlappungsprüfung ausschließlich in Go verworfen wegen konkurrierender Schreibzugriffe. Tarifberechnung im Browser widerspricht der deklarativen Engine.

## Konsequenzen

Migration benötigt die Berechtigung, btree_gist zu installieren (oder eine zuvor installierte Extension). Betreiber müssen dies vor Migration prüfen. Eine fehlende Berechtigung stoppt die Migration. G07 und externe EKD-Freigaben bleiben offen.

## Quellen und Lizenzprüfung

`btree_gist` ist Bestandteil der gepinnten PostgreSQL-18-Distribution. Die [PostgreSQL-18-Dokumentation](https://www.postgresql.org/docs/18/btree-gist.html) bestätigt UUID-Operatoren, Exclusion-Constraints und die Installation als vertrauenswürdige Extension mit CREATE-Recht auf der Datenbank. Es gilt die [PostgreSQL-Lizenz](https://www.postgresql.org/about/licence/). Keine neue extern heruntergeladene Bibliothek; bestehende PostgreSQL-Lizenzprüfung in ADR-005 bleibt maßgeblich. Quellen am 30.11.2026 geprüft.
