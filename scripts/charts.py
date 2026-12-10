#!/usr/bin/env python3
"""Render the benchmark charts from bench/evidence/results.json.

Standard library only. Every plotted value and every label comes from the
evidence file; nothing is hard-coded in the SVG output.
"""

from __future__ import annotations

import argparse
import json
import math
import sys
import tempfile
from pathlib import Path
from xml.sax.saxutils import escape, quoteattr

ROOT = Path(__file__).resolve().parent.parent
SOURCE = ROOT / "bench" / "evidence" / "results.json"
IMG_DIR = ROOT / "docs" / "img"
SOURCE_LABEL = "bench/evidence/results.json"

WIDTH = 720
LEFT = 24
LABEL_COL = 168
PLOT_LEFT = LEFT + LABEL_COL
PLOT_RIGHT = WIDTH - LEFT
PLOT_WIDTH = PLOT_RIGHT - PLOT_LEFT
SURFACE = "#ffffff"
PRIMARY = "#191919"
SECONDARY = "#666666"
GRID = "#e8e8e8"
BLUE = "#257de0"
ORANGE = "#f47230"
REFERENCE = "#6b7280"
FONT = '-apple-system, "Segoe UI", Roboto, Helvetica, Arial, sans-serif'
METHODS = {
    "wall": "wall clock per process run, startup included",
    "loop_ns": "in-process loop, nanoseconds per iteration",
}


class ChartError(Exception):
    """Fail-closed input or layout error."""


def fmt(value: float) -> str:
    return f"{value:.1f}"


def positive(data: dict, key: str) -> float:
    value = data.get(key)
    if isinstance(value, bool) or not isinstance(value, (int, float)) or not value > 0:
        raise ChartError(f"invalid {key}")
    return float(value)


def load() -> dict:
    try:
        data = json.loads(SOURCE.read_text(encoding="utf-8"))
    except (OSError, json.JSONDecodeError) as exc:
        raise ChartError(f"cannot read {SOURCE_LABEL}") from exc
    if not isinstance(data, dict):
        raise ChartError("evidence is not an object")
    if data.get("ok") is not True:
        raise ChartError("ok is not true")

    runs = data.get("runs")
    warmup = data.get("warmup")
    if isinstance(runs, bool) or not isinstance(runs, int) or runs <= 0:
        raise ChartError("invalid runs")
    if isinstance(warmup, bool) or not isinstance(warmup, int) or warmup < 0:
        raise ChartError("invalid warmup")
    floor = positive(data, "minimum_speedup")
    metric = data.get("metric")
    if metric not in METHODS:
        raise ChartError("unsupported metric")

    raw = data.get("results")
    if not isinstance(raw, list) or not raw:
        raise ChartError("results empty")
    rows = []
    for item in raw:
        if not isinstance(item, dict):
            raise ChartError("result is not an object")
        case = item.get("case")
        if not isinstance(case, str) or not case:
            raise ChartError("invalid case")
        if 0.6 * 12 * len(case) > LABEL_COL - 8:
            raise ChartError(f"case label too long: {case}")
        rows.append((
            case,
            positive(item, "source_median_s"),
            positive(item, "target_median_s"),
            positive(item, "speedup"),
        ))
    return {
        "rows": rows,
        "runs": runs,
        "warmup": warmup,
        "floor": floor,
        "method": METHODS[metric],
    }


def header(height: int, title: str, desc: str) -> list[str]:
    return [
        f'<svg xmlns="http://www.w3.org/2000/svg" width="{WIDTH}" height="{height}" '
        f'viewBox="0 0 {WIDTH} {height}" role="img" aria-labelledby="chart-title chart-desc">',
        f'  <rect width="{WIDTH}" height="{height}" fill="{SURFACE}"/>',
        f'  <title id="chart-title">{escape(title)}</title>',
        f'  <desc id="chart-desc">{escape(desc)}</desc>',
    ]


def text(lines: list[str], x: float, y: float, value: str, size: float = 12.0,
         fill: str = PRIMARY, anchor: str = "start", weight: str | None = None) -> None:
    attrs = [
        f'x="{fmt(x)}"',
        f'y="{fmt(y)}"',
        f'font-size="{fmt(size)}"',
        f'fill="{fill}"',
        f'text-anchor="{anchor}"',
        f'font-family={quoteattr(FONT)}',
    ]
    if weight:
        attrs.insert(3, f'font-weight="{weight}"')
    lines.append(f"  <text {' '.join(attrs)}>{escape(value)}</text>")


def nice_step(scale_max: float) -> float:
    power = math.floor(math.log10(scale_max))
    for mantissa in (1, 2, 5, 10):
        step = mantissa * 10 ** power
        if scale_max / step <= 4:
            return step
    return 10 * 10 ** power


def axis(lines: list[str], scale_max: float, top: float, bottom: float) -> None:
    step = nice_step(scale_max)
    tick = 0.0
    while tick <= scale_max + step * 1e-9:
        x = PLOT_LEFT + PLOT_WIDTH * tick / scale_max
        lines.append(
            f'  <line x1="{fmt(x)}" y1="{fmt(top)}" x2="{fmt(x)}" y2="{fmt(bottom)}" '
            f'stroke="{GRID}" stroke-width="1"/>'
        )
        text(lines, x, top - 8, f"{tick:g}", 11.0, SECONDARY, "middle")
        tick += step


def bar(x0: float, y: float, tip: float, height: float, radius: float = 4.0) -> str:
    end = max(tip, x0 + radius)
    return (
        f"M {fmt(x0)} {fmt(y)} H {fmt(end - radius)} "
        f"Q {fmt(end)} {fmt(y)} {fmt(end)} {fmt(y + radius)} "
        f"V {fmt(y + height - radius)} "
        f"Q {fmt(end)} {fmt(y + height)} {fmt(end - radius)} {fmt(y + height)} "
        f"H {fmt(x0)} Z"
    )


def value_text(lines: list[str], tip: float, center: float, label: str,
               size: float, allow_inside: bool) -> None:
    width = 0.6 * size * len(label)
    baseline = center + size * 0.35
    if tip + 6 + width <= PLOT_RIGHT:
        text(lines, tip + 6, baseline, label, size, PRIMARY)
    elif allow_inside and tip - 6 - width >= PLOT_LEFT:
        text(lines, tip - 6, baseline, label, size, "#ffffff", "end")
    else:
        raise ChartError(f"label does not fit: {label}")


def footer(lines: list[str], height: float, runs: int, warmup: int) -> None:
    text(lines, LEFT, height - 14,
         f"Median of {runs} runs after {warmup} warmup runs · source: {SOURCE_LABEL}",
         10.5, SECONDARY)


def speedup_svg(ev: dict) -> str:
    rows = ev["rows"]
    count = len(rows)
    height = 118 + 56 * count + 40
    top = 76.0
    bottom = height - 64.0
    scale = max(
        math.ceil(max(row[3] for row in rows) * 1.15),
        math.ceil(ev["floor"] * 1.25),
    )
    desc = (
        f"Horizontal bar chart of {count} cases: "
        + "; ".join(f"{case}: {speedup:.1f} times" for case, _, _, speedup in rows)
        + f". {ev['method']}, median of {ev['runs']} runs after {ev['warmup']} "
        f"warmup runs on one machine. Acceptance floor {ev['floor']:.1f} times."
    )
    lines = header(height, "Measured speedup over upstream", desc)
    text(lines, LEFT, 28, "Measured speedup over upstream", 17, PRIMARY, weight="bold")
    text(lines, LEFT, 48,
         f"{ev['method']} · median of {ev['runs']} runs", 12, SECONDARY)
    axis(lines, scale, top, bottom)

    floor_x = PLOT_LEFT + PLOT_WIDTH * ev["floor"] / scale
    lines.append(
        f'  <line x1="{fmt(floor_x)}" y1="{fmt(top)}" x2="{fmt(floor_x)}" '
        f'y2="{fmt(bottom)}" stroke="{REFERENCE}" stroke-width="1"/>'
    )
    text(lines, floor_x, bottom + 16,
         f"acceptance floor {ev['floor']:.1f}×", 11.0, SECONDARY, "middle")

    block_top = top + (bottom - top - 56 * count) / 2
    for index, (case, _, _, speedup) in enumerate(rows):
        row_top = block_top + 56 * index
        bar_y = row_top + 18.0
        center = bar_y + 10.0
        text(lines, LEFT, center + 4, case, 12, PRIMARY)
        tip = PLOT_LEFT + PLOT_WIDTH * speedup / scale
        lines.append(f'  <path d="{bar(PLOT_LEFT, bar_y, tip, 20)}" fill="{BLUE}"/>')
        value_text(lines, tip, center, f"{speedup:.1f}×", 11.5, allow_inside=True)

    footer(lines, height, ev["runs"], ev["warmup"])
    lines.append("</svg>")
    return "\n".join(lines) + "\n"


def latency_svg(ev: dict) -> str:
    rows = ev["rows"]
    count = len(rows)
    height = 132 + 56 * count + 40
    top = 84.0
    bottom = height - 64.0
    size = 11.5
    largest = max(row[1] * 1000 for row in rows)
    scale = math.ceil(largest * 1.15)
    for _, source, target, _ in rows:
        for seconds in (source, target):
            milliseconds = seconds * 1000
            label = f"{milliseconds:.1f} ms"
            headroom = (0.6 * size * len(label) + 8) / PLOT_WIDTH
            scale = max(scale, math.ceil(milliseconds / (1 - headroom)))

    desc = (
        f"Paired horizontal bar chart of {count} cases: "
        + "; ".join(
            f"{case}: upstream {source * 1000:.1f} ms, Go port {target * 1000:.1f} ms"
            for case, source, target, _ in rows
        )
        + f". Median of {ev['runs']} runs after {ev['warmup']} warmup; lower is better."
    )
    lines = header(height, "Latency per case: upstream vs Go port", desc)
    text(lines, LEFT, 28, "Latency per case: upstream vs Go port", 17, PRIMARY, weight="bold")
    text(lines, LEFT, 48,
         f"median of {ev['runs']} runs after {ev['warmup']} warmup; lower is better",
         12, SECONDARY)
    lines.append(
        f'  <rect x="{fmt(LEFT)}" y="60" width="10" height="10" fill="{ORANGE}"/>'
    )
    text(lines, LEFT + 16, 69, "upstream", 11, PRIMARY)
    lines.append(
        f'  <rect x="{fmt(LEFT + 104)}" y="60" width="10" height="10" fill="{BLUE}"/>'
    )
    text(lines, LEFT + 120, 69, "Go port", 11, PRIMARY)
    axis(lines, scale, top, bottom)

    block_top = top + (bottom - top - 56 * count) / 2
    for index, (case, source, target, _) in enumerate(rows):
        row_top = block_top + 56 * index
        source_y = row_top + 15.0
        target_y = source_y + 14.0
        center = source_y + 13.0
        text(lines, LEFT, center + 4, case, 12, PRIMARY)
        source_tip = PLOT_LEFT + PLOT_WIDTH * source * 1000 / scale
        target_tip = PLOT_LEFT + PLOT_WIDTH * target * 1000 / scale
        lines.append(
            f'  <path d="{bar(PLOT_LEFT, source_y, source_tip, 12)}" fill="{ORANGE}"/>'
        )
        lines.append(
            f'  <path d="{bar(PLOT_LEFT, target_y, target_tip, 12)}" fill="{BLUE}"/>'
        )
        value_text(lines, source_tip, source_y + 6,
                   f"{source * 1000:.1f} ms", size, allow_inside=False)
        value_text(lines, target_tip, target_y + 6,
                   f"{target * 1000:.1f} ms", size, allow_inside=True)

    footer(lines, height, ev["runs"], ev["warmup"])
    lines.append("</svg>")
    return "\n".join(lines) + "\n"


def render(ev: dict) -> dict[str, str]:
    return {"latency.svg": latency_svg(ev), "speedup.svg": speedup_svg(ev)}


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--check", action="store_true",
                        help="regenerate in a temp dir and compare bytes")
    args = parser.parse_args(argv)
    try:
        svgs = render(load())
    except ChartError as exc:
        print(f"charts: {exc}", file=sys.stderr)
        return 2

    if args.check:
        with tempfile.TemporaryDirectory() as temporary:
            staged = Path(temporary)
            for name, content in svgs.items():
                (staged / name).write_text(content, encoding="utf-8")
            for name in svgs:
                committed = IMG_DIR / name
                if not committed.is_file() or committed.read_bytes() != (staged / name).read_bytes():
                    print(f"charts: FAIL docs/img/{name} (run: python3 scripts/charts.py)")
                    return 3
        print("charts: ok")
        return 0

    IMG_DIR.mkdir(parents=True, exist_ok=True)
    for name, content in svgs.items():
        (IMG_DIR / name).write_text(content, encoding="utf-8")
    print(f"charts: wrote {len(svgs)} SVGs")
    return 0


if __name__ == "__main__":
    sys.exit(main())
