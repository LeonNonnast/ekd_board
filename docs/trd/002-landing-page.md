# TRD-002: Landingpage

Status: freigegeben 30.11.2026. Entscheidung: [ADR-004](../adr/004-landing-page.md). Basis: [TRD-001 R06](001-v1.md).

## Anforderungen

- **L01** `GET /` liefert die Landingpage ohne Login, ohne API-Aufruf, ohne Cookies außer technisch notwendigen.
- **L02** Kernversprechen und Szenen 1–6 gemäß [ADR-015](../adr/015-positionierung-und-botschaft.md), vollständig DE/EN: Hero „Ihre Solaranlage. Verständlich.“ mit ADR-Unterzeile; Schlüssel aus der Ampere.IQ-App; Sonne, Haus, Batterie und Netz in einer Ansicht mit schematischem Energiefluss; zuerst das Wichtigste, Details auf Wunsch; nur lesender Zugriff, Messwertaufbewahrung nur mit Zustimmung, Export/Löschung und kein Datenverkauf; Footer mit Impressum, Datenschutz, Sprache und „Unabhängiges Angebot, nicht von EKD.“. Titel und Meta-Description: „Energy Dashboard – Ihre Solaranlage verständlich“. CTA „Anlage verbinden“ erst bei echter Anmeldung; vorher ausgeblendet, `/app/login` ohne Formular als Landingpage. Keine sichtbaren Preis-/Kosten-/Werbe-/Trackingfreiheitsversprechen, Entwicklungsstatus oder inaktiven Bedienelemente. Konto/Einstellungen/Sitzungen serverseitig; dauerhafte Messdaten-/Keyaufbewahrung nur nach separater Einwilligung.
- **L03** GSAP + ScrollTrigger für Einblend- und Szenenanimationen; Energiefluss mit animierten Linien. Bei `prefers-reduced-motion: reduce` keine Bewegung.
- **L04** DE/EN umschaltbar, Standard nach Browsersprache.
- **L05** Mobile-first, Tastatur, sichtbarer Fokus, Kontrast AA, semantisches HTML, Light/Dark.
- **L06** Keine externen CDNs/Fonts/Tracker; Assets aus dem Binary.
- **L07** Lighthouse (mobil) Performance/Accessibility/Best Practices ≥ 90 als Ziel.

L02 ersetzt am 30.11.2026 durch ausdrückliche Nutzerkorrektur. L05 ergänzt: Touch-Ziele mindestens 48 px, Safe-Area-Innenabstände, kein horizontaler Überlauf; Screenshots bei 360/768/1280 px sowie iPhone-/Pixel-Geräteprofilen. App-Hauptnavigation künftig unten; öffentliche Informationsseiten brauchen keine App-Navigation.

## Akzeptanz

L01–L06 per E2E-/Komponententest bzw. Review nachgewiesen; L07 als Messwert in der Doku festhalten.
