# History

Dated record of verification runs for this repository. Numbers refer to the
machine described in [bench/REPORT.md](bench/REPORT.md); they are samples, not
guarantees.

## 2026-11-24

- Verified a clean clone: `./verify.sh --setup` then `./verify.sh` reports
  `OK unofficial-jsoup-go: 91/91`.
- Extended the corpus from 25 to 91 cases: the 71 usable fixtures from the
  pinned upstream commit plus 20 curated ones. The 72nd upstream fixture is
  excluded with the measured reason in
  [bench/evidence/corpus-expansion.md](bench/evidence/corpus-expansion.md).
- Re-recorded the benchmark with 2 warmup runs and 20 measured runs per case;
  median speedup 27.54×, range 8.28×–28.13×. Samples and method are in
  [bench/REPORT.md](bench/REPORT.md).
- Added SPDX copyright tags where they were missing.
