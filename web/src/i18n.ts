import { createI18n } from "vue-i18n";
export const messages = {
  de: {
    skip: "Zum Inhalt",
    login: "Anmelden",
    features: "Funktionen",
    privacy: "Datenschutz",
    imprint: "Impressum",
    language: "Sprache",
    kicker: "Deine Energie. Dein Überblick.",
    headline: "Verstehe, wohin deine Energie fließt.",
    intro:
      "Sonne, Haus und Speicher im Zusammenspiel. Ein klarer Blick auf deine Anlage – ohne Ablenkung.",
    free: "Kostenlos und werbefrei.",
    provider: "Erster geplanter Provider: EKD AMPERE.IQ",
    development: "In Entwicklung · Anmeldung folgt",
    explore: "Energie verstehen",
    illustration:
      "Schematischer Energiefluss von der Photovoltaik zu Haus, Speicher und Netz. Keine Live-Daten.",
    pv: "Photovoltaik",
    house: "Haus",
    battery: "Speicher",
    grid: "Netz",
    diagram: "Ein System. Alles verbunden.",
    featureKicker: "Weniger Rätsel. Mehr Überblick.",
    featureTitle: "Deine Anlage, verständlich.",
    planned: "Geplant für V1",
    liveTitle: "Live",
    liveText:
      "Erzeugung und Verbrauch auf einen Blick. Nur wenn du hinschaust.",
    analysisTitle: "Analyse",
    analysisText:
      "Zeiträume vergleichen. Datenlücken erkennen. Energie verstehen.",
    batteryTitle: "Speicher",
    batteryText: "Laden, Entladen und Ladezustand nachvollziehen.",
    financeTitle: "Finanzen",
    financeText:
      "Bezug und Einspeisung mit deinen zeitgültigen Tarifen einordnen.",
    privateKicker: "Deine Daten bleiben deine Sache.",
    privateTitle: "Bewusst privat.",
    livePrivacy:
      "Im geplanten Live-Modus speichern wir weder deinen API-Key noch deine Energiedaten dauerhaft.",
    syncPrivacy:
      "Sync nur nach gesonderter Einwilligung. Du bestimmst den Umfang und kannst jederzeit widerrufen.",
    tracking: "Kein Tracking. Keine Werbung. Keine externen Schriftarten.",
    closing: "Mehr Klarheit für deine Energie.",
    back: "Zur Startseite",
    loginTitle: "Anmeldung folgt",
    loginText:
      "Die sichere Verbindung zu EKD AMPERE.IQ wird noch vorbereitet. Bitte gib hier noch keinen API-Key ein.",
    key: "API-Key",
    unavailable: "Noch nicht verfügbar",
    draft: "Entwurf – nicht rechtlich freigegeben",
    imprintText:
      "Anbieter: [Name ergänzen]. Anschrift: [ladungsfähige Anschrift ergänzen]. Kontakt: [E-Mail ergänzen]. Verantwortliche Person und gesetzliche Pflichtangaben vor Veröffentlichung vervollständigen.",
    privacyText:
      "Verantwortlich: [Name und Kontakt ergänzen]. Diese Vorschauseite setzt keine Cookies und fragt keine Energiedaten ab. Beim Hosting können technische Verbindungsdaten verarbeitet werden. Hostinganbieter, Rechtsgrundlagen, Empfänger, Speicherdauer, Betroffenenrechte und Aufsichtsbehörde müssen vor Veröffentlichung geprüft und ergänzt werden.",
    missing: "Seite nicht gefunden",
  },
  en: {
    skip: "Skip to content",
    login: "Sign in",
    features: "Features",
    privacy: "Privacy",
    imprint: "Legal notice",
    language: "Language",
    kicker: "Your energy. Your overview.",
    headline: "Understand where your energy goes.",
    intro:
      "Solar, home and battery, working together. A clear view of your system, without distractions.",
    free: "Free and ad-free.",
    provider: "First planned provider: EKD AMPERE.IQ",
    development: "In development · Sign-in coming soon",
    explore: "Understand your energy",
    illustration:
      "Schematic energy flow from solar panels to home, battery and grid. No live data.",
    pv: "Solar panels",
    house: "Home",
    battery: "Battery",
    grid: "Grid",
    diagram: "One system. All connected.",
    featureKicker: "Less guesswork. More insight.",
    featureTitle: "Your system, made clear.",
    planned: "Planned for V1",
    liveTitle: "Live",
    liveText:
      "Generation and consumption at a glance. Only while you are watching.",
    analysisTitle: "Analysis",
    analysisText: "Compare periods. Identify gaps. Understand your energy.",
    batteryTitle: "Battery",
    batteryText: "Follow charging, discharging and state of charge.",
    financeTitle: "Finances",
    financeText:
      "Understand imports and exports using your time-based tariffs.",
    privateKicker: "Your data is your business.",
    privateTitle: "Private by design.",
    livePrivacy:
      "In the planned live mode, neither your API key nor your energy data is stored persistently.",
    syncPrivacy:
      "Sync requires separate consent. You choose the scope and can revoke it at any time.",
    tracking: "No tracking. No advertising. No external fonts.",
    closing: "A clearer view of your energy.",
    back: "Back to home",
    loginTitle: "Sign-in coming soon",
    loginText:
      "The secure connection to EKD AMPERE.IQ is being prepared. Please do not enter an API key here yet.",
    key: "API key",
    unavailable: "Not available yet",
    draft: "Draft – pending legal approval",
    imprintText:
      "Operator: [add name]. Address: [add service address]. Contact: [add email]. Complete the responsible person and mandatory legal information before publication.",
    privacyText:
      "Controller: [add name and contact]. This preview sets no cookies and requests no energy data. Hosting may process technical connection data. The hosting provider, legal bases, recipients, retention, data subject rights and supervisory authority must be reviewed and added before publication.",
    missing: "Page not found",
  },
};
export function makeI18n(
  locale = typeof navigator !== "undefined" &&
  navigator.language.toLowerCase().startsWith("de")
    ? "de"
    : "en",
) {
  return createI18n({ legacy: false, locale, fallbackLocale: "en", messages });
}
