# Architecture

How pimvault is built today and why: the overview, the data and the flows that cross modules.
Each module's design, invariants and failure handling are in its own doc under
[`design/`](design/), which starts with the paths it governs. Behavior is in
[requirements](requirements.md); each structural choice links the ADR behind it.

## Components

One binary, `cmd/pimvault`, calls `internal/cli`; everything else is an `internal/` package with
one responsibility ([ADR 0014](adr/0014-one-module-code-adapted-from-onedrive-go.md)). Every
`internal/` package is governed by exactly one design doc (`script/design-check`).

| Design doc | Packages | Owns |
|---|---|---|
| [Command line](design/cli.md) | `cmd/pimvault`, `cli`, `config` | Flags, logging, exit codes, the commands, progress and status lines, directory resolution and `config.toml`. Wires the other packages together. |
| [Sign-in and accounts](design/signin.md) | `login`, `oauthflow`, `tokenfile`, `account` | Provider OAuth settings, the paste-URL PKCE flow, the token source that saves refreshed tokens, token files, account identity and the registry. |
| [Provider clients](design/providers.md) | `gmail`, `gcal`, `gpeople`, `gtasks`, `graph`, `outlookimap`, `googleapi`, `httpretry` | One plain REST client per provider API (IMAP for Outlook.com mail writes), the encoders from provider JSON to `.ics` and `.vcf`, retries. Each has a `…test` fake. |
| [File formats](design/formats.md) | `icalfile`, `vcardfile`, `vtimezone`, `wintz`, `mailheader` | iCalendar envelopes and VTIMEZONEs, vCard writing, Windows-to-IANA zones, lenient mail headers. |
| [Archive](design/archive.md) | `archive`, `atomicfile` | Where items live, case-safe names, long names, atomic writes, the `.deleted` area. |
| [Backup and verify](design/backup.md) | `backup`, `state` | Bringing the archive in line with an account, `verify`, sync state and the run lock. |
| [Restore and migrate](design/restore.md) | `restore` | Writing an archive into an account, with dedupe. |
| [End-to-end test and live tools](design/e2e.md) | `e2e`, `script/live` | The end-to-end tests against the test accounts and the tools that sign them in and seed them. |

`oauthflow`, `tokenfile` and `httpretry` import no other pimvault package, so they can move to
their own repository. `script/release.sh` builds releases
([ADR 0020](adr/0020-attested-releases-from-ci-green-main.md)).

## Data

- **The account** is the source of truth ([ADR 0006](adr/0006-account-is-the-source-of-truth.md)).
- **The archive** (`$XDG_DATA_HOME/pimvault/`): `<account>/{mail,calendars,contacts,tasks}/<collection>/<id>.{eml,ics,vcf}`,
  owned by `archive`. Only item files, a `.folder-name` file for cut long names, and
  `.deleted/<account>/<date>/` for items gone from the account.
- **State** (`$XDG_STATE_HOME/pimvault/`): one JSON file per account (change tokens, label and
  folder maps), owned by `state`; rebuildable by a full listing. The run lock lives here too.
- **Config and sign-ins** (`$XDG_CONFIG_HOME/pimvault/`): `config.toml`, read only; one token
  file per account (mode 0600), owned by `account` through `tokenfile`. For Outlook.com an
  account has a Graph token and an IMAP token.

## Flows

- **login**: `login` builds the provider's OAuth config, `oauthflow.PasteURL` prints the sign-in
  URL and takes the pasted redirect, `login` asks the provider who signed in, `account` saves the
  token under that identity.
- **backup**: `cli` takes the lock, resolves the accounts and backs them up at the same time. Per
  account and data type, `backup` asks the provider client for changes since the stored token
  (or a full listing when there is none, it expired, or a Gmail label was renamed;
  [ADR 0009](adr/0009-change-tokens-with-full-listing-fallback.md)), plans where every item
  belongs, then downloads, moves and keeps aside files one at a time through `archive`,
  withholding mass deletions. The account's state file is saved once its data types have run
  (never in a dry run).
- **verify**: counts per collection in the account and the archive, then reads every file.
- **restore / migrate**: `restore` reads the archive, lists what the target has, matches items by
  the standards' keys and archive IDs, maps folders and collections by role then name, repairs
  copies (never the archive) and writes the rest through the provider's write path.
- **Token refresh**: every request goes through `oauth2.Transport` with `oauthflow`'s saving
  token source, inside `httpretry`, so a retry after a long wait gets a fresh token.

## Concurrency

Accounts run in parallel goroutines; within an account everything is sequential (F83). Each
account has its own state file, archive directory, token source and quota, so they share
nothing but the output, which `cli` orders. One process per state directory, enforced by a lock
file that a crashed run's successor takes over
([ADR 0013](adr/0013-accounts-in-parallel-one-run-per-state.md)).
