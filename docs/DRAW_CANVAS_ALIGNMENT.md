# Destination alignment in 2× DrawCanvas

On one Apple M4 Max, the time to draw the Space Gophers mountains
followed the addresses of the 8-byte pixel writes. A four-byte shift
of the backing buffer reversed which viewport was faster. Keep the
current blitter. Splitting each write into two 4-byte writes slowed
both positions, and the gameplay ranges overlapped.

## Reproduce the baseline

Follow [issue #75](https://github.com/cliffom/turbo-graphics/issues/75)
for the exact Space Gophers helper, six orders and commands. Use disposable
copies of Space Gophers `4eb7ea1` and Turbo Graphics `5b48a59`. Only docs
changed between that graphics revision and `0667b6c`. These measurements
used Go 1.27.5, darwin/arm64, macOS 27.2.1 and `GOWORK=off`.

Medians [min–max] of six interleaved samples from one game test binary,
140 ms per cached draw sample and 1,882 ticks per gameplay sample.
Both benchmarks exclude window presentation. All draws and ticks measured
0 B/op and 0 allocs/op.

| 960×720 destination | Parent width | Origin | Mountains, ns/draw | Gameplay, ns/tick |
| --- | ---: | --- | ---: | ---: |
| Root | 960 | 0,0 | 9,618 [9,445–9,852] | 84,324 [83,005–86,229] |
| Full width | 960 | 0,9 | 9,582.5 [9,544–9,723] | 84,042 [83,725–86,527] |
| Direct | 982 | 7,9 | 11,158.5 [10,878–11,264] | 88,807.5 [87,007–90,806] |
| Nested | 982 | 7,9 | 11,099.5 [10,984–11,423] | 87,758.5 [87,352–89,467] |
| Shifted | 982 | 8,9 | 9,481 [9,438–9,870] | 85,914 [84,515–89,960] |
| Wider | 992 | 8,9 | 9,578.5 [9,475–11,583] | 84,551.5 [83,278–138,849] |

Direct cost 17.7% more per draw than shifted, compared with 16.6% in
the issue. It was slower in all six rounds. Gameplay differed by 3.4%
at the median and reversed order once. All samples are included.

## Run on GitHub Actions

Select **Actions → DrawCanvas 2x alignment → Run workflow** and choose
the branch to measure. The [manual workflow](../.github/workflows/bench-alignment.yml)
runs on `macos-26` (arm64) and `macos-26-intel` (amd64). Each job checks
the Go architecture and records the CPU reported by the runner, macOS
version, Go version and commit. Pushes and pull requests skip this workflow.

Read each job summary or download its `alignment-<runner>-<attempt>`
artifact for `environment.txt`, `raw.txt` and `summary.md`. The **paired
change** is the median of the six within-round changes, each calculated
as `time(x=7) / time(x=8) − 1`. Positive values mean x=7 took longer.
The summary also counts how often x=7 was slower and retains the
original ratio of medians for comparison. Check the ranges and repeat
on the same commit to judge variation on hosted VMs.
Confirm the CPU differs from the baseline before drawing conclusions.
Timings have no pass threshold. The summary requires six complete
rounds of 76 cases and checks the order of every x=7 and x=8 pair.

## Isolate the destination

Run from the Turbo Graphics root. The workflow uses the same scripts.
The script builds one binary and starts it once per round. Each width
and target (view or root) gets consecutive 100 ms samples at x=7 and
x=8 on the same backing buffer. The four store masks use the same
schedule. Rounds 1, 3 and 5 sweep offsets in ascending order (7 then 8).
Rounds 2, 4 and 6 reverse the sweep (8 then 7). This keeps each pair
close in time and balances which offset runs first. Setup stays outside
the timed loops. The optional summary uses Python 3.9 or newer.

```sh
out=$(mktemp -d)
sh scripts/bench-alignment.sh > "$out/raw.txt"
python3 scripts/summarize-alignment.py < "$out/raw.txt"
```

To inspect the generated stores, rebuild with the same settings.

```sh
GOWORK=off go test -c -o "$out/align.test" .
go tool objdump -s 'blit\.drawPixels2x$' "$out/align.test"
```

## Local M4 Max results

The original measurements below grouped even and odd offsets in separate
processes. Use the [earlier summary script](https://github.com/cliffom/turbo-graphics/blob/6494f76d5b1ce04ed3ddc13156ae3f20d3435101/scripts/summarize-alignment.py)
for raw files from that schedule.

Each pair writes the same root pixels via a view at (x,9) drawing at
(0,524) and its parent drawing at (x,533). The 22 pairs differed by
less than 1% each. At width 982 across x=0…15, even view medians were
9,460–9,550 ns and odd medians were 10,951–11,298 ns. All 76 cases
measured zero allocations. Times below are medians in ns/draw over six runs.

| Parent width | Stride in bytes | View x=7 | View x=8 | Root x=7 | Root x=8 |
| ---: | ---: | ---: | ---: | ---: | ---: |
| 981 | 3,924 | 10,087 | 10,051 | 10,076.5 | 10,045 |
| 982 | 3,928 | 10,994 | 9,500.5 | 11,029 | 9,448 |
| 983 | 3,932 | 10,015.5 | 10,048.5 | 10,107 | 10,060 |
| 992 | 3,968 | 11,192.5 | 9,515 | 11,289 | 9,499 |

## Why position matters

[`View`](../canvas.go) slices the pixel buffer and retains the stride.
For a fully visible, unflipped 480×74 source, [`drawPixels2x`](../internal/blit/blit.go)
duplicates each opaque pixel with one `PutUint64` per output row.
The arm64 binary uses `MOVD` stores. For source column i on absolute
output row r the address is `base + r*stride + 4*x + 8*i`.

With an 8-byte-aligned base and even parent width, x=7 puts every
store four bytes off alignment. At x=8 all are aligned. Odd widths
alternate alignment every row, so each 2× cell gets one of each.
On the game mask at width 982, 22,878 of 45,756 writes at x=7 span a
16-byte boundary, compared with zero at x=8.

The stripe controls at width 992 distinguish two origins that are
both four bytes off alignment. For even source columns, stores at x=5
start at byte 4 modulo 16 and fit within 16 bytes. At x=7 they start
at byte 12 and cross the boundary. Switching to odd columns reverses
this prediction. The timing follows it. Larger boundaries are crossed
by a subset of these writes, so these data cannot identify a particular
CPU structure or assign the entire cost to one boundary size.

| Opaque columns | x=5, ns/draw | x=7, ns/draw | x=8, ns/draw |
| --- | ---: | ---: | ---: |
| None | 3,074.5 | 3,052 | 3,059 |
| Even | 9,823.5 | 12,919.5 | 9,769.5 |
| Odd | 13,023.5 | 9,882.5 | 9,802.5 |
| All | 15,822 | 16,420 | 12,963.5 |

Two additional disposable tests used the game's actual cached RGBA
pixels, a 982-wide parent and six samples per case.

- Keeping the coordinates fixed and advancing the start of the root
  pixel slice by four bytes reversed direct x=7 / x=8 medians from
  11,096 / 9,574 to 9,577 / 11,417 ns. Nested views reversed too.
  Full-buffer comparisons against individually expanded pixels checked
  transparency, guards and the shared dirty flag.
- In a test-only copy of the grouped loop, writing each pixel with
  `PutUint32` in top, bottom, top+4, bottom+4 order produced four
  `MOVW` stores. The original loop took 11,315 / 9,767 ns and the
  split loop took 14,802 / 14,643.5. The gap shrank, but doubling store
  count cost more at both positions. This comparison times the loops
  directly, separately from the public-method baseline.

For a layout that can move freely, try an even absolute destination x
on an even-width parent and measure the whole workload. Preserve exact
coordinates, stride and clipping in the library. Before considering a
special path, repeat on a second CPU and show a whole-program benefit
while retaining aligned throughput, pixel equivalence and zero allocations.
