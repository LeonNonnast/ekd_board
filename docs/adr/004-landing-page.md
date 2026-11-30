# ADR-004: Statische Landingpage mit GSAP-Animation

Status: angenommen, 30.11.2026.

## Kontext

TRD-001 R06 verlangt eine statische Landingpage. Der Nutzer wünscht „schlicht, modern, GSAP-animiert“, angelehnt an seine Projekte Hippocampus (scrollgesteuerte Szenen, `~/workspaces/private.nonnast.dev.hippocampus/src/hippocampus/static/landing.*`) und Cutoverly (klare Sektionen, Hero mit CTA).

## Entscheidung

- Die Landingpage ist Teil der Vue-SPA-Auslieferung, aber als **öffentliche, statisch ausgelieferte Route `/`** ohne API-Aufrufe; die App liegt unter `/app/…`. Rechtstexte unter `/impressum`, `/datenschutz` (DE/EN).
- Animation mit **GSAP** inkl. ScrollTrigger (seit 2025 komplett kostenfrei, auch kommerziell; Lizenz vor dem Pinnen prüfen und im Toolchain-ADR festhalten). Version exakt pinnen.
- Gestaltung: schlicht, viel Weißraum, eine Akzentfarbe (Energie/Sonne), Light/Dark über `prefers-color-scheme`, gut lesbare Systemschrift oder eine selbst gehostete Schrift (keine externen Font-CDNs wegen Datenschutz).
- Inhalt gemäß Nutzerkorrektur vom 30.11.2026: präziser Hero in Sie-Anrede, schematischer Energiefluss, sachliche Datenverarbeitung, Footer mit Unabhängigkeitshinweis und vollständigen Rechtstexten DE/EN. Keine Kosten-/Werbeversprechen und keine Entwicklungsstatus. Unfertige Funktionen und Anmelde-CTAs ausgeblendet; `/app/login` zeigt bis zur echten Anmeldung ebenfalls die Landingpage. Keine Links auf noch fehlende Beispielseiten.
- Konto, Einstellungen und Sitzungen werden serverseitig gespeichert; nur Messdaten und Keys im LIVE-Modus ohne dauerhafte Speicherung. Optionale Aufbewahrung benötigt separate Einwilligung.
- `prefers-reduced-motion` respektieren (Animationen aus), keine Inhalte nur über Animation, WCAG 2.2 AA als Ziel, kein Tracking.

## Alternativen

CSS-only-Animationen: leichter, aber weniger Kontrolle über Scroll-Szenen. Eigene Landing-Technologie getrennt von der SPA: widerspricht dem Single Binary.

## Konsequenzen

GSAP ist eine zusätzliche Frontend-Abhängigkeit, die nur auf der Landingpage geladen wird (Code-Splitting).

Änderungsvermerk 30.11.2026: Nutzerkorrektur ersetzt die frühere CTA-/Marketingvorgabe. Konsequenz: bis P3-T3 keine Anmeldung von der Landingpage erreichbar; keine zusätzlichen Abhängigkeiten.
