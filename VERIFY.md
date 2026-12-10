# Verify this port in 30 minutes

You need: Go 1.25 or newer, a Java 17+ runtime (`javac`) for the setup, and
`git` — the check records and re-checks `HEAD`. Nothing else, no cache, no
account.

1. Get the repository and enter it:
   `git clone https://github.com/pietroschiona/unofficial-jsoup-go`.
2. Build the port and the reference driver once: `./verify.sh --setup`.
   `go` is not on the PATH of a stock machine; put it there with
   `export PATH="$HOME/.local/go/bin:$PATH"`.
3. Run the check: `./verify.sh`.
   Expected: `OK unofficial-jsoup-go: 91/91`, then `elapsed_s:`.
   The first run is slow — about 100 s from a cold Go build cache, because the
   suite compiles and runs 91 cases plus the unit tests. Later runs are about
   40 s.
4. Check that the committed charts match the recorded evidence:
   `python3 scripts/charts.py --check`. Expected: `charts: ok`.
5. Check the corpus checksums: `sha256sum -c testdata/SHA256SUMS`.
   Expected: every line ends with `OK`.
6. Read `EVIDENCE.md`: every published number has its command and the hash of the artifact it came from.

## What the check proves

The port and the pinned upstream jar produce the same bytes on 91 documented
inputs. It does not prove the corpus is exhaustive: it is a declared sample.
CSS selection, XML parsing and the `clean` safelists are covered by unit tests,
not by the corpus.
The speed number is in `bench/PUBLIC.json`, with the run data in
`bench/evidence/results.json`.

## If it fails

The check is fail-closed: a missing tool, a changed binary or one wrong byte
stops it with a non-zero exit. Nothing falls back silently, so a red run is
information, not noise.
