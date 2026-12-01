# ADR-013: Freiwilliges Aufbewahren und verschlüsselte Credentials

Status: angenommen im Rahmen der verbindlichen Orchestrator-Freigabe vom 30.11.2026 („keine Rückfragen, V1 vollständig umsetzen“), konkretisiert am 01.12.2026. Sicherheits-/SQL-Review durch den Orchestrator ausstehend. Die nachfolgenden Werte waren Vorschläge des Task-Briefs; die übergeordnete Vorgabe und TRD-004 §10 erlauben ihre begründete Festlegung ohne erneute Nutzerfrage. Keine juristische Prüfung oder Betriebsfreigabe behauptet.

## Kontext

AGENTS.md, ADR-007/008/009, TRD-001 R02/R04/R05 und TRD-004 U36–U39, S11/F5 verlangen ein vom Anmelden getrenntes Opt-in. LIVE bleibt Standard. Ein Provider-Key oder eine passende Anlagen-UUID ersetzt weder Kontinuitätsnachweis noch Einwilligung. P7-T1 liefert Backend und Datenmodell; S11 und Importworker sind separate Aufgaben. Bis zu deren vollständigem Anschluss bleibt jedes sichtbare Aufbewahren-Angebot ausgeblendet.

## Entscheidung

### Inhalt und Werte der Einwilligung 1.0

- Zweck: längere Rückblicke und Vergleiche. Umfang: native Energieintervalle in Wh für nachgewiesene verfügbare Kanäle sowie Batteriefüllstand in Prozent, jeweils mit Quelle, Abrufzeit und Qualität. Aufgezählte Kanäle sind erlaubter Umfang, keine Zusage vorhandener Geräte oder Werte. Keine Rohantwort-Persistenz: für diesen Zweck nicht erforderlich.
- Schlüssel: AES-256-GCM, zufällige 96-Bit-Nonce je Verschlüsselung, AAD = 16 UUID-Bytes des Kontos + 4 Big-Endian-Bytes der positiven Keyversion. Master-Key nur außerhalb PostgreSQL, aus dem bereits bestehenden `CREDENTIAL_MASTER_KEY`; keine neue Bibliothek. LIVE-Prozessspeicher bleibt getrennt und wird beim Logout gelöscht.
- Frequenz: inkrementell ungefähr alle **60 Minuten**, **zwei Stunden Überlappung**, Backfill ausschließlich nach Restbudget gemäß ADR-009. Überlappung deckt verspätete native Intervalle ab; sie erweitert kein Konto-Budget. Keine feste Abschlussdauer oder Provider-Retention zugesagt. Aktuell noch kein Importworker in diesem Paket.
- Retention: solange aktiv. Nach Beenden werden Credentials und Import-Leases sofort gelöscht. „Gespeicherte Daten auch löschen“ ist standardmäßig ja: Messwerte werden in derselben Transaktion gelöscht. Bei explizitem Nein bleiben bisherige Messwerte höchstens **sieben Tage**; keine weiteren Abrufe. Der Löschlauf plant nach 6 Tagen 23 Stunden, läuft beim Start und stündlich, mit einer Stunde Betriebspuffer. Fristverletzungen bei Ausfall sind Betriebsstörungen und benötigen Wiederanlauf-/Alarmprüfung vor G07. Eine erneute Einwilligung vor Fristablauf setzt die aktive Aufbewahrung fort.
- Widerruf: jederzeit über PUT `/v1/sync-consent`, `enabled:false`; Generation erhöhen, Credential/Leases löschen und optional Messwerte löschen, alles atomar. Logout allein verändert diese Tabellen nicht. Ein bereits vor dem Widerruf abgeschlossener Import liegt zeitlich davor und wird bei gewählter Löschung mitgelöscht; kein nachträglicher Commit mit alter Generation.

Sicherungskopien sind kein Online-Datenbestand. Tatsächliche Backupfristen, Restore-Sperrliste für Widerrufe/Löschungen, Railway-Verträge/Region und Datenschutzabgleich bleiben betriebliche G07-Nachweise gemäß operations.md. Keine erfundene Backupfrist. S11 darf erst mit nachgewiesenem Löschbetrieb und zutreffender Datenschutzerklärung live gehen; dies ist eine technische/betriebliche Freigabe, keine erneut einzuholende Entscheidung über die obigen Werte.

### Vertrag, Nachweis und Autorisierung

GET liefert versionierte DE/EN-Texte aus `internal/syncconsent/i18n`, Scope, Kanalumfang und Frequenz. `retentionDays:null` bedeutet „solange aktiv“; zusätzlicher Text erklärt aktive Retention und Löschfrist. Ein Integer würde hier fälschlich eine begrenzte aktive Retention behaupten, deshalb ist der Contract ausdrücklich erweitert. PUT muss beim Start die vollständigen angebotenen Terms unverändert wiederholen. Keine Client-Uhrzeit, kein vom Browser übermittelter Schlüssel. SHA-256 über die kanonische JSON-Repräsentation aller Terms einschließlich Sprache und Anlagenumfang wird mit dem Text, Version, Zeitpunkt und Generation gespeichert. `sync_consent_event` erhält vorherige Generationen als Einwilligungsnachweis; Kontolöschung kaskadiert auch diese Tabelle. Separates Rechts-/Retentionreview für diesen Nachweis bleibt G07.

Alle Routen durchlaufen bestehende HTTPS-/Origin-/CSRF-/Session-/Scope-Prüfungen und antworten no-store. Kontinuität ist zwingend. Für kontoweite Terms müssen sämtliche Konto-Anlagen im aktuellen Scope liegen; reduzierte Zugänge dürfen weder anlagenübergreifende Terms lesen noch das Credential ersetzen oder kontoweiten Consent ändern. Fremde Konten erhalten nur eigene angebotene Terms. Aktive Wiederholungen identischer Terms sind idempotent; ein anderer Key ersetzt nie implizit das aktive gespeicherte Credential. Einwilligungsänderungen erfordern eine neue Version und erneute Zustimmung; in dieser ersten Implementierung ist ein expliziter Widerruf vor dem Wechsel aktiver Terms erforderlich. UI und Import dürfen alte Terms nicht stillschweigend zu neuen machen.

### Fencing, Datenmodell und Rotation

Migration 6 enthält `sync_consent`, `sync_consent_event`, `stored_credential`, `credential_key_version`, `energy_interval`, `measurement`, `sync_state`. Zusammengesetzte Foreign Keys binden alle Messwerte und Zustände an Konto plus Anlage. Native Intervalle sind eindeutig nach Konto/Anlage/Kanal/[Start,Ende), SoC nach Konto/Anlage/Kanal/Zeitpunkt. Null bleibt unbekannt; Status, Quelle und Abrufzeit sind verpflichtend. Energie wird in Wh gespeichert, SoC in %. Keine vorsorglichen Rohdaten-/KPI-Cachetabellen.

`syncconsent.Fence` sperrt die Consent-Zeile mit `FOR UPDATE`, prüft aktive Generation und muss in derselben Transaktion wie Daten und Watermark laufen. DB-Trigger erzwingen diese Sperre und Generation zusätzlich bei INSERT/UPDATE von Messwerten, Intervallen und Sync-State. Trigger prüfen auch den eingewilligten Anlagenumfang. Jeder spätere Import muss darüber hinaus den aktuellen Provider-Scope vor I/O revalidieren; ein Consent allein ist kein Berechtigungsnachweis. Leases und Jobs tragen nur Referenzen und Generation; nach Widerruf können alte Läufe keine Daten/Watermarks neu anlegen. Laufendes HTTP-I/O kann erst mit dem späteren Worker aktiv abgebrochen werden; das Commit-Fencing gilt bereits jetzt.

`server credentials rotate-master <next-version>` entschlüsselt mit dem aktuellen, verschlüsselt mit dem nächsten Master-Key und aktualisiert alle Envelopes plus Versionsmarker in einer Transaktion. Neue Nonce je Datensatz. Betrieb offline: Server und Worker stoppen; Schlüssel ausschließlich über Umgebungsvariablen injizieren. `CREDENTIAL_MASTER_KEY_VERSION` ist optional, Standard 1. `CREDENTIAL_NEXT_MASTER_KEY` ist ausschließlich für den CLI-Aufruf erforderlich. Der persistierte Versionsmarker verhindert Grants durch einen alten Prozess nach Rotation. CLI gibt weder Schlüssel noch Messwerte aus. Kein automatischer Wechsel von Railway-Variablen; Orchestrator führt Rotation/Freigabe aus.

## Alternativen

Persistierter LIVE-Key ohne Consent widerspricht R04. Klartext, feste Nonces oder unauthentifizierte Verschlüsselung verletzen ADR-007. Nur eine Prüfung vor Provider-I/O lässt Widerrufsraces zu. Ein festes 60-Minuten-Versprechen ignoriert ADR-009. Rohantworten und unbegrenzte Aufbewahrung nach Widerruf sind für den Zweck nicht nötig. Ein neues KMS oder Queue-System wird für diese Grundlage nicht eingeführt.

## Konsequenzen und Nachweise

Keine neue Pflichtvariable, keine Abhängigkeit oder Railway-Änderung. Migration 6 und erweiterte generierte API-Typen erfordern gemeinsames Deployment. S11/Worker/fortlaufende Scope-Revalidierung, Export-/Kontolöschoberfläche und Betriebsfreigaben bleiben separat; keine Behauptung laufender Synchronisation. Kryptotests, echte konkurrierende PostgreSQL-Transaktionen, Hash-/Scope-/Logout-/Lösch-/Rotationstests und Gate-Ergebnisse: [TASK-021](../tasks/021-sync-einwilligung.md). Die externen 1.0.0-Blocker bleiben EKD-Nutzungsbedingungen und UUID-Verhalten bei Eigentümerwechsel.


P7-T2-Implementierungsvermerk: Der Importworker ist gemäß [ADR-028](028-sync-importworker.md) angeschlossen. Native Tagesendpunkte benötigen gestern/heute als Abruffenster, womit die zugesagten zwei Stunden mindestens überlappt und gestern nach Mitternacht abgeschlossen wird. Die bestehende Einwilligung erteilt unverändert keinen LIVE-Persistenzzugriff ohne Opt-in. Scope/NOW erhöhen den tatsächlichen Bedarf auf 3–5 Requests pro Backfilltag; Widerruf entfernt nun auch Monatscursor, bestätigter Keywechsel fencet alte Läufe durch neue Generation. S11 und Betriebsfreigaben bleiben separat.
