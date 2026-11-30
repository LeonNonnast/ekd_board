# Kurzanleitung / Quick guide

## Deutsch

Die Startseite zeigt schematisch den Energiefluss zwischen Solaranlage, Haus, Speicher und Netz. Die Grafik enthält keine Messwerte Ihrer Anlage. Über „Datenschutz“ erreichen Sie die Angaben zur Datenverarbeitung; Anbieter und Kontakt stehen im Impressum.

DE/EN wählen Sie oben rechts. Hell/Dunkel und reduzierte Bewegung richten sich nach den Systemeinstellungen. Die öffentlichen Seiten benötigen keinen EKD-Schlüssel und rufen keine Anlagendaten ab.

## English

The home page shows a schematic energy flow between solar panels, home, battery and grid. The diagram contains no measurements from your installation. “Privacy” explains data processing; operator and contact details are in the legal notice.

Choose DE/EN in the top right. Light/dark appearance and reduced motion follow your system settings. The public pages require no EKD key and retrieve no installation data.


## Abrufverzögerungen / Request delays

DE: Die Abrufschicht teilt das Kontingent einer Anlage über zugehörige Tabs und Ansichten. Bei ausgeschöpftem Kontingent wird der nächste Abruf verschoben. Eine EKD-Begrenzung setzt eine zusätzliche Pause; deren Ablauf garantiert keinen erfolgreichen Abruf. Der aktuelle Server hat diese Schicht noch nicht mit Anmeldung und Messwertansichten verbunden.

EN: The request layer shares an account budget across its tabs and views. When capacity is exhausted, the next request is deferred. An EKD rate limit adds a pause; its expiry does not guarantee a successful request. The current server does not yet connect this layer to sign-in or measurement views.

## Serverseitige Anmeldung / Server authentication

DE: Die Anmeldung benötigt einen EKD-Schlüssel, keine Registrierung. Im LIVE-Modus liegt der Schlüssel zeitlich begrenzt verschlüsselt im Serverspeicher. Konto, Anlagenzuordnung und Sitzungsmetadaten werden auf dem Server gespeichert. Nach einem Neustart ist eine erneute Anmeldung erforderlich. Ein neuer Schlüssel gibt gespeicherte Einstellungen erst nach bestätigtem Wechsel aus einer bestehenden berechtigten Sitzung frei. Abmelden beendet die Sitzung; eine separate Einwilligung zur Aufbewahrung wird dadurch nicht widerrufen. Dieser Server-Task schaltet kein Anmeldeformular frei.

EN: Sign-in uses an EKD key without registration. In LIVE mode, the server holds the encrypted key temporarily in memory. Account, installation associations and session metadata are stored on the server. Sign in again after a restart. A new key can access stored settings only after a confirmed change from an existing authorized session. Signing out ends the session; it does not withdraw separate consent to retain data. This server task does not enable a sign-in form.
