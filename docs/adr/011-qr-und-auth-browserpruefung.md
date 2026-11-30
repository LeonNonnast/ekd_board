# ADR-011: Statischer Anmelde-QR und Browserprüfung

Status: angenommen im Umfang P3-T4, 30.11.2026; Orchestrator-Review ausstehend.

## Kontext

TRD-004 U13 verlangt einen QR-Code ausschließlich zur öffentlichen Anmeldeseite. ADR-007 verbietet Schlüssel und Sitzungsdaten in QR, URL und Browserablagen. Die kanonische Domain steht fest. Für das Anmeldeformular sind Browserprüfungen einschließlich axe verpflichtend.

## Entscheidung

Der Go-Generator unter `tools/qr` erzeugt einmalig ein versioniertes SVG für exakt `https://energy-dashboard.nonnast.dev/app/anmelden`, ohne Parameter oder Fragment. Bibliothek: `github.com/skip2/go-qrcode v0.0.0-20200617195104-da1b6568686e`, MIT, gepinnt samt Go-Summen in einem separaten Toolmodul. Lizenz aus dem heruntergeladenen Modul geprüft und über `scripts/licenses.py` aufgenommen. Keine Laufzeitabhängigkeit im Server oder Browser. SVG: 14.636 Bytes unkomprimiert; zusätzliche Frontend-JavaScriptgröße: 0 Bytes. Go-Quellen des Generators samt Bibliothekstests: rund 148 KiB. Quiet Zone und Fehlerkorrektur Medium bleiben erhalten. `cd tools/qr && go run .` regeneriert das SVG; `go run . -check` prüft Bytegleichheit und läuft in `make web-check`, damit auch in CI.

Für Browser-Audits: Entwicklungsabhängigkeit `@axe-core/playwright 4.14.1`, transitiv `axe-core 4.14.1`, MPL-2.0, ausschließlich Tests, kein Produktbundle. Lockfile und Drittanbieterhinweise halten die exakten Versionen fest. Vorhandenes Playwright 1.65.1 führt die Prüfungen aus.

Testserver `cmd/authe2e` ist durch `//go:build e2e` vom Produktbinary ausgeschlossen. Er nutzt echte TLS-Verbindungen, Auth-Middleware, Sitzungen und eine disposable PostgreSQL-Datenbank sowie `internal/provider/sim`. Synthetische Fälle und pro Browser-Kontext getrennte Limiter sind ausschließlich dort konfigurierbar; Produktionscode erhält keinen Simulator-Schalter. Die Tests umgehen weder Transport-/Origin-Prüfung noch Login-Limits. Temporäre DB ohne frühere Providerzugriffe darf ihren Recovery-Guard zurücksetzen; keine Produktiv-DB ist zulässig.

## Alternativen

- Dynamisches Go-SVG im laufenden Server: ebenfalls ohne Frontend-Paket möglich, benötigt aber eine Produkt-Laufzeitabhängigkeit und eine öffentliche Route für stets gleiche Bytes. Statische Go-Generierung erfüllt U13 einfacher.
- QR-Bibliothek im Browser: zusätzliche Laufzeitgröße und dynamische Payload ohne Nutzen bei fester URL.
- Selbst implementierter QR-Encoder: unnötiges Risiko für Lesbarkeit und Wartung.
- Nur API-Mocks im Browser: würden Cookie-, Origin-, Limit- und Datenbankverhalten nicht prüfen.

## Konsequenzen

Domain-/Pfadwechsel brauchen Regeneration und Review des SVGs sowie des sichtbaren Textlinks. Der Code überträgt keine Anmeldung zwischen Geräten. Ein Scan öffnet die feste kanonische Seite. Testzertifikat wird nur vom lokalen Playwright-Kontext akzeptiert. Tests benötigen Docker und PostgreSQL 18.3; sie berühren weder Live-EKD noch lokale Testschlüssel. Nachweise: [TASK-010](../tasks/010-auth-oberflaeche.md).
