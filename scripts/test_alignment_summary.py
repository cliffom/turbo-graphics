"""Exercise the paired report without relying on host timing."""

import subprocess
import sys
import unittest
from pathlib import Path


def sample(name, x, seven, eight):
    ns = seven if x == 7 else eight
    return f"BenchmarkDrawCanvas2x{name}-3 100 {ns} ns/op 0 B/op 0 allocs/op"


def sweep():
    # Vary the baseline between rounds so the two percentage columns differ.
    rows = []
    for i, (seven, eight) in enumerate([(120, 100), (200, 200), (600, 400)] * 2):
        step = -1 if i % 2 else 1
        for width in (982, 981, 983, 992):
            offsets = range(16) if width == 982 else (7, 8)
            for target in ("View", "Root"):
                for x in offsets[::step]:
                    rows.append(sample(f"Alignment/w{width}/x{x}/{target}", x, seven, eight))
        for mask in ("Transparent", "Even", "Odd", "Opaque"):
            for x in range(4, 12)[::step]:
                rows.append(sample(f"Stores/{mask}/x{x}", x, seven, eight))
        rows.append("PASS")
    return rows


def summarize(rows):
    return subprocess.run(
        [sys.executable, Path(__file__).with_name("summarize-alignment.py")],
        input="\n".join(rows), text=True, capture_output=True,
    )


class AlignmentSummary(unittest.TestCase):
    def test_paired_change_and_ties(self):
        result = summarize(sweep())
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(result.stdout.count("| +0.0% | +20.0% | 4/6 |"), 8)
        self.assertEqual(result.stdout.count("| +20.0% | 4/6 |"), 12)

    def test_pair_order(self):
        rows = sweep()
        second_round = rows.index("PASS") + 1
        for start, a, b in (
            (0, "w982/x8/View", "w982/x9/View"),
            (0, "w982/x8/View", "w982/x7/Root"),
            (second_round, "w982/x8/View", "w982/x7/View"),
            (0, "Stores/Even/x7", "Stores/Even/x8"),
        ):
            with self.subTest(start=start, a=a, b=b):
                first = next(i for i in range(start, len(rows)) if a in rows[i])
                second = next(i for i in range(start, len(rows)) if b in rows[i])
                bad = rows.copy()
                bad[first], bad[second] = bad[second], bad[first]
                result = summarize(bad)
                self.assertNotEqual(result.returncode, 0)
                self.assertIn("immediately after", result.stderr)

    def test_missing_duplicate_or_truncated_data(self):
        rows = sweep()
        for bad in (rows[1:], rows + rows[:1], rows[:-1], rows[:1] + rows):
            self.assertNotEqual(summarize(bad).returncode, 0)


if __name__ == "__main__":
    unittest.main()
