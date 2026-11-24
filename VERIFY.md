# Verify this port in 30 minutes

You need: Go 1.25 or newer, a Java 17+ runtime (`javac`) for the setup, and
`git` — the check records and re-checks `HEAD`. Nothing else, no cache, no
account.

1. Get the repository and enter it: `git clone <repository-url>`.
2. Build the port and the reference driver once: `./verify.sh --setup`.
3. Run the check: `./verify.sh`.
   Expected: `OK unofficial-jsoup-go: 91/91`, then `elapsed_s:`.
   If `go` is not on your PATH, put it there first:
   `export PATH="$HOME/.local/go/bin:$PATH"`.
4. Check the corpus checksums: `sha256sum -c testdata/SHA256SUMS`.
   Expected: every line ends with `OK`.
5. Read `EVIDENCE.md`: every published number has its command and the hash of the artifact it came from.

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
