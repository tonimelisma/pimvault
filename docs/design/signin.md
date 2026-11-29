# Sign-in and accounts

GOVERNS: `internal/login`, `internal/oauthflow`, `internal/tokenfile`, `internal/account`

Signing an account in, knowing which account it is, and keeping its tokens. Behavior is in
[requirements](../requirements.md) PV-220–PV-223, PV-229–PV-230 and PV-233–PV-235.

## Invariants

- pimvault uses its own OAuth apps with a paste-URL flow: authorization code with PKCE, the user
  signs in on any device and pastes the loopback address the browser was redirected to; there is
  no device-code flow ([ADR 0004](../adr/0004-own-oauth-apps-paste-url-sign-in.md),
  [ADR 0005](../adr/0005-google-app-in-production-unverified.md)).
- One sign-in requests read and write at once, so it covers backup, restore and migrate; for
  Outlook.com it grants Graph, IMAP and `MailboxSettings.Read`.
- An account is `provider:email`, taken from the sign-in, the email in lower case. The registry
  is the set of token files in the config directory: nothing else lists accounts.
- Token files hold only the OAuth token under a `token` key, mode 0600. A refreshed token is
  saved once; a failed save is logged and the run goes on with the refreshed token
  ([ADR 0016](../adr/0016-upstream-oauth2-with-saving-token-source.md)).

## Structure

- `login` owns the provider OAuth settings (endpoints, scopes, compiled-in client IDs and their
  `config.toml` overrides) and asks the provider who signed in.
- `oauthflow` runs the paste-URL flow and wraps a saved token in a token source that persists
  refreshes, on upstream `golang.org/x/oauth2`. It imports no pimvault package.
- `tokenfile` reads and writes token files atomically.
- `account` owns account identity and the registry: list, find by unique prefix or substring,
  save, remove (keeping the archive and state). For Outlook.com an account has a Graph token and
  an IMAP token.

## Failure handling

A refused refresh means the sign-in is expired or revoked: that account is skipped with a message
to run `login`, the others continue, and the run exits 3.
