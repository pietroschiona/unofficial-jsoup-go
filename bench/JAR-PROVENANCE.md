# Jar provenance

The baseline used by the oracle and the benchmark is `bench/jsoup.jar`.

## What it is

| Field | Value |
|---|---|
| SHA-256 | `1f546fcfd479b1a11b370f0293cff12b9b551c1aa317126a3e4c6461093c29c2` |
| Size | 527,220 bytes |
| Entries | 347 |
| Main-Class | `Demo` |
| Created-By | `25.0.5.1 (Ubuntu)` |
| Class file version | major 61 (Java 17) |
| Earliest entry timestamp | 2026-11-04 |

It contains `org/jsoup/Jsoup.class` and the rest of the `org.jsoup` package
built from jhy/jsoup at commit `d90d57521d931db7bf7ee464a4c0a1a9293db088`
(`UPSTREAM.md`). `bench/Demo.java` is compiled against it at
`./verify.sh --setup`.

## How it was built

The jar was built from the pinned source with Maven, using the pinned image
`maven:3.9-eclipse-temurin-17@sha256:c97d0fa42bed8c381518d76d7ca541ff5c6427b21fa93ac6fc4bd68ffb9a258d`
and the exact command in `bench/evidence/rebuild/command.txt`.

## Why the jar is not byte-reproducible

A rebuild from the same commit produced a jar with a different SHA-256
(`bench/evidence/rebuild/jar.sha256`). Maven records timestamps and build
metadata, so two builds of the same source do not have to be byte-identical.

What was checked instead: the rebuilt jar, run through `bench/Demo.java` on
all 25 corpus files, produced outputs byte-identical to every file in
`testdata/expected` (`bench/evidence/rebuild/corpus-diff.txt`, 25 cases,
0 differences). That is behavioural provenance, not byte-level reproduction.

## Limits

- There is no `--oracle` mode for this repository: the recorded expectations
  come from a jar that cannot be rebuilt byte for byte. The checks above show
  that the pinned source reproduces the behaviour, not that the shipped jar is
  the only jar that could.
- The rebuild needs network access to Maven Central and a Docker host. It is
  supporting evidence: `./verify.sh` on a clean clone proves the port against
  the recorded bytes without rebuilding anything.
