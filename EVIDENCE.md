# Evidence

Every number below has one command and one artifact. The hash is the SHA-256
of the artifact, truncated to 16 hex characters: recompute it with
`sha256sum <artifact>` and compare. There is no automated drift check in this
repository; the comparison is a command you run, not a promise.

Host: Linux 7.0.0-43-generic x86_64, Go 1.25.1, Java 25 runtime (jsoup.jar class files major 61)

| Claim | Command | Last run | Artifact | SHA-256 |
|---|---|---|---|---|
| about 27x-56x | `./bench/run.sh` | 2026-11-24 | `bench/evidence/results.json` | `2bf7bf6762e37365` |
| 91/91 corpus cases identical | `./verify.sh` | 2026-11-24 | `testdata/SHA256SUMS` | `9ab2e884bea8c4f4` |

Reproduce from a clean clone; no cache, no absolute path.

