"""Check the complete DrawCanvas sweep on stdin and print a Markdown report."""

import math
import re
import sys
from statistics import median


widths = (981, 982, 983, 992)
masks = ("Transparent", "Even", "Odd", "Opaque")
samples = {
    f"Alignment/w{width}/x{x}/{target}": []
    for width in widths
    for x in (range(16) if width == 982 else (7, 8))
    for target in ("View", "Root")
}
samples.update({f"Stores/{mask}/x{x}": [] for mask in masks for x in range(4, 12)})


def check_round(positions, number):
    if positions.keys() != samples.keys():
        sys.exit(f"Round {number}: missing {sorted(samples.keys() - positions.keys())}")
    first, second = (7, 8) if number % 2 else (8, 7)
    for name, index in positions.items():
        if f"x{first}" not in name.split("/"):
            continue
        other = name.replace(f"/x{first}", f"/x{second}")
        if positions[other] != index + 1:
            sys.exit(f"Round {number}: expected {other} immediately after {name}")


max_bytes = max_allocs = 0
rounds = 0
positions = {}
for line in sys.stdin:
    # Each test process emits PASS after one complete sweep.
    if line.strip() == "PASS":
        rounds += 1
        check_round(positions, rounds)
        positions.clear()
        continue
    if not line.startswith("Benchmark"):
        continue
    fields = line.split()
    if len(fields) != 8 or fields[3::2] != ["ns/op", "B/op", "allocs/op"]:
        sys.exit(f"Unexpected benchmark output: {line.strip()}")
    # Go appends -GOMAXPROCS to the name unless it is running with one CPU.
    name = re.sub(r"-\d+$", "", fields[0]).removeprefix("BenchmarkDrawCanvas2x")
    if name not in samples:
        sys.exit(f"Unexpected benchmark: {name}")
    if name in positions:
        sys.exit(f"Round {rounds + 1}: duplicate {name}")
    positions[name] = len(positions)
    ns = float(fields[2])
    if not math.isfinite(ns) or ns <= 0:
        sys.exit(f"{name}: invalid timing {fields[2]}")
    samples[name].append(ns)
    max_bytes = max(max_bytes, int(fields[4]))
    max_allocs = max(max_allocs, int(fields[6]))

if rounds != 6 or positions:
    sys.exit(f"Expected six complete rounds, got {rounds} with {len(positions)} extra samples")


def timing(name):
    times = samples[name]
    return f"{median(times):,.1f} [{min(times):,g}–{max(times):,g}]"


def paired(a, b):
    changes = [x / y - 1 for x, y in zip(samples[a], samples[b])]
    slower = sum(change > 0 for change in changes)
    return f"{median(changes):+.1%} | {slower}/6"


print(
    f"Median [min–max] in ns/draw, six samples per case. "
    f"Maximum across all {len(samples)} cases was "
    f"{max_bytes} B/op and {max_allocs} allocs/op.\n"
)
print("Paired change is the median of the six within-round changes (time at x=7 / time at x=8 − 1).\n")
print("| Width | Target | x=7 | x=8 | Ratio of medians − 1 | Paired change | x=7 slower |")
print("| ---: | --- | ---: | ---: | ---: | ---: | ---: |")
for width in widths:
    for target in ("View", "Root"):
        a, b = (f"Alignment/w{width}/x{x}/{target}" for x in (7, 8))
        change = median(samples[a]) / median(samples[b]) - 1
        print(f"| {width} | {target} | {timing(a)} | {timing(b)} | {change:+.1%} | {paired(a, b)} |")

print("\n| Opaque columns | x=5 | x=7 | x=8 | Paired change | x=7 slower |")
print("| --- | ---: | ---: | ---: | ---: | ---: |")
for mask in masks:
    control, a, b = (f"Stores/{mask}/x{x}" for x in (5, 7, 8))
    print(f"| {mask} | {timing(control)} | {timing(a)} | {timing(b)} | {paired(a, b)} |")

print("\n<details><summary>All offsets</summary>\n")
print("| Case | ns/draw |")
print("| --- | ---: |")
for name in samples:
    print(f"| {name} | {timing(name)} |")
print("\n</details>")
