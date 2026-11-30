# ADR-008: Kontoanker über Anlagen-UUIDs

Status: angenommen durch den Nutzer am 30.11.2026, Option **(b) + (c)** gemäß verbindlicher Orchestrator-Vorgabe. Konkretisiert und ersetzt den Kunden-ID-Anker aus ADR-001 und TRD-001 R04. Keine Auth-Implementierung in dieser Änderung.

## Kontext

Der [EKD-Vertrag](../../contracts/providers/ekd/contract.md) belegt keine stabile externe Kunden-ID. Authentifiziert verfügbar ist die Anlagenmenge aus `GET /customer/installation`. Der Einzeltest belegt weder UUID-Stabilität bei Keyrotation noch Verhalten bei Eigentümerwechsel. Key-Präfixzahl und Keyhash sind keine Kundenidentität.

## Entscheidung

Das logische Datenmodell lautet `provider_installation(provider, external_uuid, account_id)` mit `UNIQUE(provider, external_uuid)` und Fremdschlüssel auf das Konto. Es ist eine Modellentscheidung, noch keine Migration. Kontoanker ist `(provider, externalInstallationUuid)` mit eindeutiger Zuordnung zu einer internen Konto-UUID, nicht `(provider, externalCustomerId)` und nicht der Hash einer sortierten Anlagenmenge. Für die vom aktuellen Key bestätigte Menge S gilt:

- Leere oder unklare Menge S: kein Konto anlegen, Zugriff verweigern. Ansonsten in einer Transaktion Advisory-Locks auf alle deduplizierten `(provider, UUID)` in deterministisch sortierter Reihenfolge erwerben, danach die Zuordnungen erneut lesen. UNIQUE bleibt die letzte Sicherung; bei Konflikt Transaktion zurückrollen und erneut auflösen.
- Keine UUID zugeordnet: Konto und alle Anlagenzuordnungen atomar anlegen. Parallele Erstlogins mit gleicher oder überlappender Menge sehen nach dem Lock dasselbe Konto; disjunkte Mengen ergeben ohne weiteren Nachweis getrennte Konten.
- Bereits zugeordnete UUIDs gehören genau einem Konto A: A wiederverwenden, neue UUIDs transaktional zuordnen. Eine reduzierte Anlagenmenge erzeugt keinen Zugriff auf verschwundene Anlagen.
- UUIDs gehören mehreren Konten: kein Auto-Merge; ausschließlich isolierte Live-Sicht auf nachgewiesene Anlagen möglich, keine gespeicherten Kontodaten laden und keine fremden Daten zuordnen. Tenantgebundenes Audit-Event ohne Key, UUID-Liste oder Details anderer Konten erzeugen; Text gemäß TRD-004 §8 „Kontozuordnung uneindeutig“. Keine neuen UUIDs einem der betroffenen Konten zuschlagen.
- Jede Abfrage bleibt auf S ∩ Konto-Anlagen beschränkt. Sobald eine UUID bei Revalidierung aus S verschwindet, ihren Zugriff sofort sperren, Caches verwerfen und Streams/Jobs für diesen Zugang stoppen; die globale Zuordnung nicht löschen oder einem anderen Konto übertragen. Aktuellen Scope revalidieren; unklare Berechtigung verweigern. Gleiche Anlage bei zwei Keys erhält bei eindeutiger Zuordnung dieselbe interne Konto-UUID.

**Option (b), angenommen:** Eine bloße Übereinstimmung der Anlagen-UUIDs mit einem neuen Key beweist keinen Eigentümer. Vorhandene gespeicherte Daten einschließlich Einstellungen und Tarifen dürfen mit einem neuen Key erst zugänglich werden, nachdem der Keywechsel aus einer bereits autorisierten laufenden Sitzung des bisherigen Zugangs bestätigt wurde und die neuen Anlagenrechte geprüft wurden. Eine frisch erzeugte Sitzung mit einem unbekannten Key ist kein solcher Nachweis. Eine identische Anlagenmenge allein entsperrt keine Altdaten. Ohne Nachweis bleibt ausschließlich isoliertes LIVE möglich; Sync bleibt pausiert, gespeicherte Credentials werden nicht ersetzt. Kein automatischer Recovery-/Merge-Pfad. Der im Live-Bericht beobachtete Sechsmonatsabstand ist keine garantierte Key-Laufzeit. Ein bestätigter Keywechsel mit übereinstimmender Anlagenmenge setzt das Konto fort; veränderte Mengen unterliegen zusätzlich den obigen Scope-/Konfliktregeln. [ADR-007](007-threat-model-auth.md) konkretisiert den getrennten Credential-Verifier und die atomare Bestätigung; ein Verifier ist niemals Kontoanker oder Merge-Kriterium.

**Option (c), angenommen:** EKD fragen, ob eine Anlagen-UUID bei Eigentümerwechsel neu vergeben wird und wie ein Rechteentzug signalisiert wird. Die Antwort bleibt offen und blockiert öffentliches 1.0.0 zusammen mit den Nutzungsbedingungen. Sie wird nicht als bereits eingeholt dargestellt.

## Nutzerfrage und externe Klärung

Die ursprüngliche Nutzerfrage war: Darf UUID-Übereinstimmung trotz möglichem Eigentümerwechsel den Zugriff auf Altdaten erlauben (a), oder ist ein bestätigter Wechsel aus einer laufenden Sitzung nötig (b), ergänzt um eine EKD-Auskunft (c)? Der Nutzer hat am 30.11.2026 **(b)+(c) angenommen**; keine weitere Entscheidung ist ausstehend. An EKD bleibt ausdrücklich zu klären: Wird die Anlagen-UUID bei Eigentümerwechsel neu vergeben, und wie werden bisherige Keys/Rechte entzogen? Bis zur dokumentierten Antwort und geklärten Nutzungsbedingungen kein öffentliches 1.0.0.

## Alternativen

- (a) UUID-Übereinstimmung für Zugriff auf alle Altdaten akzeptieren: verworfen, Risiko der Offenlegung bei Eigentümerwechsel.
- Auf stabile Kunden-ID warten: keine solche ID belegt; freigegebener Anlagenanker erlaubt die Implementierung mit Kontinuitätsschutz.
- Key-Präfixzahl, Keyhash, E-Mail oder Name: undokumentiert, wechselnd, nicht verfügbar oder als Merge-Kriterium verboten.
- Hash der gesamten UUID-Menge: instabil bei reduziertem Scope/neuer Anlage, daher verworfen.

## Konsequenzen und Nachweise

Die fehlende Kunden-ID ist kein eigenständiger Implementierungsblocker mehr. Der Schutz gilt auch bei gleichem Kontoanker und parallelen Logins. Verlust der bisherigen Sitzung kann ohne anderweitig belegten sicheren Recovery-Pfad den Zugriff auf gespeicherte Daten verhindern; keine Sicherheitsabsenkung zugunsten von Bequemlichkeit.

Pflichttests vor Auth-Freigabe: zwei Keys/eine Anlage, parallele Erstlogins, reduzierte und fremde Scopes, überlappende Mehrkonten, Rotation mit bestätigter Sitzung, unbekannter Key mit gleicher UUID ohne Altdatenzugriff, Eigentümerwechsel und Widerruf während laufender Zugriffe. Diese Tests sind hier geplant, nicht ausgeführt. Threat Model und Credential-Kontinuität siehe ADR-007; Datenmodell/Implementierung in P3. Abrufe zur Scope-Prüfung zählen zum Budget gemäß ADR-009.
