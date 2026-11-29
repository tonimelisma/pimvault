# Backup and verify

GOVERNS: `internal/backup`, `internal/state`

`backup` brings one data type of one account's archive in line with the account; `state` keeps
where the next run continues from. Behavior is in [requirements](../requirements.md)
PV-100–PV-112 and PV-120–PV-121.

## Invariants

- The account is the source of truth; the archive and the state are rebuildable projections. Lost
  or unreadable state costs a full listing, never data
  ([ADR 0006](../adr/0006-account-is-the-source-of-truth.md)).
- The archive mirrors the account exactly: one file per item, no dedupe inside the archive, no
  cutoff date. A message moved between folders moves its file.
- Change tokens are followed where the provider offers them (Gmail history; Graph delta per mail
  folder, contact folder and To Do list; Google Calendar and People sync tokens); the rest is
  listed in full every run (Google Tasks, Outlook calendars). An expired token, a renamed Gmail
  label or an archive changed outside pimvault falls back to a full listing that downloads only
  what is missing ([ADR 0009](../adr/0009-change-tokens-with-full-listing-fallback.md)).
- A deletion never loses an item: it is kept aside for 30 days, and a run that would remove more
  than 20% of a collection of at least 50 items removes none of them unless
  `--allow-deletions` is given ([ADR 0010](../adr/0010-deleted-items-kept-aside.md)). Items moved
  between collections are not deletions.
- One run at a time per state directory: `state.Lock` takes a lock file naming its process; a
  crashed run's lock is taken over ([ADR 0013](../adr/0013-accounts-in-parallel-one-run-per-state.md)).

## Structure

- `Plan` is the deterministic core: from where items should be (ID → folder) and where the
  archive has them (ID → folders) it returns the downloads, moves, deletions and dropped copies.
- Mail has a runner per provider (`GmailMail`, `OutlookMail`) over a shared `mailSync` that
  applies a plan through `archive.Store`, with the mass-deletion guard.
- Calendars, contacts and tasks share `runCollections` over a `collectionSource` per provider
  data type (`GoogleCalendars`, `GoogleContacts`, `GoogleTasks`, `OutlookCalendars`,
  `OutlookContacts`, `OutlookTasks`): list the collections, then per collection a full listing
  or the changes since its token, rendered to `.ics` or `.vcf` by the provider package.
- `Verify` (per type) counts items per collection in the account and the archive; `CheckFiles`
  reads every file (`.ics` and `.vcf` parsed, `.eml` must have a header).
- `state` holds one JSON file per account (`state.Account`: the Gmail history ID and label map,
  each Outlook mail folder's directory and delta link, each collection's directory and token,
  the messages to retry, and the archive's directory and file count, whose change forces a full
  listing) and the run lock.

## Failure handling

- An item that fails is logged and counted, and the run goes on; the token is kept where the
  provider would otherwise skip the item next time (Gmail's `Retry` list, the old token of a
  collection).
- A collection or folder that cannot be listed is counted as failed and keeps its old position;
  the others continue. A data type that fails leaves its part of the state as it was.
- The account's state file is saved once its data types have run, never in a dry run. A dry run
  writes nothing and counts what the next backup would do.
