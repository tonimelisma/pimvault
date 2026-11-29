#!/bin/sh
# Tests for script/design-check against throwaway git repositories. Run by script/verify.
set -u
here=$(cd "$(dirname "$0")" && pwd)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
fails=0

repo() {
  rm -rf "$work/r"
  mkdir -p "$work/r/script" "$work/r/docs/design" "$work/r/internal/a/atest" "$work/r/internal/b" "$work/r/cmd/x"
  cp "$here/design-check" "$work/r/script/"
  for f in internal/a/a.go internal/a/atest/atest.go internal/b/b.go cmd/x/main.go; do echo "package p" >"$work/r/$f"; done
  printf '# A\n\nGOVERNS: `internal/a`, `cmd/x`\n\nText.\n' >"$work/r/docs/design/a.md"
  printf '# B\n\nGOVERNS: `internal/b`\n' >"$work/r/docs/design/b.md"
  (cd "$work/r" && git init -q -b main && git add -A)
}
run() { (cd "$work/r" && script/design-check) >"$work/out" 2>&1; }
pass() { if run; then echo "ok   $1"; else echo "FAIL $1"; cat "$work/out"; fails=$((fails + 1)); fi; }
fail() {
  if run; then echo "FAIL $1 (passed)"; fails=$((fails + 1))
  elif grep -q -- "$2" "$work/out"; then echo "ok   $1"
  else echo "FAIL $1 (no '$2')"; cat "$work/out"; fails=$((fails + 1)); fi
}

repo
pass "every package governed once, subpackages by their parent"

repo
mkdir -p "$work/r/internal/c" && echo "package c" >"$work/r/internal/c/c.go"
fail "an ungoverned package fails" "internal/c: governed by no design doc"

repo
printf '# B\n\nGOVERNS: `internal/b`, `internal/a/atest`\n' >"$work/r/docs/design/b.md"
fail "a package governed by two docs fails" "internal/a/atest: governed by docs/design/a.md, docs/design/b.md"

repo
printf '# B\n\nGOVERNS: `internal/b`, `internal/gone`\n' >"$work/r/docs/design/b.md"
fail "a governed path that does not exist fails" "GOVERNS path internal/gone does not exist"

repo
printf '# B\n\nThis governs `internal/b`.\n' >"$work/r/docs/design/b.md"
fail "a doc without GOVERNS under its title fails" "docs/design/b.md: the line under the title"

[ "$fails" = 0 ] && echo "design-check tests: ok" || { echo "design-check tests: $fails failed"; exit 1; }
