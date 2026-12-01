# Kurzanleitung / Quick guide

## Deutsch

Die Startseite zeigt schematisch den Energiefluss zwischen Solaranlage, Haus, Speicher und Netz. Die Grafik enthält keine Messwerte Ihrer Anlage. Über „Datenschutz“ erreichen Sie die Angaben zur Datenverarbeitung; Anbieter und Kontakt stehen im Impressum.

DE/EN wählen Sie oben rechts. Hell/Dunkel und reduzierte Bewegung richten sich nach den Systemeinstellungen. Die öffentlichen Seiten benötigen keinen EKD-Schlüssel und rufen keine Anlagendaten ab.

## English

The home page shows a schematic energy flow between solar panels, home, battery and grid. The diagram contains no measurements from your installation. “Privacy” explains data processing; operator and contact details are in the legal notice.

Choose DE/EN in the top right. Light/dark appearance and reduced motion follow your system settings. The public pages require no EKD key and retrieve no installation data.


## Abrufverzögerungen / Request delays

DE: Die Abrufschicht teilt das Kontingent einer Anlage über zugehörige Tabs und Ansichten. Bei ausgeschöpftem Kontingent wird der nächste Abruf verschoben. Eine EKD-Begrenzung setzt eine zusätzliche Pause; deren Ablauf garantiert keinen erfolgreichen Abruf. Die Anmeldung nutzt das gemeinsame Abrufbudget; Messwertansichten werden separat angeschlossen.

EN: The request layer shares an account budget across its tabs and views. When capacity is exhausted, the next request is deferred. An EKD rate limit adds a pause; its expiry does not guarantee a successful request. Sign-in uses the shared request budget; measurement views are connected separately.

## Serverseitige Anmeldung / Server authentication

DE: Die Anmeldung benötigt einen EKD-Schlüssel, keine Registrierung. Im LIVE-Modus liegt der Schlüssel zeitlich begrenzt verschlüsselt im Serverspeicher. Konto, Anlagenzuordnung und Sitzungsmetadaten werden auf dem Server gespeichert. Nach einem Neustart ist eine erneute Anmeldung erforderlich. Ein neuer Schlüssel gibt gespeicherte Einstellungen erst nach bestätigtem Wechsel aus einer bestehenden berechtigten Sitzung frei. Abmelden beendet die Sitzung; eine separate Einwilligung zur Aufbewahrung wird dadurch nicht widerrufen. Das Anmeldeformular ist seit P3-T4 angeschlossen.

EN: Sign-in uses an EKD key without registration. In LIVE mode, the server holds the encrypted key temporarily in memory. Account, installation associations and session metadata are stored on the server. Sign in again after a restart. A new key can access stored settings only after a confirmed change from an existing authorized session. Signing out ends the session; it does not withdraw separate consent to retain data. The sign-in form is connected as of P3-T4.

## Anmeldung im Browser / Browser sign-in

DE: „Anlage verbinden“ öffnet `/app/anmelden`. Fügen Sie Ihren Schlüssel ein und wählen Sie „Anmelden“. Das „?“ öffnet die Anleitung: Ampere.IQ-App ab 1.21.1 → Mehr → Konfiguration API-Zugang; erstellen und kopieren Sie dort den Schlüssel. Das Hilfefenster enthält Datenschutzhinweise und am Computer einen QR-Code zur öffentlichen Anmeldung am Handy. Der Code überträgt keinen Schlüssel. Ein Passwort-Manager kann das Feld ausfüllen. Bei mehreren Anlagen wählen Sie eine aus; bei einer Anlage entfällt die Auswahl. Die Ankunft bestätigt die Verbindung; Messwertansichten sind ein separates Arbeitspaket. Nach Fehlern oder Abbruch fügen Sie den Schlüssel erneut ein. „Details für den Support“ enthält ausschließlich Kennung, Anfragenummer und Uhrzeit.

EN: “Connect your system” opens `/app/anmelden`. Paste your key and choose “Sign in”. “?” opens instructions: Ampere.IQ app 1.21.1 or later → Mehr → Konfiguration API-Zugang; create and copy the key there. Help explains processing and, on desktop, shows a QR code for the public sign-in page on your phone. The code does not transfer a key. A password manager can fill the field. Multiple systems require a selection; one system opens directly. Arrival confirms the connection; measurement views are a separate work package. Paste the key again after an error or cancellation. “Support details” contains only a reference, request reference and time.

## Live-Datenschnittstelle / Live data interface

DE: Die Live-Schnittstelle teilt Abrufe zwischen verbundenen Ansichten derselben Anlage. Ohne Verbindung endet die Abfrage. „Stand“ bezeichnet die Abrufzeit; EKD liefert keinen Messzeitpunkt. Fehlende Werte bleiben unbekannt. Bei einer Abfragepause bleiben letzte Werte nur mit gültiger Berechtigung verfügbar. Eine genaue Herkunftsaufteilung wird nur bei eindeutigen Eingangsdaten geliefert. Die Browseransicht wird separat angeschlossen.

EN: The live interface shares requests across connected views of the same installation. Requests stop when the last connection closes. The timestamp is the retrieval time; EKD supplies no measurement timestamp. Missing values remain unknown. During a request pause, previous readings remain available only with valid authorization. Exact source attribution is provided only when the inputs determine it uniquely. Browser display is connected separately.

## Zahlen und Erklärungen / Readings and explanations

DE: Vollständige Werte erscheinen mit Einheit. „Mindestens“ kennzeichnet unvollständige Messungen; „– kein Messwert“ ersetzt fehlende oder unplausible Werte. Das „?“ öffnet Bedeutung, Berechnungsweg und Vollständigkeit; Escape oder „Schließen“ kehrt zum Auslöser zurück. Hell, Dunkel und Automatisch sind die verfügbaren Darstellungen; Automatisch folgt Ihrem Gerät. Diese Bausteine werden von den nächsten Ansichten eingebunden.

EN: Complete readings include their unit. “At least” marks incomplete measurements; “– no reading” replaces missing or implausible values. “?” opens the meaning, calculation and completeness; Escape or “Close” returns focus to the trigger. Light, Dark and Automatic are available appearances; Automatic follows your device. These components are integrated by subsequent views.

## Jetzt / Now

DE: „Jetzt“ zeigt aktuelle Anlagendaten und die bisher gemeldete Tagesenergie. „Abgerufen“ bezeichnet den Abruf bei EKD, keine bestätigte Messzeit. Fehlende Messwerte bleiben offen; „mindestens“ kennzeichnet unvollständige Tageswerte. Die genaue Stromaufteilung wird nur bei bestätigter Zuordnung mit Pfeilen gezeigt. „Als Liste anzeigen“ bietet dieselben Werte als Text; „Energiefluss im Detail“ öffnet ein Sheet mit absoluter Abrufzeit. Die Tagesgrafik lässt sich per Schieber oder Pfeiltasten abschnittsweise lesen, die Tabelle unter „Tageswerte ansehen“ zeigt die gemeldeten Intervalle. Batterie und Geräte erscheinen nur mit Datengrundlage. Unter „Startseite anpassen“ werden Darstellung und sichtbare Karten im Konto gespeichert; dies benötigt einen bestätigten Kontozugang. Verdeckte oder geschlossene Tabs fragen keine Live-Werte ab. „Aktualisieren“ verwendet dasselbe Abrufbudget und überspringt keine Pause. Eine Tagessumme ist keine Bewertung gegenüber anderen Tagen.

EN: “Now” shows current system readings and the energy reported for today so far. “Retrieved” means the retrieval time from EKD, not a confirmed measurement time. Missing readings remain unknown; “at least” marks incomplete daily figures. Arrows appear only for confirmed electricity allocations. “Show as list” provides the same readings as text. “Energy flow details” opens a sheet with the absolute retrieval time. Use the daily chart slider or arrow keys to inspect intervals; “View today’s readings” opens their table. Battery and device cards require supporting readings. “Customize home” saves the display preset and card visibility in an authorized account. Hidden or closed tabs do not request live readings. “Refresh” shares the same request allowance and cannot skip a pause. A daily total is not a comparison with other days.

## Beispiel und Hilfe / Example and help

DE: Auf der Startseite öffnet „Erst mal ein Beispiel ansehen“ die Seite `/beispiel`. Das Band kennzeichnet synthetische Werte. „Beispiel auswählen“ wechselt zwischen einem Tag mit Datenlücke und Nacht. Unter „Startseite anpassen“ lässt sich die Darstellung ausprobieren; die Auswahl wird nicht gespeichert. Nach dem ersten vollständigen Laden sind Beispiel und Hilfe offline verfügbar, wenn Ihr Browser Service Worker unterstützt. Ihre eigene Anlage benötigt weiterhin eine Verbindung.

Das „?“ oben rechts öffnet die Hilfe. Unter `/hilfe#schluessel` finden Sie die druckbare Schlüssel-Anleitung; darunter Antworten, Erkennungsmerkmale, Begriffe und Hinweise zum Datenschutz.

EN: “See an example first” opens `/beispiel` with clearly labelled synthetic readings. Choose a day with missing readings or night. View preferences are temporary. After a complete first load, the example and help work offline in browsers supporting service workers. Your own system still needs a connection. The “?” at the top right opens help; `/hilfe#schluessel` links to printable key instructions.

## Ergebnisse und Messlücken / Results and missing readings

DE: Fehlende Messwerte sind keine gemessene Null. Summen enthalten nur vorhandene vollständige Messabschnitte. Angaben zur Stromherkunft setzen bestätigte Messgrenzen voraus. In unvollständigen Zeiträumen werden keine Werte hochgerechnet.

EN: A missing reading is not a measured zero. Totals include only available whole measurement intervals. Statements about where electricity came from require confirmed measurement boundaries. Incomplete periods are not extrapolated.

## Zusammenfassung und Berechnungsstand / Summary and calculation reference

DE: Der Tagessatz verwendet dieselben Berechnungen wie die Zahlen. Bei unvollständigen Messungen sagt er „mindestens“ und nennt fehlende Messwerte. Für Herkunftsanteile reichen bloße Stromsummen nicht aus; ohne bestätigte Messgrenzen wird keine solche Aussage angezeigt. Die Schnittstelle liefert Zeitraum, Zeitzone, Abrufstand und Berechnungsreferenz für die Erklärung. Eurobeträge benötigen eigene, zeitlich passende Preise; die Berechnung enthält keine Grundgebühr.

EN: The daily sentence uses the same calculations as the figures. Incomplete readings are marked “at least” with a missing-readings note. Energy totals alone do not prove where electricity came from; such statements require confirmed measurement boundaries. The interface supplies the period, time zone, retrieval reference and calculation reference for explanations. Euro amounts require your applicable prices and exclude standing charges.

## Verlauf / History

DE: „Verlauf“ in der unteren Navigation öffnet vergangene Messwerte. Wählen Sie Tag, Woche, Monat oder Jahr. Pfeile wechseln den Zeitraum; ein Tipp auf den Titel öffnet den Kalender. Wischen ist zusätzlich möglich. Künftige Zeiträume sind gesperrt. Ein Link enthält nur die Zeitraumauswahl und keine Messwerte.

Solarstrom und Verbraucht erscheinen zuerst. Weitere vorhandene Reihen lassen sich zuschalten. Kurven und Balken zeigen gemeldete Strommengen je Zeitabschnitt. Der Regler wählt einen Abschnitt; „Als Tabelle anzeigen“ bietet alle Werte mit ihren Zeitgrenzen und Seitenwechseln. Schraffuren bedeuten fehlende Messwerte, „mindestens“ kennzeichnet unvollständige Summen. Das „?“ an einer Karte erklärt Berechnung, Datenstand und Vollständigkeit.

„Vergleichen“ lädt den Vorzeitraum oder das Vorjahr nach dem Hauptzeitraum. Gestrichelte Linien gehören zum Vergleich; dessen Satz und Tabelle nennen die Vergleichswerte. Ein Lückenhinweis schränkt den Vergleich ein. „Genauer ansehen“ lädt verfügbare Detailzahlen. Bei leeren Zeiträumen sucht „Zum letzten Tag mit Daten“ rückwärts ab heute; nach sieben erfolglos geprüften Tagen können Sie mit „Weitere Tage prüfen“ fortsetzen. Das Abruflimit kann die Suche unterbrechen.

EN: “History” in the bottom navigation opens past readings. Choose day, week, month or year. Use the arrows, swipe, or tap the period title to open the calendar. Future periods are disabled. Links contain only the selected period, never readings.

Solar energy and Used appear first. Enable additional available series as needed. Lines and bars show reported energy per interval. The slider selects an interval; “Show as a table” provides the readings and their boundaries on numbered pages. Hatching indicates missing readings; “at least” identifies incomplete totals. The “?” beside a figure explains the calculation, retrieval reference and completeness.

“Compare” loads the previous period or year after the main period. Dashed lines, a separate sentence and table rows show comparison readings. Missing readings limit the comparison. “Take a closer look” loads available details. For an empty period, “Go to the latest day with readings” searches backwards from today. After seven checked days without readings, use “Check earlier days” to continue. The request allowance can interrupt this search.

## Strompreise, Geld und Einstellungen (DE)

„Dieser Monat“ auf Jetzt oder der Tab „Geld“ führt zu „Strompreise eintragen“. Tragen Sie den Arbeitspreis Ihrer Stromrechnung und die Vergütung aus der Abrechnung Ihres Netzbetreibers ein. `0,35` wird als Euro-Eingabe erkannt und mit `35,00 ct/kWh` bestätigt; `35` und `35,5` sind Cent-Eingaben. Ein leeres Feld bleibt unbekannt. Es gibt keine vorausgefüllten Preise. Unter „Gültig seit und weitere Zeiträume“ wählen Sie den Gültigkeitsbeginn (anfangs heute) und bei Bedarf ein ausschließliches Enddatum. Ein weiterer Zeitraum darf sich nicht überschneiden; angrenzende Zeiträume teilen dasselbe End-/Startdatum. Tagesgrenzen richten sich nach Deutschland, einschließlich Zeitumstellung.

Nach „Speichern“ kehren Sie zur auslösenden Karte zurück. Geld zeigt Vergütung und Netzkosten für Monat oder Jahr, ganze Euro nur als Anzeige. Die Rechnung bleibt dezimalgenau. Die Aufschlüsselung nennt Strommenge, gültigen Preis und Betrag; die Monatsbalken zeigen beide Preisarten getrennt. „Mindestens“ kennzeichnet verfügbare Teilbeträge; ohne ausreichende Mess-/Preisabdeckung fehlt der Betrag. Preiswechsel innerhalb eines gemeldeten Messabschnitts werden nicht geschätzt. Nicht eingerechnete gemeldete Abschnitte stehen unter „Nicht eingerechnete Zeitabschnitte“. Grundgebühren sind nicht enthalten. Das Fragezeichen erläutert die Rechnung und weshalb eine Ersparnis bzw. „gelohnt“ nicht gezeigt wird.

Unter „Mehr“ können Sie die Anlage umbenennen und Sprache/Darstellung speichern. „Startseite anpassen“ öffnet die Kartenauswahl. Kontoeinstellungen einschließlich Strompreisen bleiben nach dem Abmelden erhalten. Ein bisher unbekannter Schlüssel kann ohne bestätigten Schlüsselwechsel keine gespeicherten Einstellungen lesen. Die Datenschutzerklärung beschreibt Kontospeicherung und den vorübergehenden Schlüssel im Serverspeicher. Export und Löschung können über die dort genannte Kontaktadresse angefordert werden.

## Electricity prices, money and settings (EN)

“This month” on Now or the “Money” tab leads to “Enter electricity prices”. Enter the unit rate from your electricity bill and the feed-in rate from your grid operator’s statement. `0.35` is recognised as euros and confirmed as `35.00 ct/kWh`; `35` and `35.5` mean cents. Leave an unknown rate blank. Prices are never prefilled. Expand “Valid from and other periods” to set the start date (initially today) and an optional exclusive end date. Additional periods must not overlap. Adjacent periods share an end/start date. Dates use midnight in Germany, including daylight saving changes.

Saving returns to the card you came from. Money shows feed-in payments and grid electricity costs for a month or year. Whole euros are display rounding only; calculations retain decimal precision. The breakdown shows energy, applicable price and amount. Monthly bars separate the two price types. “At least” identifies available partial amounts; insufficient readings or price coverage mean no amount. Native measurement intervals crossing a price change are omitted rather than estimated, and listed under “Excluded intervals”. Standing charges are excluded. The question mark explains the calculation and why savings and payback are unavailable.

Use “More” to rename your system and save language/appearance. “Customise home” opens card selection. Account settings, including prices, survive sign-out. A previously unknown key cannot read stored settings without a confirmed key change. The privacy notice explains account storage and temporary key handling in server memory. You may request export and deletion using the contact address in that notice.


## Startseite und Batterie-Beobachtungen / Home layout and battery observations

DE: Öffnen Sie unten auf „Jetzt“ die „Startseite anpassen“. Schalten Sie Karten ein oder aus. Ziehen oder „Nach oben“/„Nach unten“ verändert die Reihenfolge; die Knöpfe sind per Tastatur bedienbar. Änderungen speichern sofort. „Auf Standard zurücksetzen“ stellt die Standardkarten wieder her. Ohne Messwerte bleibt eine Karte in der Auswahl deaktiviert und erklärt den Grund. Die Auswahl bleibt nach dem Abmelden erhalten.

„Guter Moment für Waschmaschine und Co.?“ beschreibt ausschließlich den aktuellen Strombezug oder Überschuss. Das ist keine Vorhersage. „Passt meine Batterie?“ lässt sich in der Kartenauswahl zuschalten und steht auch im Verlauf. „Batterie-Beobachtungen ansehen“ lädt den ausdrücklich benannten letzten abgeschlossenen Kalendermonat. Punkte und Tages-Tabelle zeigen die gemeldeten Füllstandsgrenzen. Fehlende Messwerte werden nicht ergänzt. Unter sieben vollständigen Tagen fehlt eine Grundlage für eine Einschätzung. Diese Beobachtung beschreibt weder passende Größe noch Gesundheit und ist keine Kaufempfehlung. Aussagen zu Sonnenuntergang oder leeren Abenden fehlen ohne bestätigte Zeitangaben.

Unter „Mehr → Meine Anlage → Erweitert“ ändern Sie Batterie-Schwellen und Nachtbeginn/-ende. Die angezeigten Vorgaben stammen aus den Berechnungsdefinitionen. Nachtzeiten gelten in der Zeitzone Ihrer Anlage. „Auf Standard zurücksetzen“ entfernt Ihre Änderungen. Diese Einstellungen steuern keine Geräte.

EN: Open “Customize home” at the bottom of “Now”. Enable or disable cards. Drag them or use “Move up”/“Move down”; the buttons work with a keyboard. Changes save immediately. “Reset to default” restores the default cards. Cards without readings are disabled in the list with a reason. Your layout survives sign-out.

“A good time for the washing machine?” describes current grid import or surplus only, without forecasting. Enable “Does my battery fit my needs?” in the layout list; observations also appear in History. “View battery observations” loads the explicitly named last completed calendar month. Dots and the daily table show reported charge-level limits. Missing readings remain unknown. Fewer than seven complete days cannot support an assessment. These observations describe neither suitable size nor health and do not provide purchasing advice. Sunset and empty-evening statements require confirmed timing information.

Use “More → My installation → Advanced” to change empty/full thresholds and night boundaries. Defaults come from the calculation definitions; night times use your installation’s time zone. Reset removes your overrides. These settings do not control devices.

## Freiwilliges Aufbewahren / Optional retention – serverseitige Grundlage

DE: LIVE bleibt Standard. Die Consent-API bietet die vollständigen Angaben vor dem Start in Deutsch und Englisch an. Nur eine gesonderte Zustimmung speichert den Schlüssel verschlüsselt und erlaubt die Aufbewahrung von Energieintervallen und Batteriefüllständen. Zielintervall ist ungefähr eine Stunde nach verfügbarem Konto-Budget; aktive Retention bis zum Beenden. Abmelden widerruft diese Zustimmung nicht. Beim Beenden löscht der Server den gespeicherten Schlüssel sofort. Messwerte werden standardmäßig sofort gelöscht; bei ausdrücklich abgewählter Löschung spätestens innerhalb von sieben Tagen. Die Anmeldung allein aktiviert kein Aufbewahren. Technische Vertrags-/Betriebsdetails: ADR-013 und operations.md.

EN: LIVE remains the default. The consent API offers the full disclosures in German and English before starting. Only separate consent stores the key encrypted and permits retention of energy intervals and battery charge levels. The target interval is about one hour, subject to the shared account budget; readings remain while retention is active. Signing out does not revoke consent. Stopping retention immediately deletes the stored key. Readings are deleted immediately by default; if deletion is explicitly deselected, they are removed within seven days. Signing in alone does not enable retention. Technical contract and operating details: ADR-013 and operations.md.


## Aufbewahrte Historie / Retained history

DE: Wenn das Aufbewahren über die separate Einwilligung aktiviert wurde, werden ältere Tage auf unseren Servern gespeichert. Der heutige Tag wird weiterhin bei EKD abgerufen. Bereits gespeicherte Tage werden für den Verlauf verwendet; noch nicht abgeholte Tage bleiben Lücken. Der Datenstand in den Details nennt die Abrufzeit. Die Anmeldung allein aktiviert kein Aufbewahren. Ein ungültiger Schlüssel oder entzogene Anlagenrechte pausieren den Import. Abmelden beendet die Sitzung, nicht die erteilte Einwilligung.

EN: When retention has been enabled through separate consent, older days are stored on our servers. Today's readings still come from EKD. History uses stored days; days not yet retrieved remain gaps. Details show when the readings were retrieved. Signing in alone does not enable retention. An invalid key or revoked installation access pauses imports. Signing out ends the session, not retention consent.

## Daten für mich aufbewahren / Keep data for me

DE: Unter „Mehr → Daten für mich aufbewahren“ sehen Sie den Unterschied zum reinen Anschauen und die Angaben zu Zweck, Umfang, Häufigkeit, Aufbewahrung und Beenden. Die Zustimmung ist nicht vorausgewählt. „Nein danke“ blendet das Angebot auf der Startseite und im Verlauf für 90 Tage aus; der Eintrag unter Mehr bleibt erreichbar. Die Startseitenkarte erscheint frühestens nach der zweiten Anmeldung.

Nach „Aufbewahren starten“ zeigt die Seite abgeholte und offene Monate je Anlage. Sie können die Seite schließen und sich abmelden; das Aufbewahren läuft weiter. Die Dauer hängt vom gemeinsamen Abrufbudget und verfügbaren Daten ab. Bei einem ungültigen Schlüssel pausieren die Abrufe. Unter „Mehr → Mein Schlüssel“ finden Sie das von EKD gelieferte Ablaufdatum und „Neuen Schlüssel einfügen“. Wechseln Sie rechtzeitig aus der bisherigen autorisierten Sitzung. Ein anderer Schlüssel übernimmt keine gespeicherten Kontodaten allein aufgrund gleicher Anlagen. Gehört er zu einem anderen Konto, erscheint der Konflikttext und die bisherige Sitzung bleibt erhalten.

„Beenden“ zeigt zunächst die vorausgewählte Option „Gespeicherte Daten auch löschen“. Bestätigen löscht Schlüssel und Messwerte sofort und stoppt die Abrufe. Wählen Sie Löschen ab, bleiben die bisherigen Messwerte noch höchstens sieben Tage erhalten. Kontoeinstellungen bleiben erhalten. Abmelden allein beendet die Aufbewahrung nicht.

Mit aktivem Aufbewahren können Sie in den Batterie-Beobachtungen frühere Monate wählen. Die Karte zum aktuellen Überschuss bietet außerdem ein beobachtetes Einspeisefenster des letzten abgeschlossenen Monats an. Ohne ausreichende Messwerte wird kein Muster behauptet. Das Fenster beschreibt vergangene Meldungen, keine Wettervorhersage oder Zusage künftigen Überschusses. In der Erklärung stehen Methode, Zeitraum und Berechnungsstand.

EN: Under “More → Keep data for me”, compare retention with viewing only and read the purpose, scope, frequency, retention and stopping terms. Consent is not selected in advance. “No thanks” hides the home and history offers for 90 days; the entry under More remains available. The home card appears no earlier than the second sign-in.

After “Start keeping data”, the page shows completed and pending months per installation. You can close the page or sign out; collection continues. Duration depends on the shared request allowance and available history. An invalid key pauses collection. “More → My key” shows the expiry date provided by EKD and “Paste a new key”. Replace it before expiry from the existing authorized session. Matching installations alone do not let an unknown key take over stored account data. A different account produces a conflict message and leaves the existing session intact.

“Stop” first shows the selected “Also delete stored readings” option. Confirming immediately deletes the key and readings and stops collection. If you deselect deletion, existing readings remain for up to seven days. Account settings remain. Signing out alone does not stop retention.

With active retention, battery observations allow navigation to earlier months. The current-surplus card also offers an observed export window from the last completed month. No pattern is claimed without sufficient readings. This describes past reports, not weather or future surplus. The explanation identifies the method, period and calculation reference.

## Meine Daten / My data

DE: „Mehr → Meine Daten → Daten herunterladen“ bereitet eine ZIP-Datei vor. „Fertig – Datei herunterladen“ bleibt fünf Minuten mit Anmeldung erreichbar. Enthalten sind Einstellungen, zeitgültige Strompreise, Einwilligungshistorie und aufbewahrte Messwerte; keine Schlüssel. CSV-Dateien haben deutsche und maschinenlesbare Spaltennamen. LIESMICH erklärt Zeitzone, Datenstand, Einheiten und Berechnungswege. Die Dateiinhalte sind auf 32 MB begrenzt; für größere Bestände wenden Sie sich an moin(at)nonnast(dot)dev.

„Alles löschen“ zeigt zuerst die betroffenen Daten, danach die Bestätigung. Erst „Konto endgültig löschen“ nach gesetztem Bestätigungshäkchen löscht das Konto. Alle Anmeldungen, gespeicherten Schlüssel, Abrufaufträge und aufbewahrten Daten werden entfernt; weitere Abrufe enden. Ihre Daten bei EKD bleiben erhalten. Betriebsereignisse bleiben ohne Kontobezug. Eine bestätigte Löschfrist für Sicherungskopien ist noch nicht nachgewiesen; Auskunft erteilt der Verantwortliche unter moin(at)nonnast(dot)dev.

EN: “More → My data → Download my data” prepares a ZIP file. “Ready – download file” remains available for five minutes while signed in. It contains settings, dated electricity prices, consent history and retained readings, without keys. CSV files have English and machine-readable headers. README explains time zone, snapshot time, units and calculations. Contents are limited to 32 MB; contact moin(at)nonnast(dot)dev for larger datasets.

“Delete everything” first lists the affected data, then asks for confirmation. Deletion starts only after selecting the checkbox and pressing “Permanently delete account”. All sign-ins, stored keys, import jobs and retained data are removed; further fetching ends. Data at EKD remains available. Operational events remain without an account reference. A verified backup deletion period is still outstanding; contact the controller at moin(at)nonnast(dot)dev for details.

## Anmeldung während eines Dienststarts / Signing in during service startup

DE: „Der Dienst startet gerade“ bedeutet, dass unsere Schutzfrist noch läuft. Die angezeigte Wartezeit abwarten und dann erneut anmelden. Das ist keine Fehlermeldung von EKD; der Schlüssel muss dafür nicht ersetzt werden.

EN: “The service is starting” means our protective waiting period is still active. Wait for the displayed time, then sign in again. This message does not come from EKD; you do not need to replace your key because of it.
