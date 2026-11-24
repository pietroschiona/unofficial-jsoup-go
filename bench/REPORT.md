# Bench — jsoup HTML parser (Linux, 2026-11-23)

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
- Serial, one process at a time; no network; `flock`-protected.
- Startup time is included. Each command launches a fresh process.

## Results

| case | source median | target median | source p95 | target p95 | speedup |
|---|---:|---:|---:|---:|---:|
| attrs-dupe.html | 0.2146 s | 0.0058 s | 0.2647 s | 0.0080 s | **37.07×** |
| foster-table.html | 0.2145 s | 0.0057 s | 0.2148 s | 0.0082 s | **37.83×** |
| entities-escaping.html | 0.2647 s | 0.0320 s | 0.2651 s | 0.0322 s | **8.28×** |

Overall median speedup: **37.07×** (floor 2.0×).

## Reproduction

```bash
export PATH="$HOME/.local/go/bin:$PATH"
make bench
```

## Caveats

- Java and Go startup dominate the small inputs; the ratio is not a pure
  parser throughput measurement.
- Different hardware or JVM warm state will change the absolute numbers.
- The 2.0× floor is met on all three cases; the smallest margin is 8.28×.
