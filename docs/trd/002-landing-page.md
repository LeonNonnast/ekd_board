# TRD-002: Landingpage

Status: freigegeben 30.11.2026. Entscheidung: [ADR-004](../adr/004-landing-page.md). Basis: [TRD-001 R06](001-v1.md).

## Anforderungen

- **L01** `GET /` liefert die Landingpage ohne Login, ohne API-Aufruf, ohne Cookies außer technisch notwendigen.
- **L02** Sektionen: Hero mit CTA „Anmelden“ → `/app/login`; animierter Energiefluss (PV, Haus, Speicher, Netz) als SVG; Funktionen Live/Analyse/Speicher/Finanzen; Datenschutz (Live ohne Speicherung, Sync nur nach Einwilligung, Widerruf jederzeit); „kostenlos, werbefrei“; Hinweis „Erster Provider: EKD AMPERE.IQ“; Footer mit Impressum/Datenschutz.
- **L03** GSAP + ScrollTrigger für Einblend- und Szenenanimationen; Energiefluss mit animierten Linien. Bei `prefers-reduced-motion: reduce` keine Bewegung.
- **L04** DE/EN umschaltbar, Standard nach Browsersprache.
- **L05** Mobile-first, Tastatur, sichtbarer Fokus, Kontrast AA, semantisches HTML, Light/Dark.
- **L06** Keine externen CDNs/Fonts/Tracker; Assets aus dem Binary.
- **L07** Lighthouse (mobil) Performance/Accessibility/Best Practices ≥ 90 als Ziel.

## Akzeptanz

L01–L06 per E2E-/Komponententest bzw. Review nachgewiesen; L07 als Messwert in der Doku festhalten.
