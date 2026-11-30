import { createI18n } from "vue-i18n";
export const messages = {
  de: {
    ui: {
      atLeast: "mindestens",
      noReading: "kein Messwert",
      connected: "Die Verbindung ist wieder verfügbar.",
      statusLabel: "Verbindung und Abruf",
      countdown: "Nächster Versuch in etwa {minutes} Minuten.",
      explain: "Wie wird das berechnet?",
      meaning: "Was heißt das?",
      calculation: "Wie wird das berechnet?",
      completeness: "Wie vollständig?",
      period: "Zeitraum",
      timeZone: "Zeitzone",
      dataAsOf: "Datenstand",
      version: "Berechnungsversion",
      problem: "Abruf nicht möglich",
      loading: "Werte werden geladen",
      slow: "Das Laden dauert etwas länger.",
      theme: "Darstellung",
      light: "Hell",
      dark: "Dunkel",
      auto: "Automatisch",
      installation: "Anlage",
      rename: "Umbenennen",
      navigation: "Hauptnavigation",
      nav: { jetzt: "Jetzt", verlauf: "Verlauf", geld: "Geld", mehr: "Mehr" },
      status: {
        offline:
          "Sie sind offline. Sobald Sie wieder verbunden sind, geht es weiter.",
        provider: "Die Server von EKD antworten gerade nicht.",
        limited: "EKD begrenzt die Abfragen.",
        stale: "Die angezeigten Werte sind nicht mehr aktuell.",
        keyExpiring:
          "Ihr Schlüssel läuft bald ab. Erstellen Sie einen neuen in der Ampere.IQ-App.",
        retentionPaused: "Das Aufbewahren Ihrer Messwerte ist pausiert.",
      },
      story: "Bausteine",
      sample: "Solarstrom wurde erzeugt.",
      definition: "Hier sehen Sie den erzeugten Solarstrom.",
      method: "Die gemeldeten Energiemengen werden zusammengezählt.",
      complete: "Vollständig",
      partial: "Für zwei Stunden fehlen Messwerte.",
      support: "Hilfe",
      storage:
        "Konto, Einstellungen und Sitzungen liegen auf unseren Servern. Messwerte bewahren wir nur mit Ihrer Einwilligung auf.",
    },
    connect: "Anlage verbinden",
    example: "Erst mal ein Beispiel ansehen",
    faqTitle: "Häufige Fragen",
    faqKey: "Was ist der Schlüssel?",
    faqKeyText:
      "Der Schlüssel erlaubt uns, Ihre Anlagendaten bei EKD zu lesen.",
    faqControl: "Kann das Angebot meine Anlage verstellen?",
    faqControlText: "Nein. Der Zugriff liest ausschließlich Daten.",
    faqStorage: "Was wird gespeichert?",
    faqStorageText:
      "Konto, Einstellungen und Sitzungen liegen auf unseren Servern. Messwerte bewahren wir nur mit Ihrer Einwilligung auf.",
    auth: {
      support: "Details für den Support",
      supportCode: "Kennung",
      supportRequest: "Anfragenummer",
      supportTime: "Zeitpunkt",
      copySupport: "Details kopieren",
      copiedSupport: "Details kopiert.",
      copyFallback: "Markieren und kopieren Sie die Details.",
      title: "Anmelden",
      key: "Ihr Schlüssel",
      signIn: "Anmelden",
      help: "Hilfe zur Anmeldung",
      close: "Schließen",
      show: "Schlüssel anzeigen",
      hide: "Schlüssel verbergen",
      paste: "Einfügen",
      pasteFallback:
        "Tippen Sie lange ins Feld und wählen Sie „Einfügen“. Am Computer: Strg+V oder ⌘V.",
      helpTitle: "So verbinden Sie Ihre Anlage",
      getKey: "Schlüssel holen · 1 von 2",
      insertKey: "Schlüssel einfügen · 2 von 2",
      onDevice: "Ist die Ampere.IQ-App auf diesem Gerät?",
      yes: "Ja, auf diesem Gerät",
      otherDevice: "Nein, auf einem anderen Gerät",
      step1: "Öffnen Sie die Ampere.IQ-App (ab Version 1.21.1).",
      step2: "Öffnen Sie „Mehr → Konfiguration API-Zugang“.",
      step3: "Erstellen Sie dort Ihren Schlüssel und kopieren Sie ihn.",
      imageAlt:
        "Textanleitung: In der Ampere.IQ-App unter Mehr die Konfiguration API-Zugang öffnen.",
      cannotFind: "Ich finde den Menüpunkt nicht",
      cannotFindText:
        "Prüfen Sie die App-Version. Die Anleitung gilt ab 1.21.1. Bei fehlendem Zugang hilft der EKD-Kundenservice.",
      haveKey: "Ich habe meinen Schlüssel schon",
      copied: "Ich habe den Schlüssel kopiert",
      qrTitle: "Am Handy öffnen",
      qrAlt: "QR-Code zur öffentlichen Anmeldeseite, ohne persönliche Daten.",
      qrText:
        "Scannen Sie den Code mit Ihrem Handy. Die Anmeldung öffnet sich dort.",
      bridge:
        "Für die Anmeldung am Computer übertragen Sie den Schlüssel selbst, etwa mit Ihrem Passwort-Manager. Löschen Sie danach ungeschützte Kopien.",
      trustRead: "Wir lesen Ihre Anlagendaten. Wir steuern Ihre Anlage nicht.",
      trustKey:
        "Beim Anschauen bleibt Ihr Schlüssel nur vorübergehend verschlüsselt im Serverspeicher.",
      trustData:
        "Konto, Einstellungen und Sitzungen speichern wir auf unseren Servern. Messwerte nur mit Ihrer Einwilligung.",
      phishing: "Wir fragen nie per E-Mail oder Telefon nach Ihrem Schlüssel.",
      welcome:
        "Bitte melden Sie sich erneut an. Ihr Schlüssel wird nur vorübergehend im Serverspeicher gehalten.",
      passwordManager:
        "Ihr Passwort-Manager kann den Schlüssel für Sie einfügen.",
      format:
        "Das sieht noch nicht wie ein Schlüssel aus. Kopieren Sie den vollständigen Schlüssel aus der App.",
      invalid:
        "Dieser Schlüssel funktioniert leider nicht. Vielleicht wurde er nicht vollständig kopiert oder in der App ersetzt.",
      expiredKey:
        "Ihr Schlüssel ist abgelaufen. Erstellen Sie in der App einen neuen.",
      forbidden:
        "Ihr Schlüssel darf diese Daten nicht lesen. Erstellen Sie einen neuen Schlüssel. Bei Bedarf hilft der EKD-Kundenservice.",
      noInstallation:
        "Mit diesem Schlüssel ist keine Anlage verknüpft. Ist es der Schlüssel aus Ihrem eigenen App-Konto?",
      revoked: "Diese Anlage ist mit Ihrem Schlüssel nicht mehr sichtbar.",
      providerLimit:
        "EKD begrenzt die Abfragen. Nächster Versuch in etwa {minutes} Minuten.",
      loginLimit:
        "Zum Schutz vor Missbrauch ist die Anmeldung kurz pausiert. Versuchen Sie es in {minutes} Minuten wieder.",
      unavailable:
        "Die Server von EKD antworten gerade nicht. Bitte versuchen Sie es später erneut.",
      conflict:
        "Wir können diesen Schlüssel keinem einzelnen Konto zuordnen. Gespeicherte Daten und Einstellungen bleiben gesperrt.",
      continuity:
        "Für gespeicherte Daten bestätigen Sie den Schlüsselwechsel in Ihrer bisherigen Anmeldung.",
      mismatch: "Dieser Schlüssel gehört zu einem anderen Konto.",
      origin:
        "Die Anmeldung konnte nicht bestätigt werden. Laden Sie die Seite neu.",
      notFound: "Diese Anlage ist nicht verfügbar.",
      unknown:
        "Die Anfrage konnte nicht abgeschlossen werden. Bitte versuchen Sie es erneut.",
      otherKey: "Anderen Schlüssel einfügen",
      openHelp: "Anleitung öffnen",
      wait: "Bitte warten",
      retry: "Erneut versuchen",
      reload: "Seite neu laden",
      viewCurrent: "Aktuelle Werte ansehen",
      progress: "Anmeldung läuft",
      sending: "Schlüssel senden",
      checking: "Berechtigte Anlagen prüfen",
      opening: "Anlage öffnen",
      slow: "Die Prüfung bei EKD dauert noch. Sie können warten oder abbrechen.",
      verySlow:
        "EKD antwortet weiterhin nicht. Sie können abbrechen und es später erneut versuchen.",
      cancel: "Abbrechen",
      cancelled: "Anmeldung abgebrochen.",
      offline: "Sie sind offline. Prüfen Sie Ihre Internetverbindung.",
      choose: "Welche Anlage möchten Sie ansehen?",
      system: "Anlage {number}",
      noReadings: "Gerade keine Werte",
      connected: "Anlage verbunden",
      now: "Jetzt",
      changeSystem: "Anlage wechseln",
      backToLogin: "Zur Anmeldung",
    },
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
    ui: {
      atLeast: "at least",
      noReading: "no reading",
      connected: "The connection is available again.",
      statusLabel: "Connection and readings",
      countdown: "Next attempt in about {minutes} minutes.",
      explain: "How is this calculated?",
      meaning: "What does this mean?",
      calculation: "How is this calculated?",
      completeness: "How complete is it?",
      period: "Period",
      timeZone: "Time zone",
      dataAsOf: "Data updated",
      version: "Calculation version",
      problem: "Unable to fetch readings",
      loading: "Loading readings",
      slow: "Loading is taking a little longer.",
      theme: "Appearance",
      light: "Light",
      dark: "Dark",
      auto: "Automatic",
      installation: "System",
      rename: "Rename",
      navigation: "Main navigation",
      nav: { jetzt: "Now", verlauf: "History", geld: "Money", mehr: "More" },
      status: {
        offline: "You are offline. Readings will resume when you reconnect.",
        provider: "The EKD servers are not responding at the moment.",
        limited: "EKD limits requests.",
        stale: "The displayed readings are no longer current.",
        keyExpiring:
          "Your key expires soon. Create a new one in the Ampere.IQ app.",
        retentionPaused: "Keeping your measurements is paused.",
      },
      story: "Components",
      sample: "of solar power generated.",
      definition: "This is the solar energy generated.",
      method: "The reported energy amounts are added together.",
      complete: "Complete",
      partial: "Two hours of readings are missing.",
      support: "Help",
      storage:
        "Your account, settings and sign-in records are stored on our servers. We keep measurements only with your consent.",
    },
    connect: "Connect your system",
    example: "View an example first",
    faqTitle: "Common questions",
    faqKey: "What is the key?",
    faqKeyText: "The key lets us read your system data from EKD.",
    faqControl: "Can this service change my system?",
    faqControlText: "No. Access is read-only.",
    faqStorage: "What is stored?",
    faqStorageText:
      "Your account, settings and sign-ins are stored on our servers. We retain measurements only with your consent.",
    auth: {
      support: "Support details",
      supportCode: "Reference",
      supportRequest: "Request reference",
      supportTime: "Time",
      copySupport: "Copy details",
      copiedSupport: "Details copied.",
      copyFallback: "Select and copy the details.",
      title: "Sign in",
      key: "Your key",
      signIn: "Sign in",
      help: "Sign-in help",
      close: "Close",
      show: "Show key",
      hide: "Hide key",
      paste: "Paste",
      pasteFallback:
        "Touch and hold the field, then choose “Paste”. On a computer: Ctrl+V or ⌘V.",
      helpTitle: "Connect your system",
      getKey: "Get your key · 1 of 2",
      insertKey: "Paste your key · 2 of 2",
      onDevice: "Is the Ampere.IQ app on this device?",
      yes: "Yes, on this device",
      otherDevice: "No, on another device",
      step1: "Open the Ampere.IQ app (version 1.21.1 or later).",
      step2: "Open “Mehr → Konfiguration API-Zugang”.",
      step3: "Create your key there and copy it.",
      imageAlt:
        "Text instructions: In the Ampere.IQ app, open Konfiguration API-Zugang under Mehr.",
      cannotFind: "I cannot find the menu item",
      cannotFindText:
        "Check your app version. These instructions apply from 1.21.1. Contact EKD customer service if access is missing.",
      haveKey: "I already have my key",
      copied: "I have copied the key",
      qrTitle: "Open on your phone",
      qrAlt: "QR code for the public sign-in page, without personal data.",
      qrText: "Scan the code with your phone. The sign-in page opens there.",
      bridge:
        "To sign in on your computer, transfer the key yourself, for example with your password manager. Then delete unprotected copies.",
      trustRead: "We read your system data. We do not control your system.",
      trustKey:
        "While viewing, your key is held temporarily in encrypted server memory.",
      trustData:
        "Your account, settings and sign-ins are stored on our servers. Measurements are retained only with your consent.",
      phishing: "We never ask for your key by email or phone.",
      welcome:
        "Please sign in again. Your key is held only temporarily in server memory.",
      passwordManager: "Your password manager can fill in the key for you.",
      format:
        "This does not look like a key yet. Copy the full key from the app.",
      invalid:
        "This key does not work. It may not have been copied in full, or was replaced in the app.",
      expiredKey: "Your key has expired. Create a new one in the app.",
      forbidden:
        "Your key cannot read this data. Create a new key. Contact EKD customer service if needed.",
      noInstallation:
        "No system is linked to this key. Is it the key from your own app account?",
      revoked: "This system is no longer visible with your key.",
      providerLimit:
        "EKD limits requests. Next attempt in about {minutes} minutes.",
      loginLimit:
        "Sign-in is briefly paused to prevent misuse. Try again in {minutes} minutes.",
      unavailable: "EKD servers are not responding. Please try again later.",
      conflict:
        "We cannot link this key to a single account. Stored data and settings remain locked.",
      continuity:
        "To access stored data, confirm the key change from your previous sign-in.",
      mismatch: "This key belongs to another account.",
      origin: "Sign-in could not be verified. Reload the page.",
      notFound: "This system is unavailable.",
      unknown: "The request could not be completed. Please try again.",
      otherKey: "Paste another key",
      openHelp: "Open instructions",
      wait: "Please wait",
      retry: "Try again",
      reload: "Reload page",
      viewCurrent: "View current readings",
      progress: "Signing in",
      sending: "Send key",
      checking: "Check authorised systems",
      opening: "Open system",
      slow: "EKD is still checking. You can wait or cancel.",
      verySlow:
        "EKD is still not responding. You can cancel and try again later.",
      cancel: "Cancel",
      cancelled: "Sign-in cancelled.",
      offline: "You are offline. Check your internet connection.",
      choose: "Which system would you like to view?",
      system: "System {number}",
      noReadings: "No readings available",
      connected: "System connected",
      now: "Now",
      changeSystem: "Switch system",
      backToLogin: "Back to sign-in",
    },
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
      "When you sign in, your account, settings and sign-in records are stored on our servers. Measurements and keys are retained persistently only with separate consent.",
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
        text: "Only with your separate consent under Article 6(1)(a) GDPR do we retain measurements and an encrypted key persistently in PostgreSQL. Purpose, included data, retrieval frequency and retention period are shown before you consent. You may withdraw consent at any time for the future. Withdrawal stops retrieval and deletes the stored key. Signing out alone does not withdraw consent.",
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
