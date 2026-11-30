# ADR-014: Gepinnte Validierung der unveränderten EKD-Spec

Status: angenommen für P2-T1 gemäß autorisiertem Doku-/Verifikationsumfang, 30.11.2026; Orchestrator-Review offen.

## Kontext

Der Task verlangt eine gepinnte OpenAPI-Prüfung der Fremdspec 0.64.6 ohne deren Änderung. Die geplante ADR-010 bleibt für eigene API-Codegenerierung und deren CI-Werkzeuge reserviert.

## Entscheidung

Einmaliges Entwicklungswerkzeug `@redocly/cli@1.34.5`, per `npx --yes @redocly/cli@1.34.5 lint contracts/providers/ekd/customer-api.spec.yaml`, Standardregelwerk ohne Unterdrückung von Befunden. Version und MIT-Lizenz wurden über die npm-Registry-Metadaten geprüft (`npm view @redocly/cli@1.34.5 version license engines --json`). Der CLI-Tarball enthält keinen eigenständigen LICENSE-Text; die Lizenzfeststellung beruht auf dem SPDX-Feld der Registry-Metadaten, keine umfassende transitive Lizenzprüfung behauptet. Keine Aufnahme in Produkt-/Web-Abhängigkeiten oder das ausgelieferte Binary. npx pinnt das CLI, nicht dessen gesamten transitiven Graph; kein reproduzierbarer Lockfile-Nachweis für diesen einmaligen Lauf behauptet. Ausgabe und Exitstatus werden in TASK-001 dokumentiert.

Die Spezifikation bleibt byte-identisch; Warnungen und Fehler des Upstreams werden offengelegt. Keine lokalen Regelabsenkungen, keine Aussage „alle Gates grün“, falls die Fremdspec-Prüfung Fehler meldet. Die Fremdspec enthält keine ausdrückliche Lizenzfreigabe; eine solche wird nicht erfunden. Öffentliche Drittanbieter-Nutzung und Verbreitungsrechte bleiben Teil der offenen EKD-Nutzungsbedingungen.

## Alternativen

Ungepinntes latest verworfen, da veränderlich. Fremdspec korrigieren oder Lint-Regeln deaktivieren verworfen, da dies Integrität bzw. Nachweis verfälschen würde. Eine andere vollständige Schema-/Referenzvalidierung wäre möglich, wird hier ohne Bedarf nicht zusätzlich eingeführt.

## Konsequenzen

Kein neues Laufzeitrisiko. Die Prüfung benötigt beim ersten Aufruf Registry-Zugriff; npm-Cache bleibt außerhalb des Repos. Für spätere CI ist eine dauerhaft gesperrte Toolchain mit Lockfile in ADR-010 zu entscheiden. Upstream-Befunde bleiben getrennt von Fehlern eigener Contracts sichtbar.
