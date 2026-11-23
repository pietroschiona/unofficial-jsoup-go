# unofficial-jsoup-go

An **unofficial, independent Go port** of [jsoup](https://jsoup.org/)'s HTML
parser and serializer. Not affiliated with or endorsed by jsoup's author.

- Upstream: `jhy/jsoup`, commit `d90d57521d931db7bf7ee464a4c0a1a9293db088`
  (1.24.2-SNAPSHOT), MIT.
- This repository: MIT, see [LICENSE](LICENSE) and [NOTICE](NOTICE).
- Scope: HTML parsing, serialization, CSS selection, XML parsing and the
  `clean` safelists, exposed through four stdio commands.
- Method: frozen corpus of 25 upstream-derived cases; the expected bytes come
  from upstream jsoup, not from this port.

## Why it exists

The showcase demonstrates a repeatable port method: a narrow, deterministic
stdio seam, a corpus frozen before the port, and byte-for-byte comparison
against the upstream implementation. It is a demonstration, not a drop-in
replacement for every jsoup feature.

## Build and test

Go 1.25 or newer, no third-party dependencies.

```bash
export PATH="$HOME/.local/go/bin:$PATH"
cd port
go build -trimpath -o bin/jsoup-go ./cmd/jsoup
go test ./...
```

The corpus test runs all 25 frozen cases:

```bash
cd port && go test -run TestFrozenCorpus -v
```

## Commands

```bash
# HTML -> serialized HTML
./port/bin/jsoup-go testdata/corpus/attrs-dupe.html

# CSS select: first line = selector, rest = HTML
printf 'p\ntext<p class=x>one</p><p>two</p>\n' | ./port/bin/select

# XML -> serialized XML
printf '<r><a>x</a></r>' | ./port/bin/xml

# Safelist clean: first line = basic|simpleText|relaxed, rest = HTML
printf 'basic\n<p onclick=x>ok <script>bad()</script></p>\n' | ./port/bin/safety
```

## Benchmark

`bench/` contains the upstream jar and the Java driver used as the baseline.
The benchmark is local and serialized; the claim is only about this machine
and this run.

```bash
make bench
```

## License and provenance

This is a derivative work of jsoup. jsoup is MIT-licensed; the port keeps the
same license and preserves the upstream copyright notice in [NOTICE](NOTICE).
Upstream commit, files and method are recorded in [UPSTREAM.md](UPSTREAM.md).
The name "jsoup" and its logo belong to their owner; see
[TRADEMARKS.md](TRADEMARKS.md).

## Status

Private preview. No release, no package publication, no network access at
runtime. The port is deterministic and writes only to stdout/stderr.
