#!/bin/sh
# Negative test: prove that the gate fails when the port output does not match.
#
# It copies the repository to a temporary directory, runs the real setup there,
# then changes ONE expected output and the matching checksum line, so the
# checksum layer passes and only the parity comparison can fail.
#
# Exit 0  -> the failure was observed, with the parity message printed.
# Exit 1  -> the gate stayed green, or failed for the wrong reason.
set -eu

ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
TMP=$(mktemp -d)
trap 'cd /; rm -rf "$TMP"' EXIT INT TERM

cp -a "$ROOT/." "$TMP/repo"
cd "$TMP/repo"
# .git stays: the gate records and re-checks HEAD.

if ! timeout 1800 ./verify.sh --setup >"$TMP/setup.log" 2>&1; then
  echo "NEGATIVE FAIL: setup did not complete" >&2
  tail -5 "$TMP/setup.log" >&2
  exit 1
fi

expected=$(ls testdata/expected/*.out | head -n 1)
printf 'x' >>"$expected"
hash=$(sha256sum "$expected" | cut -d' ' -f1)
awk -v p="$expected" -v h="$hash" '$2 == p { print h"  "$2; next } { print }' \
  testdata/SHA256SUMS >"$TMP/sums"
mv "$TMP/sums" testdata/SHA256SUMS

set +e
out=$(timeout 1800 ./verify.sh 2>&1)
code=$?
set -e

if [ "$code" -eq 0 ]; then
  echo "NEGATIVE FAIL: the gate stayed green on a wrong output" >&2
  printf '%s\n' "$out" >&2
  exit 1
fi

if ! printf '%s\n' "$out" | grep -qE 'mismatch|line [0-9]+: got|line count:|case count'; then
  echo "NEGATIVE FAIL: the gate failed, but not on parity" >&2
  printf '%s\n' "$out" >&2
  exit 1
fi

if printf '%s\n' "$out" | grep -qiE 'FAIL: sha256|differs from setup'; then
  echo "NEGATIVE FAIL: it failed on the checksum layer, not on parity" >&2
  printf '%s\n' "$out" >&2
  exit 1
fi

echo "OK negative: exit $code — $(printf '%s\n' "$out" | grep -m1 -E 'mismatch|line [0-9]+: got|line count:|case count')"
