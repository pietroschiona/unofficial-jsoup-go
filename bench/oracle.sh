#!/bin/sh
# Oracle for one case: runs the pinned jsoup jar through bench/Demo.java.
# The compiled driver is checked against the hash recorded by ./verify.sh
# --setup; this script never compiles or downloads anything.
set -eu
cd "$(dirname "$0")/.."
REPO=unofficial-jsoup-go
CACHE="${XDG_CACHE_HOME:-$HOME/.cache}/$REPO"
arg="${1:?input}"
shift
[ -f "$CACHE/demo-class.sha256" ] && [ -f "$CACHE/classes/Demo.class" ] \
  || { echo "oracle: no compiled Demo; run ./verify.sh --setup" >&2; exit 2; }
[ "$(sha256sum "$CACHE/classes/Demo.class" | awk '{print $1}')" = \
  "$(cat "$CACHE/demo-class.sha256")" ] \
  || { echo "oracle: Demo.class differs from setup; run ./verify.sh --setup" >&2; exit 2; }
exec java -cp "bench/jsoup.jar:$CACHE/classes" Demo "$arg" "$@"
