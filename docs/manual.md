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
