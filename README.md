# unofficial-jsoup-go

![License: MIT](https://img.shields.io/badge/license-MIT-blue) ![Go 1.25](https://img.shields.io/badge/Go-1.25-00ADD8) ![verified 91/91](https://img.shields.io/badge/verified-91%2F91-brightgreen)
[![CI](https://github.com/pietroschiona/unofficial-jsoup-go/actions/workflows/ci.yml/badge.svg)](https://github.com/pietroschiona/unofficial-jsoup-go/actions/workflows/ci.yml)

An independent Go port of [jsoup](https://jsoup.org/)'s HTML parser and
serializer, upstream `jhy/jsoup` @ `d90d575` (1.24.2-SNAPSHOT), MIT.

This repository is MIT; see [LICENSE](LICENSE) and [NOTICE](NOTICE).

## Not affiliated

This is an unofficial project. It is not affiliated with, endorsed by, or
sponsored by jsoup's author. The name and logo belong to their owner; see
[TRADEMARKS.md](TRADEMARKS.md). The ported work keeps its upstream copyright.

## Proof at a glance

| Corpus cases | Median | Floor | Claim | Date | Host |
| --- | --- | --- | --- | --- | --- |
| 91/91 | 27.5× (20 runs) | 2.0× | about 27x-56x | 2026-11-24 | Linux 7.0.0-43-generic x86_64, Go 1.25.1, Java 25 runtime (jsoup.jar class files major 61) |

Corpus cases: `./verify.sh`. Median, claim, date and host: `bench/PUBLIC.json`.
Floor: `bench/evidence/results.json`.

## How verification works

```mermaid
flowchart LR
  A[input case] --> B[Go port]
  A --> C[upstream jar]
  B --> D[port output]
  C --> E[expected output]
  D --> F{byte compare}
  E --> F
  F -->|equal| G[PASS]
  F -->|different| H[FAIL]
```

Both sides receive the same input. The expected bytes were recorded by running
the upstream jsoup code through its driver at the pinned commit; their hashes
are in `testdata/SHA256SUMS`, and a rebuild from the pinned source can produce
them again (`bench/evidence/rebuild/`). The comparison is byte for byte,
including the exit code.

## Verify in five minutes

Go 1.25 or newer and a Java 17+ runtime for the recorded baseline (the recorded
run used Java 25; the pinned jar targets Java 17). The first
command builds the port, compiles the small Java driver against the pinned jar
and records the toolchain state. It needs no network access; the jar is in the
repository.

```sh
export PATH="$HOME/.local/go/bin:$PATH"
./verify.sh --setup
./verify.sh
# OK unofficial-jsoup-go: 91/91
```

There is no `--oracle` mode here: the baseline is a prebuilt jar that is not
byte-reproducible. [bench/JAR-PROVENANCE.md](bench/JAR-PROVENANCE.md) records
the jar's SHA-256, manifest, entry count and class file version, and a rebuild
from the pinned source that reproduced all 25 outputs of the corpus as it was
then — the corpus has since grown to 91 cases (`bench/evidence/rebuild/`).
That is behavioural provenance, not a claim that the jar can be rebuilt byte
for byte.

Neither command changes a tracked file. `--setup` builds the four binaries
under `port/bin/` (gitignored) and writes the toolchain state to
`${XDG_CACHE_HOME:-$HOME/.cache}/unofficial-jsoup-go`. The no-flag run compiles
and runs the Go tests, so it needs a Go toolchain too; Java is needed only by
`--setup`.
`testdata/SHA256SUMS` records every input, expected output, the jar and the
driver.

## Use it

```go
import "github.com/pietroschiona/unofficial-jsoup-go/port/jsoup"
```

```go
out := jsoup.ParseHTML(html)
```

Build the CLI, which reads a file or stdin and writes serialized HTML:

```sh
cd port && go build -trimpath -o bin/jsoup-go ./cmd/jsoup
./bin/jsoup-go ../testdata/corpus/attrs-dupe.html
```

The commands in `port/cmd` expose the rest: `select` runs CSS selection, `xml`
parses XML, `safety` applies the `clean` safelists, `jsoup` serializes HTML.
See `port/cmd` and [UPSTREAM.md](UPSTREAM.md).

## Performance

The benchmark compares a Java process running the pinned jar with the Go
binary, using wall-clock time per process run, so startup is included. Treat
the ratio as **about 27x-56x**, not a constant; the published claim and the
other observed runs are in `bench/PUBLIC.json`. The method and the raw samples
are in [bench/REPORT.md](bench/REPORT.md) and `bench/evidence/results.json`.

![Measured speedup](docs/img/speedup.svg)
Speedup on the three benchmark inputs; the 91/91 corpus above is the correctness check. Source: `bench/evidence/results.json`; one machine, one measurement, not a promise of speedup.

![Latency per case](docs/img/latency.svg)
Median upstream and Go latency per benchmark input in milliseconds; source: `bench/evidence/results.json`; one machine, one measurement, lower is better.

## Limits

- The jar is fixed by SHA-256 and cannot be rebuilt byte for byte; the rebuild
  in `bench/evidence/rebuild/` proves behaviour, not bytes.
- The corpus is a behaviour sample of 91 inputs, not the full jsoup test suite.
  CSS selection, XML parsing and the `clean` safelists are covered by unit
  tests, not by the 91-case corpus.
- One upstream input considered for the corpus, jsoup fuzz 1580, is not valid
  UTF-8 and the two decoders count replacement characters differently; it is
  excluded, with the measurement in
  [bench/evidence/corpus-expansion.md](bench/evidence/corpus-expansion.md).
- The benchmark includes process startup on both sides.
- This is a demonstration, not a drop-in replacement for every jsoup feature.

## Docs map

- [PROOF.md](PROOF.md) — every claim and the command that checks it.
- [UPSTREAM.md](UPSTREAM.md) — commit, files, what was ported and what was not.
- [REVIEW.md](REVIEW.md) — what was checked, by the author, and known limits.
- [bench/JAR-PROVENANCE.md](bench/JAR-PROVENANCE.md) — jar identity and rebuild.
- [bench/REPORT.md](bench/REPORT.md) — method, per-case numbers, caveats.
- [HISTORY.md](HISTORY.md) — dated record of verification runs.
- [scripts/charts.py](scripts/charts.py) — regenerates and checks both SVGs from the evidence.
- [docs/CHARTS.md](docs/CHARTS.md) — chart inputs, drift check and what the charts do not prove.
- [LICENSE](LICENSE), [NOTICE](NOTICE), [TRADEMARKS.md](TRADEMARKS.md).
