# ADR-016: Providergrenze, EKD-Adapter und synthetischer Simulator

Status: umgesetzt im ausdrücklich beauftragten Providerumfang am 30.11.2026; Orchestrator-Review ausstehend.

## Kontext

TRD-001 R01/R02/R05 und TRD-004 U16/U44/U48 verlangen providerunabhängige Kanäle, ehrliche Nullzustände und synthetische Tests/Demo. Spec 0.64.6 und `contracts/providers/ekd/contract.md` bleiben die Evidenzquelle. Der Simulator dient Entwicklung/Tests/Beispieldaten und ist keine Simulation einer Nutzeranlage im Produkt.

## Entscheidung

- `internal/provider.Provider` ist credentialgebunden, kontextgesteuert und enthält fünf Leseoperationen. Explizite Query mit Kind, Scope, Kalenderperiode, lokalem Datum und Auflösung. Interne Kanäle gemäß R02; W, Wh oder %. Messwerte als Pointer; Qualitätsstatus separat. Keine HTTP-/DB-Typen im Interface.
- UTC-Intervalle sind halb offen. Kalendergrenzen in Europe/Berlin über `AddDate`, einschließlich 23/25-Stunden-Tagen. NOW hat unbekannte Messzeit: `Instant=true`, leere Intervallgrenzen, separate `FetchedAt`; keine erfundene Dauer oder Behauptung frischer Messungen. Eine spätere Anzeige muss diese Unsicherheit erhalten.
- EKD-Origin fest im Code. Standardbibliothek `net/http`, `encoding/json`, `time`, keine neue Dependency/Lizenz. Die Go-Version ist bereits in ADR-005 festgelegt. Timeout einschließlich Body 15 s; Header-Timeout ebenfalls 15 s. Redirects vollständig verweigert; Keep-Alive deaktiviert, damit `net/http` keine impliziten GET-Wiederholungen auf wiederverwendeten Verbindungen ausführt. Antworten auf 8 MiB begrenzt. Keine internen Retries, Hintergrundabrufe, persistierten Daten oder Logs. Ein Aufruf kostet genau einen Versuch; der spätere Koordinator muss vor jedem Versand ADR-009 umsetzen. Dieser Adapter ist noch nicht an Serverrouten angeschlossen.
- ETags werden explizit übergeben und als Metadaten zurückgegeben. 304 enthält keinen Messwert; kein interner Cache, kein Wiederverwenden eines Bodies ohne aktuelle Tenant-/Scope-Prüfung. Fehler enthalten ausschließlich eigene Klasse/HTTP-Status und optional RetryAt; Upstream-URL, Body, Header, Fehlermeldung und Transportfehler werden verworfen. Nur sichere Context-Cancellation/Deadline wird über `Unwrap` zugänglich.
- Common- und SOC-Historie senden 15m/60m explizit. Consumption sendet keine wirkungslose Auflösung; native Providerintervalle bleiben erhalten. Kein gridDraw-Sonderendpunkt, insbesondere keine week-Abfrage auf dem 501-Endpunkt. Historien-`total` wird nicht als Messreihe übernommen (bei power in Wh, bei ausschließlich null-Buckets irreführende Null möglich). Totals nutzt ausschließlich `total/common/work`, unbekannte Zahlen bleiben nil.
- Consumption-Objekt, auch leer, ist gemeldete Kanalfähigkeit; null/fehlend liefert keine solche Evidenz. Dies ist kein universeller Nachweis physischer Geräteabwesenheit. Fehlende Wärmefelder in NOW erzeugen keine Kanäle. Keine Addition von Haus und Geräten zu einem unbelegten Gesamtverbrauch.
- Netzrichtungen getrennt; Verbraucher durch negiertes Provider-Vorzeichen positiv, widersprüchlich positive Providerlast bleibt invalid. Batterie positiv = Entladung als `BatteryPositiveDischarges` und `Sample.Derived=true`; Bewegung ist noch nicht unabhängig live bestätigt (Vertragsbericht §4). Keine Freigabe einer unqualifizierten Richtungsanzeige durch diesen Adapter.
- Plausibilitätsprüfung ausschließlich für vollständige, deckungsgleiche common-Intervalle: generation + gridDraw + batteryDraw gegen consumption + gridFeed + batteryFeed. Toleranz `max(1 W/Wh, 1 % der größeren Seite)`, als technische Prüfgrenze, keine zugesicherte Messgenauigkeit. Widerspruch markiert beteiligte Samples/Reihen invalid und verändert keine Zahl. Fehlende Komponenten erlauben keine Bilanzbehauptung.
- Explizite Hilfsintegration nur für ein konstantes W-Intervall mit maximal zulässiger Lücke; Ergebnis kWh. Kein automatischer Ersatz nativer Wh-Reihen, kein Reset-Differenzieren. 1000 W über 30 min = 0,5 kWh.
- Simulator mit fixierter Uhr, Seed und Profil. Gleiche Eingaben ergeben identische Messwerte und ETags. Fehlerklassen/Verzögerungen konfigurierbar und abbrechbar. Fremde Anlagen-ID wird verweigert. Keine Produktoberfläche in diesem Schritt.
- Live-Test hinter `ekdlive`, zusätzlich `EKD_LIVE_TESTS=1`, verweigert CI. Die vorrangige Orchestratorvorgabe ersetzt den abweichenden Task-Satz zu `EKD_LIVE_API_KEY`: ausschließlich freigegebene Datei `/home/leonnonnast/.config/ekd_board/test.env`, Feld `EKD_TEST_API_KEY`, kein Prozess-Env-Key. Höchstens fünf Requests ohne Retry; keine Antwortdateien/Logs. Batterie-Untertest nur bei ausreichender Bewegung und inaktiven gemeldeten Zusatzverbrauchern; sonst ausdrücklich übersprungen. Unabhängiger Leistungsbilanztest mit 200 W Rundungstoleranz, keine bloße Bestätigung derselben Mappingformel.

## Alternativen

Provider-HTTP-DTOs in Fachlogik würden die dokumentierten Abweichungen verbreiten. Generierter Providerclient wäre angesichts inkorrekter SOC-Response allein nicht ausreichend. Interne automatische Retries oder Cache würden das spätere kontoweite Budget bzw. Scope-Isolation umgehen. Fehlende Messwerte auf Null zu setzen oder aus unvollständigen Kanälen einen Gesamtverbrauch zu errechnen ist fachlich falsch.

## Konsequenzen

Auth, Kontoauflösung, ADR-009-Budget, Scope-Revalidierung, Sync und SSE bleiben Aufgaben des Aufrufkoordinators und sind durch diesen Adapter nicht implementiert. Keine öffentliche Route verwendet ihn bisher. Vor öffentlichem 1.0.0 extern weiter offen: EKD-Nutzungsbedingungen/Drittanbieter-Erlaubnis und UUID bei Eigentümerwechsel. Technische Evidenzlücken des Vertrags bleiben als solche bestehen. Lokale Gates und Live-Nachweis stehen in TASK-007; keine Behauptung von CI/Deployment.
