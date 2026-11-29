# End-to-end test and live tools

GOVERNS: `internal/e2e`, `script/live`

The end-to-end test runs pimvault against the real throwaway test accounts, and the live tools
sign them in and seed them. The test accounts are the only real accounts any test or probe
touches ([ADR 0018](../adr/0018-e2e-in-github-actions.md),
[ADR 0019](../adr/0019-test-tokens-in-azure-key-vault.md)).

## Invariants

- The tests are behind the `e2e` build tag and run only in the e2e workflow
  (`.github/workflows/e2e.yml`), one run at a time on the test accounts.
- The test tokens live in Azure Key Vault, reached keylessly through GitHub's OIDC token; each
  stored refresh adds a secret version. Nothing is committed: no account name, address or token.
- Logs never show a test account's email or a token: the workflow masks both, and nothing else
  printed may name an account.
- What the tests write into the test accounts has fixed content, so every run writes the same
  items and later runs find them already there. A run stores the tokens it refreshed back in the
  vault when it ends.

## Structure

- `internal/e2e`: the end-to-end tests and the Key Vault client that fetches and stores the
  accounts' tokens (`secrets.go`).
- `script/live/tokens` writes the test accounts' sign-ins from the vault (and masks them in
  workflow logs); `e2elogin` re-signs a test account in through the paste-URL flow; `seed` fills
  the test accounts; `vault-token` renews the cloud session's Key Vault token, signing in as the app
  `AZURE_CLIENT_ID` names (no built-in ID; `vault_token_test.sh` covers its environment checks);
  `google-setup.sh` enables the Google APIs for the maintainer.
