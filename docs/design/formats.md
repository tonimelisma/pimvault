# File formats

GOVERNS: `internal/icalfile`, `internal/vcardfile`, `internal/vtimezone`, `internal/wintz`, `internal/mailheader`

Helpers for the archive's standard formats, shared by the provider renderers and restore. They
hold no provider knowledge. Behavior is in [requirements](../requirements.md) PV-013, PV-121
and PV-179.

## Invariants

- Events, contacts and tasks use standard properties only (RFC 5545, RFC 7986, vCard 4.0);
  provider fields with no standard property are left out
  ([ADR 0007](../adr/0007-open-formats-one-file-per-item.md)).
- A file's bytes are the same from one run to the next for the same item, so unchanged items are
  not rewritten.
- Messages are stored as downloaded; mail headers are read leniently, never rewritten.

## Structure

- `icalfile`: the iCalendar envelope, encoding with VTIMEZONEs, and property helpers that keep
  values within what RFC 5545 and go-ical accept.
- `vtimezone`: a VTIMEZONE for every TZID a file uses, built from Go's time zone database for the
  year of the file's earliest time in that zone (which keeps the bytes stable).
- `wintz`: Windows time zone names (Outlook's) to IANA names with the embedded, unchanged Unicode
  CLDR `windowsZones.xml`; a zone with no mapping is written in UTC at the same instant.
- `vcardfile`: vCard 4.0 writing. go-vcard parses; its encoder is not used because it escapes
  commas in URI values (breaking `data:` photos) and cannot escape semicolons inside structured
  values.
- `mailheader`: the header block of a message, read leniently (everything before the first empty
  line), because providers keep messages Go's `net/mail` refuses.
