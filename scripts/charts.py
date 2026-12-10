#!/usr/bin/env python3
"""Generate the two benchmark SVGs from bench/evidence/results.json.

Standard library only. Every plotted value, tick, label and footer line comes
from the evidence file; the numeric basis of bench/PUBLIC.json (metric, runs,
median) is cross-checked so the published claim cannot drift from the
measurement. No timestamp, environment
value or absolute path reaches the output, so the same evidence always
produces byte-identical files.

    python3 scripts/charts.py            # rewrite docs/img/*.svg
    python3 scripts/charts.py --check    # exit 3 on drift, 2 on invalid input
"""

from __future__ import annotations

import argparse
import json
import math
import sys
import tempfile
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
EVIDENCE = ROOT / "bench" / "evidence" / "results.json"
PUBLIC = ROOT / "bench" / "PUBLIC.json"
IMG_DIR = ROOT / "docs" / "img"
EVIDENCE_LABEL = "bench/evidence/results.json"
PUBLIC_LABEL = "bench/PUBLIC.json"

WIDTH = 720
PAD = 24
LABEL_W = 168
PLOT_X = PAD + LABEL_W
PLOT_RIGHT = WIDTH - PAD
PLOT_W = PLOT_RIGHT - PLOT_X
ROW_H = 56
BAR_H = 16
BAR_GAP = 6
PLOT_TOP = 100
TITLE_Y = 26
SUBTITLE_Y = 46
LEGEND_Y = 62

SURFACE = "#ffffff"
INK = "#191919"
MUTED = "#666666"
GRID = "#e8e8e8"
AXIS = "#cccccc"
BLUE = "#257de0"
ORANGE = "#f47230"
REFERENCE = "#6b7280"
FONT = "-apple-system, 'Segoe UI', Roboto, Helvetica, Arial, sans-serif"

METHODS = {
    "wall": "wall clock per process run, startup included",
    "loop_ns": "in-process loop, startup excluded",
}
LABELS = {
    "speedup": "speedup.svg",
    "latency": "latency.svg",
}


class ChartError(Exception):
    """Invalid or missing input; the message names the field."""


def number(value: object, name: str) -> float:
    if isinstance(value, bool) or not isinstance(value, (int, float)):
        raise ChartError(f"invalid {name}")
    if not math.isfinite(float(value)):
        raise ChartError(f"non-finite {name}")
    return float(value)


def positive(value: object, name: str) -> float:
    result = number(value, name)
    if result <= 0:
        raise ChartError(f"non-positive {name}")
    return result


def text_field(obj: dict, name: str, where: str) -> str:
    value = obj.get(name)
    if not isinstance(value, str) or not value.strip():
        raise ChartError(f"invalid {where}.{name}")
    return value


def load_json(path: Path, label: str) -> dict:
    try:
        data = json.loads(path.read_text(encoding="utf-8"))
    except (OSError, ValueError) as exc:
        raise ChartError(f"cannot read {label}") from exc
    if not isinstance(data, dict):
        raise ChartError(f"{label} is not an object")
    return data


def load() -> tuple[list[tuple[str, float, float, float]], int, int, float, str, int | None, int | None]:
    data = load_json(EVIDENCE, EVIDENCE_LABEL)
    if data.get("ok") is not True:
        raise ChartError("evidence ok is not true")

    runs = data.get("runs")
    if isinstance(runs, bool) or not isinstance(runs, int) or runs <= 0:
        raise ChartError("invalid runs")
    warmup = data.get("warmup")
    if isinstance(warmup, bool) or not isinstance(warmup, int) or warmup < 0:
        raise ChartError("invalid warmup")
    floor = positive(data.get("minimum_speedup"), "minimum_speedup")
    metric = data.get("metric")
    if metric not in METHODS:
        raise ChartError("unsupported metric")
    scenario_counts = []
    repeat_counts = []

    raw = data.get("results")
    if not isinstance(raw, list) or not raw:
        raise ChartError("results is empty")
    rows = []
    for index, item in enumerate(raw):
        where = f"results[{index}]"
        if not isinstance(item, dict):
            raise ChartError(f"{where} is not an object")
        case = item.get("case")
        if not isinstance(case, str) or not case.strip():
            raise ChartError(f"invalid {where}.case")
        speedup = positive(item.get("speedup"), f"{where}.speedup")
        source = positive(item.get("source_median_s"), f"{where}.source_median_s")
        target = positive(item.get("target_median_s"), f"{where}.target_median_s")
        if not math.isclose(speedup, source / target, rel_tol=0.02):
            raise ChartError(f"{where}.speedup disagrees with its medians")
        count = item.get("scenarios")
        if count is not None:
            if isinstance(count, bool) or not isinstance(count, int) or count <= 0:
                raise ChartError(f"invalid {where}.scenarios")
            scenario_counts.append(count)
        repeat = item.get("repeat")
        if repeat is not None:
            if isinstance(repeat, bool) or not isinstance(repeat, int) or repeat <= 0:
                raise ChartError(f"invalid {where}.repeat")
            repeat_counts.append(repeat)
        rows.append((case, speedup, source, target))
    scenarios = None
    if scenario_counts:
        if len(set(scenario_counts)) != 1:
            raise ChartError("inconsistent scenarios across results")
        scenarios = scenario_counts[0]
    repeat = None
    if repeat_counts:
        if len(set(repeat_counts)) != 1:
            raise ChartError("inconsistent repeat across results")
        repeat = repeat_counts[0]

    public = load_json(PUBLIC, PUBLIC_LABEL)
    for name in ("claim", "date", "host"):
        text_field(public, name, "PUBLIC")
    if text_field(public, "metric", "PUBLIC") != metric:
        raise ChartError("PUBLIC metric disagrees with the evidence")
    if public.get("runs") != runs:
        raise ChartError("PUBLIC runs disagrees with the evidence")
    published_median = positive(public.get("median"), "PUBLIC.median")
    measured_median = statistics_median(row[1] for row in rows)
    if not any(
        math.isclose(published_median, round(measured_median, digits), abs_tol=0.005)
        for digits in (1, 2)
    ):
        raise ChartError("PUBLIC median disagrees with the evidence")
    observed = public.get("observed")
    if not isinstance(observed, list) or not observed:
        raise ChartError("invalid PUBLIC.observed")
    for index, value in enumerate(observed):
        positive(value, f"PUBLIC.observed[{index}]")

    return rows, runs, warmup, floor, metric, scenarios, repeat


def statistics_median(values) -> float:
    ordered = sorted(values)
    middle = len(ordered) // 2
    if len(ordered) % 2:
        return ordered[middle]
    return (ordered[middle - 1] + ordered[middle]) / 2.0


def fmt(value: float) -> str:
    return f"{value:.1f}"


def tick_label(value: float) -> str:
    return f"{value:g}"


def nice_axis(maximum: float, label_px: float) -> tuple[list[float], float]:
    """Return (ticks, limit) with 2-6 round intervals and room for the label."""
    if maximum <= 0:
        raise ChartError("non-positive axis maximum")
    exponent = math.floor(math.log10(maximum))
    for power in (exponent - 1, exponent, exponent + 1):
        for base in (1, 2, 5):
            step = base * (10.0**power)
            intervals = math.ceil(maximum / step)
            if intervals < 2 or intervals > 6:
                continue
            limit = intervals * step
            if maximum / limit > 0.9:
                continue
            if maximum / limit * PLOT_W + 8 + label_px > PLOT_W:
                continue
            ticks = [index * step for index in range(intervals + 1)]
            return ticks, limit
    raise ChartError(f"cannot fit a round axis for maximum {maximum:g}")


def bar_path(left: float, top: float, right: float, height: float, radius: float = 4.0) -> str:
    radius = min(radius, max(0.0, right - left), height / 2.0)
    if radius == 0:
        return f"M {fmt(left)} {fmt(top)} H {fmt(right)} V {fmt(top + height)} H {fmt(left)} Z"
    return (
        f"M {fmt(left)} {fmt(top)} "
        f"H {fmt(right - radius)} "
        f"A {fmt(radius)} {fmt(radius)} 0 0 1 {fmt(right)} {fmt(top + radius)} "
        f"V {fmt(top + height - radius)} "
        f"A {fmt(radius)} {fmt(radius)} 0 0 1 {fmt(right - radius)} {fmt(top + height)} "
        f"H {fmt(left)} Z"
    )


def text_tag(x: float, y: float, value: str, size: float, fill: str = INK,
             anchor: str = "start", weight: str | None = None) -> str:
    attrs = [
        f'x="{fmt(x)}"',
        f'y="{fmt(y)}"',
        f'font-family="{FONT}"',
        f'font-size="{fmt(size)}"',
    ]
    if weight is not None:
        attrs.append(f'font-weight="{weight}"')
    attrs += [f'fill="{fill}"', f'text-anchor="{anchor}"']
    return f'  <text {" ".join(attrs)}>{escape(value)}</text>'


def escape(value: str) -> str:
    return (
        value.replace("&", "&amp;")
        .replace("<", "&lt;")
        .replace(">", "&gt;")
        .replace('"', "&quot;")
    )


def workload_suffix(scenarios: int | None, repeat: int | None) -> str:
    if scenarios and repeat:
        return f" · {scenarios} scenarios × {repeat} repeats"
    if scenarios:
        return f" · {scenarios} scenarios"
    if repeat:
        return f" · {repeat} repeats"
    return ""


def chart_height(rows: int) -> float:
    return PLOT_TOP + rows * ROW_H + 52


def open_lines(title: str, subtitle: str, height: float) -> list[str]:
    return [
        f'<svg xmlns="http://www.w3.org/2000/svg" width="{WIDTH}" height="{fmt(height)}" '
        f'viewBox="0 0 {WIDTH} {fmt(height)}" role="img" aria-label="{escape(title)}">',
        f"  <title>{escape(title)}</title>",
        f'  <rect width="{WIDTH}" height="{fmt(height)}" fill="{SURFACE}"/>',
        text_tag(PAD, TITLE_Y, title, 15, INK, "start", "600"),
        text_tag(PAD, SUBTITLE_Y, subtitle, 12, MUTED),
    ]


def axis_lines(ticks: list[float], limit: float, axis_y: float, suffix: str) -> list[str]:
    lines = []
    for tick in ticks:
        x = PLOT_X + (tick / limit) * PLOT_W
        if tick > 0:
            lines.append(
                f'  <line x1="{fmt(x)}" y1="{PLOT_TOP}" x2="{fmt(x)}" y2="{fmt(axis_y)}" '
                f'stroke="{GRID}" stroke-width="1"/>'
            )
        lines.append(
            text_tag(x, axis_y + 16, tick_label(tick) + suffix, 11, MUTED, "middle")
        )
    lines.append(
        f'  <line x1="{PLOT_X}" y1="{fmt(axis_y)}" x2="{PLOT_RIGHT}" y2="{fmt(axis_y)}" '
        f'stroke="{AXIS}" stroke-width="1"/>'
    )
    return lines


def footer_line(runs: int, warmup: int, extra: str) -> str:
    return (
        f"Median of {runs} runs after {warmup} warmup runs · {extra} · "
        f"source: {EVIDENCE_LABEL}"
    )


def speedup_svg(rows, runs, warmup, floor, metric, scenarios, repeat) -> str:
    height = chart_height(len(rows))
    subtitle = f"{METHODS[metric]} · median of {runs} runs"
    subtitle += workload_suffix(scenarios, repeat)
    maximum = max(max(row[1] for row in rows), floor)
    label_px = max(7.0 * len(f"{fmt(row[1])}×") for row in rows)
    ticks, limit = nice_axis(maximum, label_px)

    lines = open_lines("Measured speedup over upstream", subtitle, height)
    axis_y = PLOT_TOP + len(rows) * ROW_H
    lines += axis_lines(ticks, limit, axis_y, "×")

    floor_x = PLOT_X + (floor / limit) * PLOT_W
    lines.append(
        f'  <line x1="{fmt(floor_x)}" y1="{PLOT_TOP}" x2="{fmt(floor_x)}" y2="{fmt(axis_y)}" '
        f'stroke="{REFERENCE}" stroke-width="1" stroke-dasharray="4 4"/>'
    )
    if floor_x + 6 + 72 > PLOT_RIGHT:
        lines.append(text_tag(floor_x - 6, PLOT_TOP + 11, f"floor {fmt(floor)}×", 10, MUTED, "end"))
    else:
        lines.append(text_tag(floor_x + 6, PLOT_TOP + 11, f"floor {fmt(floor)}×", 10, MUTED))

    for index, (case, speedup, _source, _target) in enumerate(rows):
        row_y = PLOT_TOP + index * ROW_H
        bar_y = row_y + (ROW_H - BAR_H) / 2
        bar_x = PLOT_X + (speedup / limit) * PLOT_W
        lines.append(text_tag(PAD, row_y + ROW_H / 2 + 4, case, 12, INK))
        lines.append(
            f'  <path d="{bar_path(PLOT_X, bar_y, bar_x, BAR_H)}" fill="{BLUE}"/>'
        )
        lines.append(text_tag(bar_x + 6, bar_y + BAR_H / 2 + 4, f"{fmt(speedup)}×", 11, INK))

    lines.append(text_tag(PAD, height - 12, footer_line(runs, warmup, "speedup = upstream median / Go median"), 10, MUTED))
    lines.append("</svg>")
    return "\n".join(lines) + "\n"


def latency_svg(rows, runs, warmup, floor, metric, scenarios, repeat) -> str:
    height = chart_height(len(rows))
    subtitle = "milliseconds · lower is better"
    subtitle += workload_suffix(scenarios, repeat)
    maximum = max(max(row[2], row[3]) for row in rows) * 1000.0
    label_px = max(
        7.0 * max(len(f"{fmt(row[2] * 1000.0)} ms"), len(f"{fmt(row[3] * 1000.0)} ms"))
        for row in rows
    )
    ticks, limit = nice_axis(maximum, label_px)

    lines = open_lines("Latency per case: upstream vs Go port", subtitle, height)
    lines.append(f'  <rect x="{PLOT_X}" y="{LEGEND_Y - 9}" width="10" height="10" fill="{ORANGE}"/>')
    lines.append(text_tag(PLOT_X + 16, LEGEND_Y, "upstream", 12, MUTED))
    lines.append(f'  <rect x="{PLOT_X + 88}" y="{LEGEND_Y - 9}" width="10" height="10" fill="{BLUE}"/>')
    lines.append(text_tag(PLOT_X + 104, LEGEND_Y, "Go port", 12, MUTED))

    axis_y = PLOT_TOP + len(rows) * ROW_H
    lines += axis_lines(ticks, limit, axis_y, "")

    pair_h = 2 * BAR_H + BAR_GAP
    for index, (case, _speedup, source, target) in enumerate(rows):
        row_y = PLOT_TOP + index * ROW_H
        top = row_y + (ROW_H - pair_h) / 2
        upstream_ms = source * 1000.0
        port_ms = target * 1000.0
        upstream_x = PLOT_X + (upstream_ms / limit) * PLOT_W
        port_x = PLOT_X + (port_ms / limit) * PLOT_W
        lines.append(text_tag(PAD, row_y + ROW_H / 2 + 4, case, 12, INK))
        lines.append(f'  <path d="{bar_path(PLOT_X, top, upstream_x, BAR_H)}" fill="{ORANGE}"/>')
        lines.append(text_tag(upstream_x + 6, top + BAR_H / 2 + 4, f"{fmt(upstream_ms)} ms", 11, INK))
        lines.append(f'  <path d="{bar_path(PLOT_X, top + BAR_H + BAR_GAP, port_x, BAR_H)}" fill="{BLUE}"/>')
        lines.append(text_tag(port_x + 6, top + BAR_H + BAR_GAP + BAR_H / 2 + 4, f"{fmt(port_ms)} ms", 11, INK))

    lines.append(text_tag(PAD, height - 12, footer_line(runs, warmup, "values in ms, lower is better"), 10, MUTED))
    lines.append("</svg>")
    return "\n".join(lines) + "\n"


def build() -> dict[str, str]:
    rows, runs, warmup, floor, metric, scenarios, repeat = load()
    return {
        LABELS["speedup"]: speedup_svg(rows, runs, warmup, floor, metric, scenarios, repeat),
        LABELS["latency"]: latency_svg(rows, runs, warmup, floor, metric, scenarios, repeat),
    }


def write(repo: Path) -> None:
    for name, content in build().items():
        (repo / "docs" / "img" / name).write_text(content, encoding="utf-8", newline="\n")


def check(repo: Path) -> int:
    expected = build()
    with tempfile.TemporaryDirectory() as tmp:
        for name, content in expected.items():
            candidate = Path(tmp) / name
            candidate.write_text(content, encoding="utf-8", newline="\n")
            committed = repo / "docs" / "img" / name
            try:
                same = committed.read_bytes() == candidate.read_bytes()
            except OSError:
                same = False
            if not same:
                print(f"charts: FAIL docs/img/{name} (run: python3 scripts/charts.py)")
                return 3
    print("charts: ok")
    return 0


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--check", action="store_true", help="compare, do not write")
    args = parser.parse_args(argv)
    try:
        if args.check:
            return check(ROOT)
        write(ROOT)
    except ChartError as exc:
        print(f"charts: {exc}", file=sys.stderr)
        return 2
    except OSError as exc:
        print(f"charts: cannot write docs/img: {exc}", file=sys.stderr)
        return 2
    print("charts: ok")
    return 0


if __name__ == "__main__":
    sys.exit(main())
