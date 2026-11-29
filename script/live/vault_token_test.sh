#!/bin/sh
# Tests for script/live/vault-token's environment checks; none reaches the network.
set -eu
cd "$(dirname "$0")/../.."
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
fail=0

# expect NAME STATUS STDERR-SUBSTRING: runs vault-token with the environment given after it.
expect() {
  name=$1 want=$2 msg=$3
  shift 3
  status=0
  env -i PATH="$PATH" "$@" script/live/vault-token >"$tmp/out" 2>"$tmp/err" </dev/null || status=$?
  if [ "$status" != "$want" ] || ! grep -q "$msg" "$tmp/err" || [ -s "$tmp/out" ]; then
    echo "FAIL $name: status $status (want $want), stderr: $(cat "$tmp/err")" >&2
    fail=1
  fi
}

expect "no secret" 3 "MELISMA_SECRETS_CLIENT_SECRET is not set"
expect "no client ID" 3 "AZURE_CLIENT_ID isn't set" MELISMA_SECRETS_CLIENT_SECRET=stand-in
expect "blank client ID" 3 "AZURE_CLIENT_ID isn't set" MELISMA_SECRETS_CLIENT_SECRET=stand-in "AZURE_CLIENT_ID= "
expect "bad vault name" 2 "not a vault name" MELISMA_SECRETS_CLIENT_SECRET=stand-in AZURE_CLIENT_ID=stand-in "PIMVAULT_E2E_KEY_VAULT=a/b"

[ "$fail" = 0 ] && echo "vault_token_test: ok"
exit "$fail"
