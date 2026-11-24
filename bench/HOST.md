# Benchmark host

Every number in `README.md`, `REPORT.md` and `PUBLIC.json` holds on **this** machine and at
**this** date. It is not a universal number: without the host, a number cannot be verified.

| Field | Value |
|---|---|
| CPU | AMD Ryzen 7 5825U (8 cores / 16 threads, 2.0 GHz base) |
| Governor | `powersave` — variable frequency; it affects both measured sides the same way within one session |
| Load average | 9.7 / 10.0 / 10.2 (1/5/15 min), sampled 2026-11-24 20:03 — shared machine |
| OS | Ubuntu 26.04.1 LTS, kernel 7.0.0-43-generic x86_64 |
| Toolchain | Go 1.25.1 · Java 25 runtime (the jar has class file major 61, target Java 17) |
| Metric | `wall` — wall-clock time per process, **start-up included** on both sides |
| Date | 2026-11-24 |

## Files produced

- `bench/results.json` — the run `./bench/run.sh` writes every time: per-side samples, medians, p95, floor.
- `bench/evidence/results.json` — the run **recorded** as evidence: medians and p95, hashed in `EVIDENCE.md`.
- `bench/PUBLIC.json` — the published claim, derived from the observed runs.

## How to reproduce

```
./bench/run.sh
```

## CI smoke

`.github/workflows/bench-smoke.yml` runs by hand (`workflow_dispatch`) on a shared GitHub
runner: it shows that the benchmark **runs**, it does not measure. Its output **is not a
measurement** and must not be cited anywhere.

## What can skew the ratio

- The `powersave` governor varies the clock: the ratio holds because the two sides alternate
  within one session, not because the machine is stable.
- The background load (~10) stretches absolute times; `run.sh` serialises the sides, so the ratio
  stays comparable while the absolute seconds do not.
- Java and Go pay process start-up: it is inside the `wall` metric by design, not by mistake.
