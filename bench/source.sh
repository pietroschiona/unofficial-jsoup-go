#!/bin/sh
# Upstream baseline for the bench. Compiles the Java driver once, then runs it.
set -eu
cd "$(dirname "$0")/.."
[ -f bench/classes/Demo.class ] || javac -cp bench/jsoup.jar -d bench/classes bench/Demo.java
exec java -cp bench/jsoup.jar:bench/classes Demo "$1"
