# ADR-006: UX-Leitlinien: Laien zuerst

Status: angenommen durch den Nutzer am 30.11.2026 (verbindliche Orchestrator-Vorgabe). Anforderungen: [TRD-004 „Nutzererlebnis für Anlagenbesitzer“](../trd/004-ux.md). Bezug: [ADR-001](001-v1-baseline.md), [ADR-004](004-landing-page.md), [TRD-001 R04/R06](../trd/001-v1.md).

## Kontext

Der Nutzer hat am 30.11.2026 festgelegt: Das Energy Dashboard ist ein Produkt für Anwender, nicht für Techniker. Angesprochen sind alle Besitzer einer Solaranlage, die so etwas nicht selbst bauen können. Leitlinie: „Höchste Flexibilität unter einfachsten Bedingungen. UX steht im Vordergrund.“

Die technischen Regeln aus AGENTS.md und TRD-001 bleiben gültig: Anmeldung per persönlichem EKD-Schlüssel, „Live“ ohne dauerhafte Messdaten-/Keyspeicherung als Standard, „Sync“ nur nach versionierter Einwilligung, Coverage-Status statt stiller Nullen, keine KPI-Berechnung im Frontend, DE/EN, WCAG 2.2 AA, PWA ohne private Daten. Diese Regeln erzeugen Begriffe (Coverage, Scope, Sync, KPI-Version, Rate-Limit), die für Laien unverständlich sind und Vertrauen kosten.

Zusätzliche Rahmenbedingungen:
- Der Schlüssel entsteht in der Ampere.IQ-App (belegt: „Mehr → Konfiguration API-Zugang“, ab 1.21.1) und ist lang; Abtippen ist praktisch unmöglich.
- EKD erlaubt laut offizieller Spezifikation 0.64.6 60 Abfragen pro Stunde und Konto (im Repo bis TASK-001 als unbestätigt geführt). „Echtzeit“ ist damit nicht ehrlich versprechbar.
- Die gefragtesten Antworten („Was spare ich?“, „Wie viel nutze ich selbst?“) sind laut TRD-001 R03 erst nach bestätigter Bilanzannahme zulässig.
- Zwei unabhängige UX-Konzepte (A „Erst sehen, dann entscheiden“, B „Antwort statt Diagramm“) wurden gegen zwei Personas bewertet: P1 (62, ohne Technikkenntnis) und P2 (interessierter Hausbesitzer, will Details).

## Entscheidung

1. **Laien zuerst, Tiefe auf Wunsch.** Jede Ansicht wird zuerst für P1 entworfen. Informationen folgen vier Ebenen: Satz → Zahl/Karte → Diagramm/Tabelle → Erklärfenster („Wie wird das berechnet?“) bzw. „Genauer ansehen“. P2 erreicht jede Detailzahl, Berechnungsweg und Vergleich höchstens zwei Tipps entfernt; P1 muss nichts davon sehen.
2. **Technik bleibt unsichtbar.** Ein verbindliches Glossar und eine zentrale Übersetzungstabelle bilden interne Status (Coverage, Scope, LIVE/SYNC, 401/403/429, Definitionsversion) auf Alltagssprache ab. Eine Verbotsliste gilt für alle sichtbaren Texte und wird automatisiert gegen die i18n-Kataloge geprüft.
3. **Anrede „Sie“** im Deutschen, „you“ im Englischen; warmer, ruhiger Ton über Wortwahl. Begriffe: „Solarstrom“, „Strom aus dem Netz“, „eingespeist“, „selbst genutzt“, „Batterie/Füllstand“, „Schlüssel“, „Nur anschauen“, „Daten für mich aufbewahren“.
4. **Erster Erfolg vor jeder Entscheidung.** Zwischen „Meine Anlage ansehen“ und dem Energiefluss liegen nur ein geführter Zwei-Schritt-Assistent (Schlüssel holen, Schlüssel einfügen) mit Abkürzung für Kundige; keine Einwilligung, kein Tutorial, keine Pflichtangaben. Ziel: Median unter 2 Minuten, gemessen im Usability-Test.
5. **Passwort-Manager ausdrücklich unterstützt** (`autocomplete="current-password"`), um die Reibung des Live-Standards zu senken; wir selbst speichern den Schlüssel weiterhin nirgends im Browser. Für Desktop gibt es einen QR-Code zur öffentlichen Anmeldeseite, aber keine eigene Übertragungsfunktion.
6. **„Daten aufbewahren“ ist ein Angebot aus Anlass** (ab der zweiten Anmeldung, bei längeren Rückblicken, unter „Mehr“), nie im Anmeldeablauf, nie als Pop-up, mit zwei gleichwertigen Knöpfen und ohne vorausgewähltes Häkchen. Beim Beenden ist „Gespeicherte Daten auch löschen“ vorausgewählt.
7. **Einstellungen werden auch im Modus „Nur anschauen“ im Konto gespeichert** (Anlagennamen, Strompreise, Sprache, Darstellung, Startseiten-Layout). Sie sind weder Schlüssel noch Messwerte; die Oberfläche sagt das in Klartext, „Alles löschen“ und Export umfassen sie.
8. **Die Oberfläche folgt der Anlage.** Vier feste Ziele (Jetzt, Verlauf, Geld, Mehr). Batterie und Geräte sind Karten/Abschnitte, die nur bei gemeldeten Werten erscheinen; Anlagenumschalter nur bei mehreren Anlagen.
9. **Flexibilität durch Schichten statt Einstellungen:** ein einheitlicher Zeitumschalter, „Vergleichen“ mit drei vorbereiteten Optionen, „Startseite anpassen“ (Ein/Aus und Reihenfolge), Schwellen mit Standardwerten nur unter „Erweitert“. Bewusst nicht: Diagramm-Baukasten, Formeleditor, Kanalauswahl, Einheitenwahl, Prognosen, Steuerung.
10. **Ehrlichkeit als Gestaltungsregel:** Fehlende Werte sind nie 0; Teildaten heißen „mindestens“; Schätzungen „etwa“; Zahlen ohne belegte Grundlage werden ausgeblendet, nicht geschätzt (Geld zeigt zuerst Einspeisevergütung und Netzkosten). Aktualität immer als „Stand: vor X Min.“, nie „Echtzeit“; die Abfragebremse wird als ruhiger Hinweis mit Countdown gezeigt.
11. **Barrierefreiheit ist Teil jeder Definition of Done:** WCAG 2.2 AA, Touch-Ziele 48 px, Bedeutung nie nur über Farbe, Textliste für den Energiefluss, Tabelle für jedes Diagramm, reduzierte Bewegung, 200 % Schrift ohne Bruch.
12. **Vertrauen wird an den drei Angstpunkten konkret gezeigt** (Schlüssel einfügen, Aufbewahren anbieten, Abmelden) und gegen Phishing abgesichert (eine Domain, „Wir fragen nie per E-Mail oder Telefon nach Ihrem Schlüssel“, „Unabhängiges Angebot, nicht von EKD“).

## Alternativen

- **Technische Oberfläche mit Fachbegriffen und Hilfetexten (Status quo der TRD-Sprache):** präzise für Techniker, schließt aber die Zielgruppe aus. Verworfen.
- **Zwei Modi „Einfach“/„Experte“ per Schalter:** verdoppelt Test- und Textaufwand, zwingt P1 zu einer Entscheidung, die sie nicht treffen kann, und versteckt für P2 nichts, was Ebenen nicht auch leisten. Verworfen zugunsten der Ebenen.
- **„Du“-Anrede (Konzept A):** moderner, aber für eine ältere Zielgruppe bei einem Dienst, dem ein Schlüssel anvertraut wird, weniger vertrauensbildend. Verworfen; Ton wird über Wortwahl warm gehalten.
- **Einwilligungsangebot direkt nach dem ersten Login (Konzept B):** höhere Annahmequote, aber Druck im Moment des ersten Erfolgs und Nähe zum Dark Pattern. Verworfen.
- **`autocomplete=off` am Schlüsselfeld (Konzept B):** verhindert Passwort-Manager und macht den Live-Standard für Wiederkehrer mühsam, ohne Sicherheitsgewinn gegenüber unserem Modell. Verworfen.
- **Einstellungen im Anschauen-Modus nur für die Sitzung (Konzept A):** maximal datensparsam, aber Strompreise und Namen müssten bei jedem Besuch neu eingegeben werden. Verworfen; Einstellungen sind keine Messwerte.
- **Klassische Registrierung mit E-Mail/Passwort, um den Schlüssel zu umgehen:** widerspricht TRD-001 R04 und erhöht Datenumfang. Verworfen.
- **Eigene Schlüsselübertragung Handy→Desktop:** bequem, aber neuer Angriffsweg und Schlüssel über unsere Server. Verworfen zugunsten QR-Code zur öffentlichen Seite.

## Konsequenzen

- TRD-004 ist für alle Frontend-Tasks verbindlich; jede neue Ansicht wird gegen P1/P2, Glossar und Übersetzungstabelle geprüft. Reviews prüfen Texte DE/EN wie Code.
- Die i18n-Kataloge bekommen einen CI-Prüfschritt gegen die Verbotsliste (Teil von G03/G06).
- Die KPI-Definitionen müssen lokalisierte Namen und drei Erklärabschnitte (Was heißt das? Wie berechnet? Wie vollständig?) im Glossarstil liefern; das Frontend zeigt nur diese Texte und Backend-Status.
- Das Datenmodell erhält eine Einstellungs-Persistenz unabhängig von SYNC (Anlagenname, Darstellung, Layout); Datenschutzerklärung, Export und Löschung werden entsprechend ergänzt.
- TRD-002 L02 wird angepasst (CTA „Meine Anlage ansehen“, Beispiel-Link, Vertrauenspunkte, Unabhängigkeitshinweis).
- Ein eigenes ADR für das Abrufbudget (Live-Intervall, Tab-Koordination, Priorität des sichtbaren Bildschirms) wird mit Phase 2 nötig.
- Eine QR-Code-Lösung wird als Abhängigkeit per ADR begründet und gepinnt oder statisch erzeugt.
- Vor Veröffentlichung sind ein Usability-Test mit Nicht-Technikern (mind. 2 über 60) und die Verifikation der Schlüssel-Anleitung mit der echten App erforderlich.
- Mehraufwand: Satzvorlagen je Karte, Tabellen-/Listenalternativen, Demo-Datensatz mit Lücken und Nacht. Dafür sinken Supportfragen und Abbrüche; das Produkt ist für die Zielgruppe überhaupt erst nutzbar.

## Änderungsvermerk 30.11.2026 – Nutzerentscheidung

Diese Ergänzung hat Vorrang vor den Punkten 4, 9, 12 und der verworfenen Alternative „Zwei Modi“: Smartphone als Hauptgerät mit unterer App-Navigation, Primäraktion im Daumenbereich, Safe Areas und mindestens 48 px Touch-Zielen. Informationen und Nebenaktionen hinter einem dezenten Info-Knopf als Bottom-Sheet/Popover. Anmeldung zeigt standardmäßig nur Schlüsselfeld und „Anmelden“; Anleitung und Verarbeitungshinweise im Info-Sheet (Ampere.IQ-App → Mehr → Konfiguration API-Zugang). Keine dauerhaften Erklärungstexte im Formular.

Dashboard-Presets „Einfach“ (Standard: Energiefluss und wenige Kernaussagen), „Ausführlich“ (Verlauf, Batterie-/Gerätedetails), „Analyse“ (Vergleiche, Tabellen, Berechnungswege), Wechsel mit einem Klick und im Konto gespeichert; Karten zusätzlich ein-/ausblendbar. Presets verändern ausschließlich Darstellung, niemals Berechnungen. Alternative ohne Presets damit ersetzt; Konsequenz: zusätzlicher Darstellungs-/Persistenztest, keine zweite KPI-Logik.

Keine Kosten-/Werbeversprechen, Entwicklungsstatus oder angekündigten Funktionen in sichtbaren Texten. Ehrliche Trennung: Konto/Einstellungen/Sitzungen serverseitig; LIVE-Key nur zeitlich begrenzt verschlüsselt im Serverspeicher, Messwerte nicht dauerhaft; persistierte Messwerte/Keys ausschließlich mit Einwilligung. Auth-/Ablaufregeln siehe [ADR-007](007-threat-model-auth.md). Hilfe über ein Symbol bleibt mit einem Tipp erreichbar; Phishing-Hinweis dort und in der Hilfe, Unabhängigkeit im Footer.

P6-T2 konkretisiert die bereits beschlossene Einstellungs-Persistenz: Namen, zeitgültige Preise und Darstellungspräferenzen bleiben beim Anschauen kontogebunden erhalten. Der einmalige Hinweis verwendet die präzise Formulierung aus TRD-004 (Kontospeicherung, Messwerte nur mit Einwilligung, Schlüssel vorübergehend im Serverspeicher). Kein Nicht-Speicher-Versprechen. Nachweis: [ADR-026](026-tarife-und-einstellungen.md).
