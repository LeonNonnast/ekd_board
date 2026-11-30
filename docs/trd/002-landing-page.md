# TRD-002: Landingpage

Status: freigegeben 30.11.2026. Entscheidung: [ADR-004](../adr/004-landing-page.md). Basis: [TRD-001 R06](001-v1.md).

## Anforderungen

- **L01** `GET /` liefert die Landingpage ohne Login, ohne API-Aufruf, ohne Cookies außer technisch notwendigen.
- **L02** Texte nach [ADR-015](../adr/015-positionierung-und-botschaft.md): Hero, Schlüsselzugang, schematischer Energiefluss, Jetzt/Verlauf/Batterie/Geld, aktuelle Datenverarbeitung; DE in Sie-Anrede. Keine Anmelde-Links bis zur funktionsfähigen Anmeldung; `/app/login` leitet auf `/` um. Footer mit Impressum, Datenschutz, Sprache und Unabhängigkeitshinweis. Keine Preisversprechen, Entwicklungsnotizen oder Platzhalter. Rechtstexte beschreiben ausschließlich die aktuelle Website.
- **L03** GSAP + ScrollTrigger für Einblend- und Szenenanimationen; Energiefluss mit animierten Linien. Bei `prefers-reduced-motion: reduce` keine Bewegung.
- **L04** DE/EN umschaltbar, Standard nach Browsersprache.
- **L05** Mobile-first, Tastatur, sichtbarer Fokus, Kontrast AA, semantisches HTML, Light/Dark.
- **L06** Keine externen CDNs/Fonts/Tracker; Assets aus dem Binary.
- **L07** Lighthouse (mobil) Performance/Accessibility/Best Practices ≥ 90 als Ziel.

## Akzeptanz

L01–L06 per E2E-/Komponententest bzw. Review nachgewiesen; L07 als Messwert in der Doku festhalten.
