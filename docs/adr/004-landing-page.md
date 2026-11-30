# ADR-004: Statische Landingpage mit GSAP-Animation

Status: angenommen, 30.11.2026.

## Kontext

TRD-001 R06 verlangt eine statische Landingpage. Der Nutzer wünscht „schlicht, modern, GSAP-animiert“, angelehnt an seine Projekte Hippocampus (scrollgesteuerte Szenen, `~/workspaces/private.nonnast.dev.hippocampus/src/hippocampus/static/landing.*`) und Cutoverly (klare Sektionen, Hero mit CTA).

## Entscheidung

- Die Landingpage ist Teil der Vue-SPA-Auslieferung, aber als **öffentliche, statisch ausgelieferte Route `/`** ohne API-Aufrufe; die App liegt unter `/app/…`. Rechtstexte unter `/impressum`, `/datenschutz` (DE/EN).
- Animation mit **GSAP** inkl. ScrollTrigger (seit 2025 komplett kostenfrei, auch kommerziell; Lizenz vor dem Pinnen prüfen und im Toolchain-ADR festhalten). Version exakt pinnen.
- Gestaltung: schlicht, viel Weißraum, eine Akzentfarbe (Energie/Sonne), Light/Dark über `prefers-color-scheme`, gut lesbare Systemschrift oder eine selbst gehostete Schrift (keine externen Font-CDNs wegen Datenschutz).
- Inhalt: Hero (Nutzen in einem Satz, CTA „Anmelden“), animierter Energiefluss PV → Haus/Speicher/Netz (SVG), Funktionen (Live, Analyse, Speicher, Finanzen), Datenschutz-Versprechen (Live ohne Speicherung, Sync nur mit Einwilligung), „kostenlos und werbefrei“, Footer mit Rechtstexten. DE/EN.
- `prefers-reduced-motion` respektieren (Animationen aus), keine Inhalte nur über Animation, WCAG 2.2 AA als Ziel, kein Tracking.

## Alternativen

CSS-only-Animationen: leichter, aber weniger Kontrolle über Scroll-Szenen. Eigene Landing-Technologie getrennt von der SPA: widerspricht dem Single Binary.

## Konsequenzen

GSAP ist eine zusätzliche Frontend-Abhängigkeit, die nur auf der Landingpage geladen wird (Code-Splitting).
