# ADR-031: Betriebsmetriken, Schutzgrenzen und isoliertes Staging

Status: implementierte Entscheidung, 01.12.2026; Orchestrator-/Security-/SQL-Review und G07 offen.

## Kontext

TRD-001 R07 und TRD-003 D01–D10 verlangen beobachtbaren Betrieb, Restore und getrennte Verifikation. ADR-003 erlaubt eine eigene Datenbank im bestehenden PostgreSQL, keine zusätzliche Infrastruktur. Die Erststartpause aus Migration 2 wird bisher irreführend EKD zugeschrieben.

## Entscheidung

- `internal/telemetry` liefert das Prometheus-Textformat 0.0.4 mit fester, getesteter Exposition. Keine zusätzliche Dependency. Erlaubte Labels sind ausschließlich `endpoint`, `status`, `le` mit endlichen, intern festgelegten Werten. Keine URL-/Methoden-/Konto-/Anlagen-/IP-Labels. EKD zählt direkt am Adaptertransport nach Endpunktklasse und HTTP-Statuscode (feste Werteliste, unbekannte Codes als other), einschließlich 304, 429 und Transportfehlern; Simulatoraufrufe zählen nicht als EKD.
- `/metrics` verlangt einen separaten Bearer aus `METRICS_TOKEN`: Base64 von 32 Zufallsbytes, in Produktion und Staging verpflichtend. SHA-256-Digests werden constant-time verglichen; Cookie/Query erlauben keinen Zugriff. Fehlendes Token liefert 401, DB-Collectorfehler 503 ohne Teilausgabe oder Details. Keine automatische neue Monitoring-Infrastruktur.
- Prozesslokale API-Zähler und kumulative Latenzhistogramme, aktive SSE-Anfragen; DB-Gauges bei autorisiertem Scrape mit 2-s-Timeout: DB-Größe, aggregierter Budgetverbrauch/-kapazität, Alter des ältesten fälligen wartenden River-Jobs. Keine regelmäßigen Providerabfragen durch Monitoring. SSE-Latenz umfasst die Streamlebenszeit. Budgets sind absolute Summen; Auslastung = used/capacity bei capacity > 0. Ein Durchschnitt kann einzelne erschöpfte Budgets verdecken.
- Globaler `/v1`-Token-Bucket: 100 Requests/s, Burst 300, vor Auth/DB, einschließlich ungültiger Routen; 429 `api_rate_limited` und Retry-After 1 s. Eine HTTP-Replik gemäß ADR-007. Bestehende engere Login-/Providerlimits bleiben wirksam. Maximal 1 MiB Requestbody zusätzlich zu engeren Handlerlimits. Recovery loggt nur Request-ID; vor Ausgabe JSON `internal_error`, nach begonnenem Body Verbindungsabbruch. Securityheader/no-store gelten auch für Metriken und Schutzfehler.
- `APP_ENV=staging`, eigene DB und Rolle `ekd_board_staging` im gemeinsamen Postgres, eigene Secrets/Origin, `PROVIDER=sim`. Simulator verwendet vorhandenes synthetisches AllDevices-Profil mit beim Prozessstart fixierter Uhrzeit. Produktion akzeptiert ausschließlich `PROVIDER=ekd` (auch Default). Kein Produktionsdatenklon. Deployment bleibt beim Orchestrator.
- `server --migrate-only` wendet Goose- und River-Migrationen ohne HTTP, Worker oder Providerzugriff an. `scripts/restore-test.sh` erzeugt synthetische Daten, sichert per PostgreSQL-18-Custom-Dump, stellt in frischer DB wieder her, vergleicht Schema/Daten, prüft Migrationen zweimal und Health/Ready. Keine Produktiv-URL als Eingabe. Container-Smoke prüft echte Auth mit Simulator, SSE-Heartbeat und geschützte Metriken.
- Login während `provider_budget_guard.recovery_until`: 429 `service_starting`, vorhandene Retry-Angaben, eigener DE/EN-Text ohne Zuschreibung an EKD. Schutzfrist bleibt unverändert. Tatsächliche EKD-/Budgetpausen behalten `provider_rate_limited`.

## Alternativen

`prometheus/client_golang` (Apache-2.0) bietet Standardcollector und Registries, würde für diese kleine feste Oberfläche weitere versionierte Abhängigkeiten und transitive Labels einführen. Eigene Exposition vermeidet das; Tests sichern Typen, Labels, Histogramm und Auth. Bei Ausbau erneut prüfen. Redis-/Ingress-Limiter bzw. Kubernetes widersprechen dem Umfang. Mehrere HTTP-Replikate benötigen vor Freigabe einen gemeinsamen Limiter.

## Konsequenzen

Neues Pflichtsecret `METRICS_TOKEN` vor Deployment durch den Orchestrator setzen. Scrapes über HTTPS, mindestens 15 s Abstand; Token nie in URLs. Zähler starten pro Prozess neu. Job-Lag misst wartende fällige Jobs, nicht Laufzeit aktiver Jobs; DB-Größe umfasst Tabellen/Indizes, nicht WAL/Backups. Kein Kosten-/Coverage-Monitoring als implementiert behaupten. Tatsächliche Backup-/Logretention und produktive Restore-/Railway-Nachweise bleiben G07-Aufgaben; keine Frist erfinden.

Grenzwertnachweis: 20 Requests/s mit Burst 120 führte im vollständigen Zwei-Worker-Browserlauf bei normalen parallelen Navigationen zu globalen 429. Daher 100/s mit Burst 300; die Login-/Providergrenzen bleiben enger. Das verhindert unnötige Ablehnungen normaler SPA-Abfragen und begrenzt weiterhin die Last vor Auth/DB.
