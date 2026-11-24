#!/usr/bin/env bash
# Serialized local benchmark: upstream Java jsoup vs the Go port.
# The claim is valid only for this machine and this run.
#
# Failure is loud: a failed run or a speedup below the floor exits non-zero.
# The floor is a claim check, not a statistic.
set -euo pipefail
cd "$(dirname "$0")/.."
export PATH="${HOME}/.local/go/bin:${PATH}"
if ! command -v java >/dev/null 2>&1; then
  echo "bench: java not found in PATH; it runs the pinned jar" >&2
  exit 1
fi
[ -f bench/classes/Demo.class ] || javac -cp bench/jsoup.jar -d bench/classes bench/Demo.java
make -s build
python3 - <<'PY'
import json, math, os, statistics, subprocess, time, platform
from pathlib import Path

RUNS = 20
WARMUP = 2
MIN_SPEEDUP = float(os.environ.get("MIN_SPEEDUP", "2.0"))
cases = sorted(Path("testdata/corpus").glob("*.html"))
source = ["java", "-cp", "bench/jsoup.jar:bench/classes", "Demo"]
target = ["./port/bin/jsoup-go"]

def run(cmd, case, timeout=120):
    t = time.perf_counter()
    p = subprocess.run(cmd + [str(case)], stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL, timeout=timeout)
    if p.returncode != 0:
        raise SystemExit(f"failed: {cmd} {case}")
    return time.perf_counter() - t

# Nearest-rank p95, as documented in bench/REPORT.md: ceil(0.95 * n) - 1.
def p95(xs):
    xs = sorted(xs)
    return xs[max(0, math.ceil(0.95 * len(xs)) - 1)]

results = []
for case in cases:
    for _ in range(WARMUP):
        run(source, case); run(target, case)
    src, tgt = [], []
    for i in range(RUNS):
        if i % 2 == 0:
            src.append(run(source, case)); tgt.append(run(target, case))
        else:
            tgt.append(run(target, case)); src.append(run(source, case))
    sm, tm = statistics.median(src), statistics.median(tgt)
    results.append({"case": case.name, "metric": "wall",
                    "source_median_s": sm, "target_median_s": tm,
                    "source_p95_s": p95(src), "target_p95_s": p95(tgt),
                    "speedup": sm / tm if tm else float("inf"),
                    "speedup_p95": (p95(src) / p95(tgt)) if tgt else float("inf"),
                    "source_samples_s": src, "target_samples_s": tgt})
overall = statistics.median(r["speedup"] for r in results)
overall_p95 = statistics.median(r["speedup_p95"] for r in results)
payload = {"ok": overall >= MIN_SPEEDUP, "minimum_speedup": MIN_SPEEDUP,
           "runs": RUNS, "warmup": WARMUP, "metric": "wall",
           "overall_speedup": overall, "overall_speedup_p95": overall_p95,
           "machine": {"platform": platform.platform(), "python": platform.python_version()},
           "results": results}
Path("bench/results.json").write_text(json.dumps(payload, indent=2) + "\n")
print(json.dumps(payload, indent=2))
if overall < MIN_SPEEDUP:
    raise SystemExit(f"bench: median speedup {overall:.2f}x is below the {MIN_SPEEDUP:.1f}x floor")
PY
