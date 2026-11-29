# Restore and migrate

GOVERNS: `internal/restore`

`restore` writes one account's archive into an account: the same one (`restore`) or another
(`migrate`, Gmail to Outlook.com or back). Behavior is in [requirements](../requirements.md)
PV-150–PV-185; the edge cases are researched in
[restore edge cases](../research/2026-10-25-restore-edge-cases.md).

## Invariants

- The archive is read only: repairs (a missing `Date` or `Message-ID`, an unrepresentable
  recurrence, an unmappable time zone) apply to the copy written, never to the file.
- No invitations or notifications: Gmail mail goes in with `messages.insert`, Google events with
  `events.import` as private copies, Outlook.com events with attendees as Graph drafts
  ([ADR 0011](../adr/0011-how-items-are-written.md)).
- Nothing is written twice: every run merges into what the target has and skips items already
  there, matched by the standards' keys (mail by `Message-ID`, `Date` and `From`; events by UID)
  or by the archive ID pimvault stored in a hidden field when it wrote the item
  ([ADR 0012](../adr/0012-dedupe-by-standard-keys.md)). An interrupted run is resumed by running
  it again.
- Folders and collections map by role, then by name, whatever their case; a name the target
  refuses or reserves is written as `<name> (restored)`.

## Structure

- `restore.go` holds the shared core: the mail dedupe key (`mailKey`) and header normalisation,
  the per-type `Result`, and the dry-run `Planned` callback.
- One writer per target and data type: `gmail.go`, `gcalendar.go`, `gcontacts.go`, `gtasks.go`
  for Google; `outlookmail.go` (IMAP append), `outlookcalendar.go`, `todo.go` and `outlook.go`
  (contacts) for Outlook.com.
- Reading the archive and translating it to each provider's write API: `events.go`,
  `icalgoogle.go`, `icaloutlook.go`, `recurrence.go` (expanding rules Outlook.com cannot hold),
  `vcardgoogle.go`, `vcardgraph.go`, `tasks.go` (task trees from `.ics` files), `header.go`
  (mail header repairs).

## Failure handling

Each failed item and each size-cap skip is logged on stderr and counted; the run goes on and
prints one summary line per data type. Exit 2 when items were skipped, 1 when any failed. A dry
run writes nothing and lists per item what would be written or skipped.
