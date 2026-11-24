#!/bin/sh
# Negative test: prove that the check fails when the port output does not match.
#
# It copies the repository to a temporary directory, runs the real setup there,
# then swaps the built CLI for a wrapper that appends one byte to its output and
# updates the recorded binary hash. Corpus, expected bytes and their checksums
# stay untouched, so the unit test and the checksum layer pass and only the
# shell byte comparison in verify.sh can fail.
#
# Exit 0  -> the failure was observed, with the parity message printed.
# Exit 1  -> the check stayed green, or failed for the wrong reason.
set -eu

ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
TMP=$(mktemp -d)
trap 'cd /; rm -rf "$TMP"' EXIT INT TERM

cp -a "$ROOT/." "$TMP/repo"
cd "$TMP/repo"
# .git stays: the check records and re-checks HEAD. The cache is private to this
# run, so the real checkout's setup state is never touched.
export XDG_CACHE_HOME="$TMP/cache"
mkdir -p "$XDG_CACHE_HOME"

if ! timeout 1800 ./verify.sh --setup >"$TMP/setup.log" 2>&1; then
  echo "NEGATIVE FAIL: setup did not complete" >&2
  tail -5 "$TMP/setup.log" >&2
  exit 1
fi

bin=port/bin/jsoup-go
[ -x "$bin" ] || { echo "NEGATIVE FAIL: setup did not produce $bin" >&2; exit 1; }
mv "$bin" "$bin.real"
{
  printf '%s\n' '#!/bin/sh'
  printf '%s\n' '"$0.real" "$@"'
  printf '%s\n' 'code=$?'
  printf '%s\n' "printf 'x'"
  printf '%s\n' 'exit $code'
} > "$bin"
chmod +x "$bin"
cache="$XDG_CACHE_HOME/unofficial-jsoup-go"
mkdir -p "$cache"
sha256sum "$bin" | awk '{print $1}' > "$cache/binary.sha256"

set +e
out=$(timeout 1800 ./verify.sh 2>&1)
code=$?
set -e

if [ "$code" -eq 0 ]; then
  echo "NEGATIVE FAIL: the check stayed green on a wrong output" >&2
  printf '%s\n' "$out" >&2
  exit 1
fi

if ! printf '%s\n' "$out" | grep -qE 'mismatch|line [0-9]+: got|line count:|case count'; then
  echo "NEGATIVE FAIL: the check failed, but not on parity" >&2
  printf '%s\n' "$out" >&2
  exit 1
fi

if printf '%s\n' "$out" | grep -qiE 'FAIL: sha256|differs from setup'; then
  echo "NEGATIVE FAIL: it failed on the checksum layer, not on parity" >&2
  printf '%s\n' "$out" >&2
  exit 1
fi

echo "OK negative: exit $code — $(printf '%s\n' "$out" | grep -m1 -E 'mismatch|line [0-9]+: got|line count:|case count')"
