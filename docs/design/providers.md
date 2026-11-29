# Provider clients

GOVERNS: `internal/gmail`, `internal/gcal`, `internal/gpeople`, `internal/gtasks`, `internal/graph`, `internal/outlookimap`, `internal/googleapi`, `internal/httpretry`

One client per provider API, each plain REST/JSON over `net/http`
([ADR 0002](../adr/0002-plain-rest-clients.md)), except Outlook.com mail writes, which go over
IMAP because Graph cannot create received mail. Provider quirks are indexed in
[API quirks](../research/api-quirks.md).

## Invariants

- A client speaks its provider's API and nothing else: it returns provider items, or renders them
  to the archive's standard formats (`gcal`, `gtasks`, `graph` to `.ics`; `gpeople`, `graph` to
  `.vcf`); it never touches the archive or the state.
- Pagination is always followed (`nextPageToken`, `@odata.nextLink`) and change tokens are
  returned to the caller, who stores them.
- Fields pimvault does not model are preserved on writes; only managed fields are written back.
- Every request goes through `httpretry`, which retries throttling and transient server or
  network failures, honoring the provider's `Retry-After`; a refused token refresh is final.
- Graph items are addressed by immutable IDs, which stay the same when an item moves between
  folders.

## Structure

- Google: `gmail` (messages, labels, history, insert; and `Folder`, which picks a message's
  archive folder from its labels), `gcal` (calendars, events, import), `gpeople` (connections,
  contact groups, photos, writes), `gtasks` (lists and tasks); `googleapi` holds what they share:
  GET with JSON decoding, Google's error format and its rate-limit errors.
- Microsoft: `graph` (mail folders and delta, calendars and series, contacts and photos, To Do,
  and their writes); `outlookimap` (IMAP APPEND with XOAUTH2, used only by restore).
- Each client has a fake in its `…test` subpackage that serves the provider's JSON (or, for
  `outlookimaptest`, IMAP with Outlook.com's folders and XOAUTH2), including the quirks pimvault
  relies on. Tests run against the fakes; the live APIs only in the end-to-end test.
- `httpretry` and `googleapi` import no other pimvault package; `httpretry` can move to its own
  repository.

## Failure handling

Errors are wrapped once at the client boundary. `googleapi.APIError` and `graph.APIError` carry
the provider's status and error details, and `ErrNotFound` and `graph.ErrDeltaExpired` name the
cases callers handle themselves (an item gone, a change token to replace with a full listing).
Throttling and quota errors wait and continue in the same run.
