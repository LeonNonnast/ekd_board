# ADR-022: Öffentliche Demo, Hilfe und Offline-Cache

Status: im beauftragten P4-T4-Umfang implementiert, 30.11.2026; Orchestrator-Review ausstehend.

## Kontext

TRD-001 R06 und TRD-004 U48/U58/U59, S13/S14 verlangen einen Einstieg ohne Schlüssel und öffentlich erreichbare Hilfe. Private LIVE-Werte dürfen nicht im Browser aufbewahrt werden. ADR-006/015 und die Nutzerkorrekturen vom 30.11.2026 gelten auch für diese Seiten.

## Entscheidung

`/beispiel` verwendet dieselbe Dashboard-Seitenkomponente wie `/app/jetzt`. Ein expliziter statischer Datenmodus schaltet den Controller für Providerabrufe, SSE und serverseitige Präferenzen aus. Auswahl und Darstellung bleiben flüchtig. Das dauerhafte Beispielband und der Verbindungslink sind unabhängig vom gewählten Szenario sichtbar; Verlauf/Geld werden erst mit den entsprechenden Seiten ergänzt.

`make demo-data` erzeugt das JSON unter `web/src/demo` aus `internal/provider/sim` mit festem Seed, Datum und Uhrzeit. Tag mit Lücke und Nacht sind umschaltbar. Die native Tagesabbildung wurde unverändert aus Auth nach `internal/live` extrahiert und wird gemeinsam mit der Momentanwertabbildung von Server und Generator verwendet. Keine eigene Summen- oder Flussformel in Vue; keine Live-Zugangsdaten oder Netzwerkzugriffe im Generator. `generate-check` vergleicht auch das Demo-JSON byteweise.

`/hilfe` enthält verlinkbare Abschnitte, eine druckbare Schlüssel-Anleitung, die sechs S14-FAQ, Domain-/Phishing-Hinweise, Glossar und Datenschutz in Alltagssprache mit Link zur vollständigen Erklärung. Die vorrangige Nutzervorgabe verbietet sichtbare Entwurfskennzeichnungen; deshalb kein im älteren Task verlangtes „Entwurf“. DE/EN vollständig. Öffentliche Hilfe ist im Header rechts sowie aus dem Anmelde-Sheet erreichbar.

Ein kleiner eigener Service Worker ohne zusätzliche Abhängigkeit wird durch ein Vite-Build-Plugin erzeugt. Die exakte Positivliste enthält nur `/`, `/hilfe`, `/beispiel`, das Manifest und öffentliche Build-Assets (auch ausführbarer Code privater Ansichten enthält keine privaten Daten). Installationsabrufe verwenden `credentials: omit`, `redirect: error`; nur erfolgreiche Same-Origin-Antworten gelangen in den Cache. Cache-ID ist ein SHA-256-Ausschnitt des vollständigen Build-Inhalts. Aktivierung löscht ausschließlich alte eigene `energy-public-*`-Caches. Es gibt keine dynamischen Cache-Schreibvorgänge nach Installation, keine globale Offline-Fallbackseite und keine frei wählbare URL.

Fetch-Verarbeitung nur für GET, eigene Origin, exakte Positivliste und ohne Query. Private App-Routen, `/v1` einschließlich SSE, Exporte, Schlüssel und POST werden weder beantwortet noch gespeichert. Navigation wird ausschließlich für die drei öffentlichen Seiten aus dem Cache bedient. Private API-Antworten behalten die vorhandene no-store-Regelung; das datenfreie SPA-HTML wird revalidiert. SW und Manifest werden mit Revalidierung ausgeliefert. Service Worker sind HTTPS/localhost vorbehalten; fehlende Unterstützung lässt Online-Nutzung zu. Kein privater Offline-Modus.

## Alternativen

Workbox/zusätzliche PWA-Bibliothek: für eine statische Positivliste unnötige Abhängigkeit und zusätzliche Konfiguration. Allgemeiner Navigation-Fallback oder Runtime-Caching: Risiko privater HTML-/Antwortpersistenz. Separate Demo-Seitenkopie: Darstellungsdrift. Deshalb Wiederverwendung mit explizitem statischem Modus.

## Konsequenzen

Keine Migration, neue Laufzeitabhängigkeit oder neue Providerannahme. Der Cache enthält öffentliche Programmdateien und synthetische Daten, keine Anmeldedaten oder Messwerte einer realen Anlage. Updates installieren einen vollständigen neuen Satz; aktive Seiten laden bei der nächsten Navigation den aktuellen Cache. Lokale Nachweise und Grenzen: [TASK-014](../tasks/014-demo-hilfe-pwa.md). Produktionssmoke/G07 und externe EKD-Freigaben bleiben vor Veröffentlichung erforderlich.
