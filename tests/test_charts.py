"""Unit tests for scripts/charts.py (stdlib unittest).

The byte-comparison check in CI proves the SVGs match the generator; these
tests prove the generator's axis logic itself is right, which a deterministic
wrong output would hide.
"""

import importlib.util
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
SPEC = importlib.util.spec_from_file_location("charts", ROOT / "scripts" / "charts.py")
charts = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(charts)


class AxisTest(unittest.TestCase):
    def test_fractional_ticks_keep_their_precision(self):
        ticks, limit = charts.nice_axis(1.21, 35.0)
        self.assertEqual([charts.tick_label(tick) for tick in ticks], ["0", "0.5", "1", "1.5"])
        self.assertEqual(limit, 1.5)

    def test_integer_ticks(self):
        ticks, limit = charts.nice_axis(310.2, 56.0)
        self.assertEqual(
            [charts.tick_label(tick) for tick in ticks],
            ["0", "100", "200", "300", "400"],
        )
        self.assertEqual(limit, 400.0)

    def test_renderable_axis_is_not_refused(self):
        for maximum, expected in ((9.1, ["0", "2", "4", "6", "8", "10"]),
                                  (3.7, ["0", "1", "2", "3", "4"])):
            ticks, _limit = charts.nice_axis(maximum, 28.0)
            self.assertEqual([charts.tick_label(tick) for tick in ticks], expected)

    def test_unfittable_axis_fails_closed(self):
        with self.assertRaises(charts.ChartError):
            charts.nice_axis(100000.0, 70.0)

    def test_generation_is_deterministic(self):
        self.assertEqual(charts.build(), charts.build())


if __name__ == "__main__":
    unittest.main()
