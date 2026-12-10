# Charts

The two charts in `docs/img/` are generated, not drawn.

## Input and output

Input: `bench/evidence/results.json` (the recorded run) and `bench/PUBLIC.json`
(the published claim). `scripts/charts.py` reads the evidence file and
cross-checks the public claim against it (metric, runs and median); on
disagreement it fails closed and writes nothing. The claim is checked, not
plotted.

Output: `docs/img/speedup.svg` (speedup per case, with the acceptance floor)
and `docs/img/latency.svg` (upstream and Go latency per case). Both use the
same case order as `results`.

## No hand-written numbers

Every value, label and caption written into an SVG comes from the evidence
file. There is no timestamp, no absolute path and no environment value in the
output. Changing a number in the evidence and regenerating changes the chart;
editing an SVG by hand does not survive the next run.

Run `python3 scripts/charts.py` (or `make charts`) after a new measurement,
then commit the regenerated SVGs together with the new evidence. CI and
`make verify` run the drift check; a stale SVG fails closed.

## Drift check

```sh
python3 scripts/charts.py --check
# charts: ok
```

The check regenerates both SVGs in a temporary directory and compares bytes
with the committed files. It never writes in the repository. On the first
difference it prints `charts: FAIL <path> (run: python3 scripts/charts.py)`
and exits 3. Invalid or missing evidence exits 2 with a short message.

## Why a fixed light surface

The images are white with dark text, fixed by design. GitHub does not follow
the reader's theme for repository images in a reliable way, so a transparent
or dark-adaptive chart can become unreadable. The colours mark the series;
text stays primary `#191919` or secondary `#666666`.

## What the charts do not prove

Both charts describe one machine and one measurement: median of N runs after
warmup, with wall-clock time per process run, startup included. They are not a
promise of speedup on another host, workload or version. `bench/PUBLIC.json`
records the published claim and the other observed runs; `bench/REPORT.md`
records the method and the caveats.

## Unit tests

`make charts-test` runs `tests/test_charts.py`: fractional tick labels, the
fail-closed axis, and byte-identical output across two builds. CI runs it.
