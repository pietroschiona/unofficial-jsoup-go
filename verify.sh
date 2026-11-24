#!/bin/sh
# Independent verification for unofficial-jsoup-go.
#
#   ./verify.sh --setup   one-time build and Java driver compilation
#   ./verify.sh           unit tests + checksums + 91 corpus cases
#
# There is no --oracle mode: the baseline is a prebuilt jar, not source you can
# compile at a pinned commit in a few seconds. `bench/JAR-PROVENANCE.md`
# records what the jar is and what would be needed to rebuild it.
#
# Only --setup needs a Java toolchain. Both modes need Go: the no-flag run
# compiles and runs the Go tests, and the cache is bound to the git HEAD.
set -eu
ROOT=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
cd "$ROOT"

REPO=unofficial-jsoup-go
BIN=port/bin/jsoup-go
CASES_GLOB='testdata/corpus/*'
EXPECTED_CASES=91
CACHE="${XDG_CACHE_HOME:-$HOME/.cache}/$REPO"

die() { echo "FAIL: $*" >&2; exit 1; }

usage() {
  cat >&2 <<'EOF'
usage: ./verify.sh [--setup]
  (no flag)   unit tests, checksums and corpus parity
  --setup     build the port, compile the Java driver, record hashes
EOF
}

source_hash() {
  git ls-files -- port go.mod | grep -E '\.go$|^go\.mod$' \
    | sort | xargs sha256sum | sha256sum | awk '{print $1}'
}

setup() {
  start=$(date +%s)
  command -v go >/dev/null 2>&1 || die "go not found in PATH"
  command -v javac >/dev/null 2>&1 || die "javac not found in PATH"
  mkdir -p "$CACHE/classes"
  (cd port && go build -trimpath -o bin/jsoup-go ./cmd/jsoup)
  (cd port && go build -trimpath -o bin/select ./cmd/select)
  (cd port && go build -trimpath -o bin/xml ./cmd/xml)
  (cd port && go build -trimpath -o bin/safety ./cmd/safety)
  javac --release 17 -cp bench/jsoup.jar -d "$CACHE/classes" bench/Demo.java
  sha256sum "$CACHE/classes/Demo.class" | awk '{print $1}' > "$CACHE/demo-class.sha256"
  sha256sum "$BIN" | awk '{print $1}' > "$CACHE/binary.sha256"
  source_hash > "$CACHE/source.sha256"
  git rev-parse HEAD > "$CACHE/head"
  echo "setup_elapsed_s: $(( $(date +%s) - start ))"
}

check_cache() {
  [ -f "$CACHE/binary.sha256" ] && [ -f "$CACHE/head" ] && [ -f "$CACHE/demo-class.sha256" ] \
    && [ -f "$CACHE/source.sha256" ] \
    || die "no setup in $CACHE; run ./verify.sh --setup first"
  [ "$(git rev-parse HEAD)" = "$(cat "$CACHE/head")" ] \
    || die "HEAD differs from setup; run ./verify.sh --setup"
  [ "$(source_hash)" = "$(cat "$CACHE/source.sha256")" ] \
    || die "source differs from setup; run ./verify.sh --setup"
  [ "$(sha256sum "$BIN" | awk '{print $1}')" = "$(cat "$CACHE/binary.sha256")" ] \
    || die "binary differs from setup; run ./verify.sh --setup"
  [ "$(sha256sum "$CACHE/classes/Demo.class" | awk '{print $1}')" = \
    "$(cat "$CACHE/demo-class.sha256")" ] \
    || die "Demo.class differs from setup; run ./verify.sh --setup"
}

compare_cases() {
  n=0
  for case in $CASES_GLOB; do
    name=$(basename "$case")
    out="$CACHE/case.out"
    set +e
    "$BIN" "$case" > "$out"
    code=$?
    set -e
    want_code=0
    if [ -f "testdata/expected/$name.code" ]; then
      want_code=$(cat "testdata/expected/$name.code")
    fi
    [ "$code" -eq "$want_code" ] \
      || die "exit code mismatch: $case (got $code, want $want_code)"
    cmp -s "$out" "testdata/expected/$name.out" \
      || die "expected mismatch: $case"
    n=$((n + 1))
  done
  [ "$n" -eq "$EXPECTED_CASES" ] \
    || die "case count $n, expected $EXPECTED_CASES"
  echo "OK $REPO: $n/$n"
}

run() {
  check_cache
  start=$(date +%s)
  (cd port && go test ./...)
  sha256sum -c testdata/SHA256SUMS >/dev/null
  compare_cases
  echo "elapsed_s: $(( $(date +%s) - start ))"
}

case "${1:-}" in
  --setup) setup ;;
  --oracle)
    echo "no --oracle mode: see bench/JAR-PROVENANCE.md" >&2
    exit 2 ;;
  --help|-h) usage ;;
  "") check_cache; timeout 600 "$0" __run ;;
  __run) run ;;
  *) usage; exit 2 ;;
esac
