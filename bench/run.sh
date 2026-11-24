#!/usr/bin/env bash
# Serialized local benchmark: upstream Java jsoup vs the Go port.
# The claim is valid only for this machine and this run.
set -euo pipefail
cd "$(dirname "$0")/.."
export PATH="${HOME}/.local/go/bin:${PATH}"
[ -f bench/classes/Demo.class ] || javac -cp bench/jsoup.jar -d bench/classes bench/Demo.java
make -s build
python3 - <<'PY'
import json, math, statistics, subprocess, time, platform
from pathlib import Path

cases = sorted(Path("testdata/corpus").glob("*.html"))
source = ["java", "-cp", "bench/jsoup.jar:bench/classes", "Demo"]
target = ["./port/bin/jsoup-go"]

def run(cmd, case, timeout=120):
    t = time.perf_counter()
    p = subprocess.run(cmd + [str(case)], stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL, timeout=timeout)
    if p.returncode != 0:
        raise SystemExit(f"failed: {cmd} {case}")
    return time.perf_counter() - t

def p95(xs):
    xs = sorted(xs)
    return xs[max(0, math.ceil(0.95 * len(xs)) - 1)]

RUNS = 20
WARMUP = 2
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
    results.append({"case": case.name, "source_median_s": sm, "target_median_s": tm,
                    "source_p95_s": p95(src), "target_p95_s": p95(tgt),
                    "speedup": sm / tm if tm else float("inf")})
overall = statistics.median(r["speedup"] for r in results)
payload = {"runs": RUNS, "warmup": WARMUP, "overall_speedup": overall,
           "machine": {"platform": platform.platform(), "python": platform.python_version()},
           "results": results}
Path("bench/results.json").write_text(json.dumps(payload, indent=2) + "\n")
print(json.dumps(payload, indent=2))
PY
