# Archive

GOVERNS: `internal/archive`, `internal/atomicfile`

The local archive is pimvault's product: a folder of standard files that stays readable without
pimvault. `archive` decides where every item lives and is the only package that writes, moves or
removes item files; `atomicfile` makes each write crash-safe. Behavior is in
[requirements](../requirements.md) PV-050–PV-065 and PV-106.

## Invariants

- Only standard item files, one per item (`.eml`, `.ics`, `.vcf`), folders as directories, no
  per-item sidecars and no date subdirectories
  ([ADR 0007](../adr/0007-open-formats-one-file-per-item.md)). The only other files are a
  `.folder-name` in a directory whose name had to be cut, and the `.deleted` area.
- Item files are named by the provider's ID with each capital written as `~` plus its lowercase
  letter, so IDs that differ only in case stay apart on case-insensitive filesystems
  ([ADR 0008](../adr/0008-file-names-from-provider-ids.md)). An ID that cannot be a file name fails
  that item (`ValidID`); it is never mangled.
- Layout is account first: `<root>/<account>/{mail,calendars,contacts,tasks}/<collection>/`, with
  `:` in the account ID replaced by `_`. System folders and default collections have fixed names
  (`Inbox`, `Sent`, `Drafts`, `Archive`; `Calendar`, `Contacts`, `Tasks`) whatever the account's
  language or display names.
- A folder name too long for a directory (255 bytes once escaped) is cut at a character boundary
  plus `~` and 8 hex characters of a hash of the full name; the full name is in `.folder-name`,
  which restore reads.
- Every write goes to a temp file in the target directory, is `fsync`ed and renamed into place;
  temp files carry a fixed name pattern so a backup removes an interrupted run's leftovers
  (`atomicfile`). Files are 0600, directories 0700.
- Items gone from the account are moved, not deleted, to `.deleted/<account>/<YYYY-MM-DD>/` under
  the same type and folder directories, and pruned 30 days later
  ([ADR 0010](../adr/0010-deleted-items-kept-aside.md)). The `.deleted` name is no account's, so
  listing accounts, restore, migrate and verify pass it by.

## Structure

- `archive.Store` is one data type's directory of one account with its file extension. `Scan`
  lists what the archive has (item ID → folders); `Write`, `Move`, `Discard` and `Remove` change
  one file at a time; `KeepingAside` gives it the `.deleted` directory for the run's day;
  `CleanTemp` and `PruneEmpty` tidy up after interrupted runs and moves.
- `longname.go` maps folder paths to directory names and back (the cut-name rule and
  `.folder-name`).
- `Accounts` lists the account directories (or symlinks to them); `PruneKeptAside` removes
  kept-aside days older than 30 days for every account.

## Failure handling

A failed write leaves the old file or none, never a partial one, and the next backup removes the
temp file. A missing archive file is downloaded again by the next backup; the archive is a
projection of the account ([ADR 0006](../adr/0006-account-is-the-source-of-truth.md)).
