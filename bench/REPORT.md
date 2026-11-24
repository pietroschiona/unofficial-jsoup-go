# Bench — jsoup HTML parser (Linux, 2026-11-24)

**Claim:** on this machine, in this run, the Go port is faster than the Java
baseline above the 2.0× floor. This is an executional claim, not an
intrinsic property of the port.

## Method

- Baseline: upstream `jsoup.jar` (commit `d90d57521d93`, MIT) through
  `bench/Demo.java`, the same stdio seam as the port.
- Target: `port/bin/jsoup-go`.
- 2 warmup runs per side, then 20 measured runs per case, alternating side
  order.
- p95 = `ceil(0.95 * n) - 1` over the measured samples; medians are reported.
- Serial, one process at a time; no network.
- Startup time is included. Each command launches a fresh process.

## Results

| case | source median | target median | source p95 | target p95 | speedup |
|---|---:|---:|---:|---:|---:|
| attrs-dupe.html | 0.2146 s | 0.0078 s | 0.2647 s | 0.0080 s | **27.54×** |
| foster-table.html | 0.2146 s | 0.0076 s | 0.2647 s | 0.0078 s | **28.13×** |
| entities-escaping.html | 0.2648 s | 0.0320 s | 0.2651 s | 0.0321 s | **8.28×** |

Overall median speedup: **27.54×** (floor 2.0×). Measured range across
cases: **8.28×–28.13×**.

Machine: Linux 7.0.0-43-generic x86_64, Go 1.25.1, Java 25 runtime (the jar's class
files are major 61, i.e. Java 17 target). Recorded medians and p95:
[`evidence/results.json`](evidence/results.json).

## Reproduction

```bash
export PATH="$HOME/.local/go/bin:$PATH"
make bench
```

`bench/run.sh` writes its own run to `bench/results.json`, with the per-run
samples; compare its medians with the recorded ones in
`bench/evidence/results.json`. It exits non-zero below the 2.0× floor.

## Caveats

- Java and Go startup dominate the small inputs; the ratio is not a pure
  parser throughput measurement.
- Different hardware or JVM warm state will change the absolute numbers.
- The 2.0× floor is met on all three cases; the smallest margin is 8.28×.
- One machine, one run. Other runs of the same harness measured 37.1× and
  55.6× overall. The target times are bimodal (about 3.8 ms or 7.8 ms per
  case), so the ratio is unstable; treat the claim as "about 27×–56×" on this
  host, not a single number.

Canonical claim (source: `bench/PUBLIC.json`): **about 27×–56×**.
