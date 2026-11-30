import { createI18n } from "vue-i18n";
export const messages = {
  de: {
    skip: "Zum Inhalt",
    language: "Sprache",
    privacy: "Datenschutz",
    imprint: "Impressum",
    kicker: "EKD AMPERE.IQ",
    headline: "Ihre Solaranlage. Verständlich.",
    intro:
      "Was Ihre Anlage erzeugt, was Sie verbrauchen und was Ihnen das bringt – an einem Ort.",
    simpleTitle:
      "Schlüssel aus der Ampere.IQ-App einfügen. Mehr braucht es nicht.",
    togetherTitle: "Sonne, Haus, Batterie und Netz in einer Ansicht.",
    flexibleTitle: "Zuerst das Wichtigste. Details, wenn Sie sie wollen.",
    flexibleDetails:
      "Die Ansicht lässt sich von Einfach auf Ausführlich oder Analyse umstellen. Karten können Sie einzeln ein- und ausblenden.",
    privatePromise:
      "Wir lesen Ihre Daten nur. Messwerte bewahren wir nur auf, wenn Sie zustimmen. Sie können alles exportieren und löschen. Ihre Daten verkaufen wir nicht.",
    illustration: "Schematischer Energiefluss. Keine Live-Daten.",
    pv: "Sonne",
    house: "Haus",
    battery: "Batterie",
    grid: "Netz",
    diagram: "Energiefluss im Haus",
    privateTitle: "Welche Daten verarbeitet werden",
    livePrivacy:
      "Beim Aufruf dieser Seite verarbeitet der Server technische Verbindungsdaten. Es werden keine Anlagendaten bei EKD abgerufen.",
    syncPrivacy:
      "Bei einer Anmeldung werden Konto, Einstellungen und Sitzungen auf unseren Servern gespeichert. Messdaten und Schlüssel werden nur mit gesonderter Einwilligung dauerhaft aufbewahrt.",
    privacyDetails: "Details zur Datenverarbeitung",
    independent: "Unabhängiges Angebot, nicht von EKD.",
    back: "Zur Startseite",
    missing: "Seite nicht gefunden",
    imprintSections: [
      {
        title: "Anbieter",
        text: "Leon Nonnast, Kreuzweg 3, 27798 Hude, Deutschland.",
      },
      { title: "Kontakt", text: "E-Mail: moin(at)nonnast(dot)dev" },
      {
        title: "Verantwortlich für den Inhalt",
        text: "Leon Nonnast, Kreuzweg 3, 27798 Hude, Deutschland. Dieses Angebot ist unabhängig von EKD. EKD AMPERE.IQ ist die Bezeichnung des unterstützten Anbieters.",
      },
    ],
    privacySections: [
      {
        title: "Verantwortlicher",
        text: "Leon Nonnast, Kreuzweg 3, 27798 Hude, Deutschland. E-Mail: moin(at)nonnast(dot)dev. Stand: 30.11.2026.",
      },
      {
        title: "Öffentliche Seiten und Server-Logs",
        text: "Beim Seitenaufruf erhält der Hostinganbieter technische Verbindungsdaten, insbesondere IP-Adresse und Zeitpunkt. Die Anwendung protokolliert Anfrage-ID, HTTP-Methode und Dauer zur Fehleranalyse und Absicherung. Schlüssel, Anfrageinhalte, Query-Parameter und Cookies gehören nicht in diese Logs. Rechtsgrundlage ist Art. 6 Abs. 1 lit. f DSGVO: das berechtigte Interesse am sicheren Betrieb. Öffentliche Seiten setzen kein Sitzungs-Cookie und rufen keine Anlagendaten ab.",
      },
      {
        title: "Hosting und Datenbank",
        text: "Anwendung und PostgreSQL-Datenbank werden bei Railway Corporation (USA) betrieben. Railway verarbeitet Daten als Hostingdienstleister. Bei Zugriffen aus Drittländern gelten die im Railway Data Processing Addendum beschriebenen Übermittlungsregeln, einschließlich EU-Standardvertragsklauseln. Informationen zum Anbieter und seinen Unterauftragnehmern finden Sie in den unten verlinkten Railway-Dokumenten.",
      },
      {
        title: "Anmeldung, Konto und Einstellungen",
        text: "Wenn Sie sich mit Ihrem EKD-Schlüssel anmelden, verarbeitet unser Server den Schlüssel und fragt Ihre berechtigten Anlagen bei EKD ab. Konto, Anlagenzuordnung, Einstellungen und Sitzungen werden auf unseren Servern gespeichert. Grundlage ist Art. 6 Abs. 1 lit. b DSGVO zur Bereitstellung der angeforderten Analyse. Der Schlüssel wird verschlüsselt im Serverspeicher gehalten, längstens für die Sitzung; ein Serverneustart beendet diese Verfügbarkeit. Im Modus Nur anschauen werden Schlüssel und Messdaten nicht dauerhaft gespeichert. EKD erhält den Schlüssel zur Authentifizierung und die zum Abruf erforderlichen Anlagen- und Zeitangaben.",
      },
      {
        title: "Technisch notwendiges Sitzungs-Cookie",
        text: "Bei der Anmeldung dient ein Secure-/HttpOnly-Cookie der Zuordnung Ihrer Sitzung. Es ist technisch notwendig (§ 25 Abs. 2 Nr. 2 TDDDG); die personenbezogene Verarbeitung beruht auf Art. 6 Abs. 1 lit. b DSGVO. Eine Sitzung endet nach 12 Stunden ohne Nutzeraktivität, spätestens nach 7 Tagen oder beim Abmelden. Automatische Aktualisierungen verlängern die Leerlauffrist nicht.",
      },
      {
        title: "Optionale Datenaufbewahrung",
        text: "Nur mit Ihrer gesonderten Einwilligung nach Art. 6 Abs. 1 lit. a DSGVO speichern wir Messdaten und einen verschlüsselten Schlüssel dauerhaft in PostgreSQL. Zweck, Datenumfang, Abruffrequenz und Aufbewahrungsfrist werden vor der Einwilligung angezeigt. Sie können die Einwilligung jederzeit mit Wirkung für die Zukunft widerrufen. Der Widerruf stoppt weitere Abrufe und löscht den hinterlegten Schlüssel. Abmelden allein beendet diese Einwilligung nicht.",
      },
      {
        title: "Speicherdauer, Export und Löschung",
        text: "Kontodaten und Einstellungen werden für die Nutzung des Kontos aufbewahrt, bis Sie deren Löschung verlangen. Sitzungen verfallen nach den oben genannten Fristen; temporäre Schlüssel werden bei Ablauf oder Abmeldung entfernt. Für Messdaten gilt die bei Einwilligung angezeigte Frist. Sie können Export und Löschung Ihrer personenbezogenen Daten über die Kontaktadresse verlangen. Technische Logs und Sicherungskopien unterliegen den betrieblichen Löschfristen des Hostings; Auskunft zu den für Sie relevanten Fristen erhalten Sie dort ebenfalls. Gesetzlich erforderliche Aufbewahrung bleibt auf ihren Zweck beschränkt.",
      },
      {
        title: "Ihre Rechte",
        text: "Sie haben nach Maßgabe der DSGVO das Recht auf Auskunft (Art. 15), Berichtigung (Art. 16), Löschung (Art. 17), Einschränkung (Art. 18) und Datenübertragbarkeit (Art. 20). Sie können Einwilligungen jederzeit widerrufen (Art. 7 Abs. 3), ohne die Rechtmäßigkeit der bisherigen Verarbeitung zu berühren. Gegen Verarbeitungen auf Grundlage berechtigter Interessen können Sie aus Gründen Ihrer besonderen Situation Widerspruch einlegen (Art. 21). Sie können sich bei einer Datenschutzaufsichtsbehörde beschweren (Art. 77), insbesondere beim Landesbeauftragten für den Datenschutz Niedersachsen, Prinzenstraße 5, 30159 Hannover, Deutschland, poststelle(at)lfd.niedersachsen(dot)de. Die Bereitstellung des Schlüssels ist für den Anlagenabruf erforderlich; die optionale Aufbewahrung ist freiwillig. Es gibt keine automatisierten Entscheidungen oder Profiling.",
      },
    ],
    sources: "Quellen und Anbieterinformationen",
  },
  en: {
    skip: "Skip to content",
    language: "Language",
    privacy: "Privacy",
    imprint: "Legal notice",
    kicker: "EKD AMPERE.IQ",
    headline: "Your solar system. Made clear.",
    intro:
      "What your system generates, what you use and what you gain – all in one place.",
    simpleTitle: "Paste your key from the Ampere.IQ app. That is all it takes.",
    togetherTitle: "Sun, home, battery and grid in one view.",
    flexibleTitle: "The essentials first. Details when you want them.",
    flexibleDetails:
      "Switch between Simple, Detailed and Analysis views. Choose which cards to show or hide.",
    privatePromise:
      "We only read your data. We retain measurements only with your consent. You can export and delete everything. We do not sell your data.",
    illustration: "Schematic energy flow. No live data.",
    pv: "Sun",
    house: "Home",
    battery: "Battery",
    grid: "Grid",
    diagram: "Energy flow at home",
    privateTitle: "How data is processed",
    livePrivacy:
      "When you visit this page, the server processes technical connection data. No installation data is requested from EKD.",
    syncPrivacy:
      "When you sign in, your account, settings and sessions are stored on our servers. Measurements and keys are retained persistently only with separate consent.",
    privacyDetails: "Data processing details",
    independent: "Independent service, not operated by EKD.",
    back: "Back to home",
    missing: "Page not found",
    imprintSections: [
      {
        title: "Operator",
        text: "Leon Nonnast, Kreuzweg 3, 27798 Hude, Germany.",
      },
      { title: "Contact", text: "Email: moin(at)nonnast(dot)dev" },
      {
        title: "Responsible for content",
        text: "Leon Nonnast, Kreuzweg 3, 27798 Hude, Germany. This service is independent of EKD. EKD AMPERE.IQ names the supported provider.",
      },
    ],
    privacySections: [
      {
        title: "Controller",
        text: "Leon Nonnast, Kreuzweg 3, 27798 Hude, Germany. Email: moin(at)nonnast(dot)dev. Effective: 30 November 2026.",
      },
      {
        title: "Public pages and server logs",
        text: "When you visit, the hosting provider receives technical connection data, including your IP address and time of access. The application logs request ID, HTTP method and duration for troubleshooting and security. Keys, request bodies, query parameters and cookies must be excluded from logs. The legal basis is Article 6(1)(f) GDPR: our legitimate interest in secure operation. Public pages do not set a session cookie or request installation data.",
      },
      {
        title: "Hosting and database",
        text: "The application and PostgreSQL database are hosted by Railway Corporation (USA). Railway processes data as a hosting provider. Access from third countries is subject to the transfer terms described in Railway’s Data Processing Addendum, including EU Standard Contractual Clauses. The Railway documents linked below provide information about the provider and its subprocessors.",
      },
      {
        title: "Sign-in, account and settings",
        text: "If you sign in with your EKD key, our server processes the key and requests your authorised installations from EKD. Your account, installation assignments, settings and sessions are stored on our servers. The legal basis is Article 6(1)(b) GDPR to provide the requested analysis. The key is held encrypted in server memory for at most the session duration; restarting the server ends its availability. In viewing mode, keys and measurements are not stored persistently. EKD receives the key for authentication and the installation and time parameters needed for retrieval.",
      },
      {
        title: "Necessary session cookie",
        text: "At sign-in, a Secure/HttpOnly cookie identifies your session. It is technically necessary under section 25(2)(2) TDDDG; personal data processing is based on Article 6(1)(b) GDPR. A session ends after 12 hours without user activity, after at most 7 days, or on sign-out. Automatic updates do not extend the idle period.",
      },
      {
        title: "Optional data retention",
        text: "Only with your separate consent under Article 6(1)(a) GDPR do we retain measurements and an encrypted key persistently in PostgreSQL. Purpose, data scope, retrieval frequency and retention period are shown before you consent. You may withdraw consent at any time for the future. Withdrawal stops retrieval and deletes the stored key. Signing out alone does not withdraw consent.",
      },
      {
        title: "Retention, export and deletion",
        text: "Account data and settings are retained for use of the account until you request deletion. Sessions expire as described above; temporary keys are removed on expiry or sign-out. Measurements follow the retention period shown when you consent. You may request export and deletion of your personal data using the contact address. Technical logs and backups follow the hosting service’s operational deletion periods; you may also request information about the periods relevant to you at that address. Any legally required retention remains limited to its purpose.",
      },
      {
        title: "Your rights",
        text: "Subject to the GDPR, you have rights of access (Article 15), rectification (16), erasure (17), restriction (18) and portability (20). You may withdraw consent at any time (Article 7(3)), without affecting the lawfulness of earlier processing. You may object to processing based on legitimate interests on grounds relating to your particular situation (Article 21). You may complain to a supervisory authority (Article 77), including the Lower Saxony Commissioner for Data Protection, Prinzenstraße 5, 30159 Hannover, Germany, poststelle(at)lfd.niedersachsen(dot)de. Providing a key is necessary to retrieve installation data; optional retention is voluntary. There is no automated decision-making or profiling.",
      },
    ],
    sources: "Sources and provider information",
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
