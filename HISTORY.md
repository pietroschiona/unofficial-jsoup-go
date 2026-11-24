# History

Dated record of verification runs for this repository. Numbers refer to the
machine described in [bench/REPORT.md](bench/REPORT.md); they are samples, not
guarantees.

## 2026-11-24

- Verified a clean clone: `./verify.sh --setup` then `./verify.sh` reports
  `OK unofficial-jsoup-go: 25/25`.
- Re-recorded the benchmark with 2 warmup runs and 20 measured runs per case;
  median speedup 27.54×, range 8.28×–28.13×. Samples and method are in
  [bench/REPORT.md](bench/REPORT.md).
- Added SPDX copyright tags where they were missing.
