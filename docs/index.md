# Docs

- [Requirements](requirements.md): what pimvault does today, each line with its tests, and the
  former decision rows (`D…`, `O…`) it carries as aliases.
- [Architecture](architecture.md): how it is built: the overview, the data, the flows across
  modules, and why.
- Design, one doc per module, each starting with the paths it governs:
  [command line](design/cli.md), [sign-in and accounts](design/signin.md),
  [provider clients](design/providers.md), [file formats](design/formats.md),
  [archive](design/archive.md), [backup and verify](design/backup.md),
  [restore and migrate](design/restore.md), [end-to-end test and live tools](design/e2e.md).
- [Decisions](adr/): one ADR per decision that shapes the code, superseded ones kept.
- [Lessons](lessons.md): rules learned the hard way, and problems still open.
- [Incidents](incidents.md): live incidents (data lost, duplicated or misreported, or a wrong
  account touched), with cause, fix and prevention.
- [Research](research/): dated notes with sources; the facts are F-rows in
  [the initial research](research/2026-09-26-initial-research.md), and
  [API quirks](research/api-quirks.md) indexes every provider quirk by API.
