---
live_file: "unresolved: Hippocampus nicht verbunden; Live-Datensatz noch anzulegen"
---

# Systeminfrastruktur

Stand: 30.11.2026. Repository von https://github.com/LeonNonnast/ekd_board geklont; Remote war leer. Aktuell ausschließlich Planungsdokumentation. Keine provisionierten Ressourcen, Toolversionen, Datenbank, Anwendung, CI, Secrets oder Deployments nachgewiesen.

Zielarchitektur: Vue SPA → Go REST/Auth/Analytics → generische KPI-Engine und EKD-Provider; PostgreSQL für tenantgebundene Persistenz und River; Worker im Go-Prozess. Versionierte YAML-Definitionen, verschlüsselte Sync-Credentials. Maßgebliche Entscheidung: [ADR-001](adr/001-v1-baseline.md); Anforderungen: [TRD-001](trd/001-v1.md).

Geplante Auslieferung: eingebettete Vue-Assets im Go Single Binary, Multi-stage Docker ohne Runtime-Node, Railway mit separatem PostgreSQL. Umgebungen/Region/Versionen/Kosten/Retention/Backup/Restore/Secrets-Rotation/Proxyparameter offen. LIVE persistiert keine Energie-/Keydaten; SYNC erst nach Consent.

Deployment-Prototyp erst nach erstem implementiertem Slice vorbereiten: versioniertes Artefakt in Nichtproduktion, Health/Logs/Persistenz, Migration, Wiederherstellung, Rollback und Übergabe nachweisen. Noch kein Deployment-Goal angelegt; Produktivsetzung benötigt separate Freigabe. Es sind weder Betriebsnachweise noch Release-Gates bestanden.

Änderungsprotokoll: 30.11.2026 – initialer dokumentierter Ist-Stand; Querverweise manuell zu prüfen. Nächste Evidenz: [TASK-001](tasks/001-provider-discovery.md).
