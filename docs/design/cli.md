# Command line

GOVERNS: `cmd/pimvault`, `internal/cli`, `internal/config`

The one binary and its commands: flags, logging, directory resolution, wiring the other packages
together, and what the user sees. Behavior is in [requirements](../requirements.md) PV-105,
PV-109, PV-112, PV-224–PV-228 and PV-231–PV-234
([ADR 0001](../adr/0001-headless-one-shot-go-cli.md)).

## Invariants

- A headless one-shot process: each command runs to completion and exits; nothing stays resident.
- Results on stdout, diagnostics on stderr; plain text logs by default or one JSON object per
  line with `--log-format=json`. Exit codes: 0 success, 1 an error or failed item, 2 skipped items
  or withheld deletions, 3 an account needs `login`.
- Each directory resolves flag > environment variable > `config.toml` > XDG default. `config`
  reads `config.toml` and never writes it; an unknown key is an error. Only `Load` touches the
  filesystem.
- Unknown counts and progress stay unknown in output until proven.

## Structure

- `cmd/pimvault` calls `cli.Run` with a `Runtime` (standard streams, environment, home directory,
  clock, terminal width, provider endpoints and API roots, the IMAP dialer), so tests run the
  whole command line in-process against the fakes.
- One file per command: `login.go`, `backup.go`, `verify.go`, `restore.go` (restore and migrate),
  `account.go`. `datakinds.go` lists an account's data types in summary order and wires each to
  its backup runner and its part of the state. `status.go` renders the per-account status line in
  a terminal and periodic progress lines otherwise.
- `backup` takes the state lock, resolves the accounts and backs them up at the same time (see
  [Concurrency](../architecture.md#concurrency)); `cli` prints the accounts' summary lines in the
  accounts' order.

## Failure handling

A failed account or data type is reported in its summary line and the exit code; the other
accounts and data types run.
