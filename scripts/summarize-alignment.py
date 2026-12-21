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

max_bytes = max_allocs = 0
for line in sys.stdin:
    if not line.startswith("Benchmark"):
        continue
    fields = line.split()
    if len(fields) != 8 or fields[3::2] != ["ns/op", "B/op", "allocs/op"]:
        sys.exit(f"Unexpected benchmark output: {line.strip()}")
    # Go appends -GOMAXPROCS to the name unless it is running with one CPU.
    name = re.sub(r"-\d+$", "", fields[0]).removeprefix("BenchmarkDrawCanvas2x")
    if name not in samples:
        sys.exit(f"Unexpected benchmark: {name}")
    ns = float(fields[2])
    if not math.isfinite(ns) or ns <= 0:
        sys.exit(f"{name}: invalid timing {fields[2]}")
    samples[name].append(ns)
    max_bytes = max(max_bytes, int(fields[4]))
    max_allocs = max(max_allocs, int(fields[6]))

for name, times in samples.items():
    if len(times) != 6:
        sys.exit(f"{name}: expected 6 samples, got {len(times)}")


def timing(name):
    times = samples[name]
    return f"{median(times):,.1f} [{min(times):,g}–{max(times):,g}]"


print(
    f"Median [min–max] in ns/draw, six samples per case. "
    f"Maximum across all {len(samples)} cases was "
    f"{max_bytes} B/op and {max_allocs} allocs/op.\n"
)
print("| Width | Target | x=7 | x=8 | x=7 vs x=8 |")
print("| ---: | --- | ---: | ---: | ---: |")
for width in widths:
    for target in ("View", "Root"):
        a, b = (f"Alignment/w{width}/x{x}/{target}" for x in (7, 8))
        change = median(samples[a]) / median(samples[b]) - 1
        print(f"| {width} | {target} | {timing(a)} | {timing(b)} | {change:+.1%} |")

print("\n| Opaque columns | x=5 | x=7 | x=8 |")
print("| --- | ---: | ---: | ---: |")
for mask in masks:
    cells = [timing(f"Stores/{mask}/x{x}") for x in (5, 7, 8)]
    print(f"| {mask} | {' | '.join(cells)} |")

print("\n<details><summary>All offsets</summary>\n")
print("| Case | ns/draw |")
print("| --- | ---: |")
for name in samples:
    print(f"| {name} | {timing(name)} |")
print("\n</details>")
