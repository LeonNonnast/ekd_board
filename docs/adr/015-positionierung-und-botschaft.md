# ADR-015: Positionierung und Botschaft

Status: angenommen, 30.11.2026 (Nutzervorgabe, ausformuliert durch den Orchestrator). Gilt für Landingpage, App-Texte, Hilfe und Metadaten. Ergänzt [ADR-004](004-landing-page.md), [ADR-006](006-ux-laien-zuerst.md), [TRD-004](../trd/004-ux.md); bei Widerspruch gilt dieses ADR.

## Kontext

Die erste Landingpage sagte, *was* das Produkt technisch tut, aber nicht, *warum* jemand es nutzen sollte. Sie versprach „kostenlos und werbefrei“, was nicht haltbar ist: Für V2 ist ein werbefreies Angebot für 0,99 € pro Monat vorgesehen. Zielgruppe sind Besitzer einer Solaranlage ohne Technikwissen.

## Entscheidung

**Kernversprechen (ein Satz):** Ihre Solaranlage verständlich, an einem Ort, ohne Technikwissen.

**Vier Werte, die die Texte belegen, aber nicht als Schlagworte aufzählen:**

| Wert | Was der Nutzer erlebt | Belegt durch |
|---|---|---|
| Einfach | Schlüssel einfügen, Anlage sehen. Kein Passwort, keine Installation. | Login = Schlüsselfeld + Knopf; „?“ erklärt den Rest |
| Alles an einem Ort | Erzeugung, Verbrauch, Batterie, Netz und Kosten in einer Ansicht. | Energiefluss + Kernaussagen auf der Startseite |
| Flexibel | Standard schlicht; Details, Vergleiche und Berechnungswege auf Wunsch. | Modi „Einfach / Ausführlich / Analyse“, Karten ein-/ausblendbar |
| Privat | Nur lesender Zugriff. Messwerte werden nur mit Zustimmung aufbewahrt. Export und Löschen jederzeit. Daten werden nicht verkauft. | Einwilligung, Export, Kontolöschung, Datenschutzerklärung |

**Botschaft subtil statt laut:** Keine Icon-Kacheln mit „Einfach · Flexibel · Privat“, keine Superlative. Jede Szene zeigt einen Wert an einem konkreten Beispiel. Privatheit ist das letzte Argument vor dem CTA, sachlich formuliert.

**Textrahmen Landing (DE, Sie-Anrede; EN sinngemäß, nicht wörtlich):**

1. Hero: Headline „Ihre Solaranlage. Verständlich.“ Unterzeile „Was Ihre Anlage erzeugt, was Sie verbrauchen und was Ihnen das bringt – an einem Ort.“ CTA „Anlage verbinden“ (sobald die Anmeldung real ist; vorher ausgeblendet).
2. Einfach: „Schlüssel aus der Ampere.IQ-App einfügen. Mehr braucht es nicht.“
3. Alles an einem Ort: Energiefluss-Animation; „Sonne, Haus, Batterie und Netz in einer Ansicht.“
4. Flexibel: „Zuerst das Wichtigste. Details, wenn Sie sie wollen.“ (zeigt den Moduswechsel)
5. Privat: „Wir lesen Ihre Daten nur. Messwerte bewahren wir nur auf, wenn Sie zustimmen. Sie können alles exportieren und löschen. Ihre Daten verkaufen wir nicht.“
6. Footer: Impressum, Datenschutz, Sprache, „Unabhängiges Angebot, nicht von EKD.“

Feinschliff der Formulierungen ist erlaubt, wenn er kürzer und präziser wird. Neue Behauptungen nur, wenn das Produkt sie einhält.

**Nicht kommunizieren:** Preis, „kostenlos“, „werbefrei“, „kein Tracking“ (mit Blick auf ein mögliches werbefinanziertes Angebot in V2 nicht dauerhaft zusagbar), Entwicklungsstatus, „KI“, technische Begriffe.

**Monetarisierung (Richtung, nicht V1):** V2 sieht ein werbefreies Angebot für 0,99 €/Monat vor. V1 enthält weiterhin kein Billing, keine Werbung und keine vorbereiteten Billing-/Ad-Module (AGENTS.md). Die Botschaft „Privat“ muss mit V2 vereinbar bleiben; deshalb keine Zusagen zu Werbe- oder Trackingfreiheit. Ein eigenes ADR entscheidet vor V2 über Preis, Werbeform und Datenschutzfolgen.

## Alternativen

- Technische Positionierung („Energy Analytics“, KPIs): verfehlt die Zielgruppe.
- Preisargument („kostenlos“): nicht haltbar und lenkt vom Nutzen ab.
- Vier Werte als sichtbare Feature-Kacheln: austauschbar, wirkt generisch.

## Konsequenzen

TRD-002 L02 und TRD-004 S01 richten sich nach diesem ADR. Der Test auf verbotene Begriffe in den i18n-Katalogen wird um „kein Tracking“/„no tracking“ ergänzt. Seitentitel/Meta-Description: „Energy Dashboard – Ihre Solaranlage verständlich“.
