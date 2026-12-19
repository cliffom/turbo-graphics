# Small 2× draws

A fully visible, unflipped draw can use the grouped loop as soon as one
group of four source pixels fits. The loop reads two pairs, skips a group
if all four alpha bytes are zero and handles up to three remaining pixels
individually. Narrower rows and flipped draws still use the general loop.
Clipping happens separately.

The renderer in `internal/blit` sets up two views of the destination once
per draw. The second starts one stride later and the first ends one
stride early. The views have matching lengths and capacities, so one
index addresses both rows of a 2× cell. On the tested Go compiler this
also lets the group share bounds checks. No source scan, extra storage
or per-image metadata is needed.

Within a pair the two pixels have disjoint destinations. Writing the
high half first and checking the high bit of the alpha byte gave better
mixed and dense results on this machine. Alpha is always 0 or 255.
Go 1.27.5 on arm64 emitted a single test-and-branch instruction per
pixel instead of extracting the byte and then branching.

The original optimization also moved the native-scale loop in the
compiled binary. Native sprites with solid interiors got slower in
Space Gophers even though the native loop's source was unchanged.
At 1× we now skip transparent pairs as before, then copy consecutive
opaque pairs directly when drawing left to right. The existing pixel
loop handles the rest of the row, including the first mixed pair, odd
tails and horizontal flips. The extra check can cost time on sparse rows.

## Reproduce the comparison

Use one benchmark source for all builds. The six rounds put each binary
in each position twice. The middle build is the initial PR commit
`da12e1c`. The commands run in a subshell and print the temporary results
directory. Run from the repository root with that commit available.

```sh
(
set -e
export GOWORK=off
out=$(mktemp -d)
for ref in v0.11.0 da12e1c; do
    mkdir "$out/$ref"
    git archive "$ref" | tar -x -C "$out/$ref"
    cp draw_canvas_bench_test.go sprite_bench_test.go "$out/$ref/"
    (cd "$out/$ref" && go test -c -o "$out/$ref.test" .)
done
go test -c -o "$out/current.test" .
cd "$out"
pwd
compare_draws() {
    for side in "$@"; do
        "./$side.test" -test.run '^$' -test.bench "$cases" \
            -test.benchmem -test.benchtime="$duration" >> "$side-$duration.txt"
    done
}
rounds() {
    duration=$1
    cases=$2
    compare_draws v0.11.0 da12e1c current
    compare_draws current da12e1c v0.11.0
    compare_draws da12e1c current v0.11.0
    compare_draws v0.11.0 current da12e1c
    compare_draws current v0.11.0 da12e1c
    compare_draws da12e1c v0.11.0 current
}
rounds 220ms '^BenchmarkSmall2x$/^16x(11|12)$/^Mixed$|^BenchmarkSmall2x$/^(3|7)x12$/^Sparse$'
art='^BenchmarkSmall(Controls|Art)$|^BenchmarkNativeDisk$'
art="$art"'|^BenchmarkDrawCanvas$/^(Mountain|Shelter|Transparent|Irregular|Checkerboard)$'
art="$art"'|^BenchmarkProjectileBatch$/DrawSprite|^BenchmarkSpriteCoverage$/^(Dense2x|Sparse2x)$'
rounds 65ms "$art"'|^BenchmarkSpriteRow$/^1x$|^BenchmarkSpriteStrip$'
rounds 12ms '^BenchmarkSmall2x$'
)
```

## Choosing a cutoff

Go 1.27.5, Apple M4 Max, darwin/arm64. The initial sweep changed only
`MinWidth2x` in v0.11.0. Each column shows median ns/op for `DrawSprite`
over six alternating rounds of 30 ms. In sparse rows only the first
pixel is opaque. The last column keeps the cutoff at eight and tries
moving the scale check outside the general pixel loop, using `putPixel2x`
in a separate 2× loop.

| Source | 8 (release) | 4 | 5 | 6 | 7 | Separate loop |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| 4×12 opaque | 51.12 | 34.31 | 50.14 | 50.00 | 51.06 | 48.28 |
| 5×11 laser | 54.53 | 43.45 | 43.48 | 54.61 | 54.20 | 53.47 |
| 5×12 sparse | 33.45 | 37.29 | 37.14 | 32.94 | 33.03 | 33.11 |
| 6×12 sparse | 36.15 | 49.23 | 49.24 | 45.73 | 35.77 | 36.49 |
| 7×12 sparse | 39.33 | 53.12 | 54.48 | 53.31 | 52.47 | 38.92 |
| 7×12 shot | 88.91 | 79.42 | 79.28 | 78.45 | 78.44 | 88.90 |

Five missed the gain at width four. Six and seven also missed the laser.
All lower cutoffs slowed sparse seven-pixel rows. The separate loop added
code with little benefit. Moving the row setup out of the loop addressed
the sparse cost while retaining the existing group and tail code.

In the cutoff sweep, `go tool objdump` showed the same blitter addresses
and only the constant in the width comparison changed. In the initial
PR build `drawPixels2x` shrank from 784 to 656 bytes, moving the general
loop by 128 bytes. The revised 2× function is 624 bytes. Moving functions
alone did not reliably restore native performance. See
[issue #12](https://github.com/cliffom/turbo-graphics/issues/12) for more
on code placement. Only darwin/arm64 was timed.

## Final comparison

Median ns/op [minimum–maximum] for six rounds. Percentages compare the
revised renderer with v0.11.0. All public draw benchmarks measured
**0 B/op and 0 allocs/op**. The mixed and sparse rows use 220 ms samples.
The artwork and disk controls use 65 ms samples.

| Draw | v0.11.0 | Initial PR | Revised | Change |
| --- | ---: | ---: | ---: | ---: |
| 16×11 mixed sprite | 79.39 [76.93–88.34] | 81.45 [79.41–92.78] | 80.62 [73.72–81.68] | +1.6% |
| 16×11 mixed canvas | 79.08 [75.36–80.18] | 82.53 [78.71–86.38] | 79.09 [74.19–83.65] | +0.0% |
| 16×12 mixed sprite | 88.06 [81.40–94.16] | 90.92 [85.69–94.86] | 88.86 [85.97–91.17] | +0.9% |
| 16×12 mixed canvas | 86.14 [82.78–90.24] | 89.91 [88.69–100.20] | 87.54 [86.26–92.12] | +1.6% |
| 7×12 sparse sprite | 38.74 [38.14–39.73] | 35.23 [34.48–38.41] | 36.41 [35.72–38.46] | -6.0% |
| 7×12 sparse canvas | 38.52 [38.40–38.91] | 35.24 [34.47–36.20] | 37.28 [35.72–38.89] | -3.2% |
| 3×12 sparse sprite | 26.81 [26.71–27.68] | 27.23 [26.69–28.15] | 27.30 [26.50–28.86] | +1.8% |
| 3×12 sparse canvas | 26.58 [26.03–26.98] | 27.22 [26.57–27.64] | 26.62 [26.26–26.89] | +0.2% |
| 5×7 A sprite | 30.81 [29.55–32.21] | 24.05 [23.31–25.05] | 21.99 [21.43–23.31] | -28.6% |
| 5×7 A canvas | 31.05 [28.19–32.10] | 24.03 [23.60–25.43] | 22.00 [21.55–22.31] | -29.2% |
| 5×7 digit 1 sprite | 25.54 [25.05–26.45] | 20.96 [20.26–21.71] | 21.75 [21.05–23.06] | -14.8% |
| 5×7 digit 1 canvas | 25.50 [23.31–26.72] | 20.95 [20.67–21.76] | 22.04 [21.16–23.01] | -13.6% |
| 5×11 laser sprite | 54.48 [53.23–56.64] | 35.13 [34.21–36.45] | 31.68 [31.31–32.42] | -41.9% |
| 5×11 laser canvas | 53.63 [52.87–55.42] | 35.33 [34.33–35.53] | 31.73 [31.54–32.36] | -40.8% |
| 5×11 charged sprite | 54.09 [53.34–57.12] | 35.31 [34.65–36.02] | 31.88 [31.46–32.47] | -41.1% |
| 5×11 charged canvas | 54.48 [52.79–57.72] | 35.19 [34.67–35.55] | 31.60 [31.22–32.53] | -42.0% |
| 7×12 shot sprite | 87.36 [86.10–92.60] | 57.20 [56.33–60.69] | 50.18 [49.36–50.79] | -42.6% |
| 7×12 shot canvas | 88.41 [85.94–93.32] | 57.63 [56.50–58.51] | 50.07 [49.67–50.86] | -43.4% |
| 49×49 disk at 1× sprite | 1324.0 [1260.0–1400.0] | 1280.0 [1257.0–1311.0] | 1007.0 [1000.0–1042.0] | -23.9% |
| 49×49 disk at 1× canvas | 1322.5 [1255.0–1392.0] | 1267.0 [1252.0–1342.0] | 1003.5 [998.3–1032.0] | -24.1% |
| 61×61 disk at 1× sprite | 2031.5 [1959.0–2088.0] | 2008.0 [1978.0–2149.0] | 1674.0 [1635.0–1745.0] | -17.6% |
| 61×61 disk at 1× canvas | 1979.0 [1942.0–2049.0] | 1978.5 [1927.0–2395.0] | 1666.5 [1626.0–1751.0] | -15.8% |

The four mixed medians are within 1.6% of the release with overlapping
ranges. In a separate eight-round comparison at 140 ms the revised
medians were 0.8–2.7% lower than the release. These runs do not establish
a consistent speedup or exact parity. Across eight additional masks per
height (PCG seeds 1 and 10 through 17), the median change for 16-pixel
sprites was −2.6% in four exploratory 20 ms rounds.

The revised 7×12 sparse draws and 5×7 digit cost 0.8–2.0 ns more than
the initial PR, but remain faster than v0.11.0. The laser and shot
draws improved further. The 32×32 dense and sparse sprite controls
took 11.1% and 7.7% less time than the release. The mountain canvas
improved by 5.7%. A fully transparent 479×74 source regressed 8.3%
for sprites and 7.9% for canvases. The 3×, 4×, clipped and flipped
controls ranged from −1.8% to +3.0% with overlapping ranges.

At native scale the scrolling strip improved by 15.1%. The pair check
also has a cost when there is little to copy. In additional 20 ms runs
on square sources of sides 5, 16, 49, 61 and 128, the median changes
across both methods were −30.8% for opaque art, +4.5% for transparent
art and +5.7% for one opaque pixel per row in the middle column.

### Width and coverage

Each method covers 20 cases per width. Heights 1, 7, 11, 12 and 16
are crossed with opaque, mixed, sparse and transparent coverage.
Each case compares the medians of six 12 ms samples. The table reports
the median of those percentage changes. The first three columns of
changes compare with v0.11.0. The last compares with the initial PR.
The two rightmost columns combine both methods.

| Width | DrawSprite | DrawCanvas | Sparse only | All vs initial PR |
| ---: | ---: | ---: | ---: | ---: |
| 3 | -0.5% | -0.4% | -1.3% | -1.0% |
| 4 | -28.6% | -25.7% | -13.4% | -0.7% |
| 5 | -24.5% | -23.7% | -11.1% | -0.8% |
| 6 | -22.5% | -20.2% | -10.8% | +0.9% |
| 7 | -22.5% | -21.1% | -8.0% | -1.3% |
| 8 | -9.5% | -9.3% | -8.4% | +0.2% |
| 9 | -14.1% | -15.3% | -18.5% | +0.8% |
| 12 | -12.0% | -11.9% | -9.7% | +0.3% |
| 16 | -11.7% | -10.2% | -9.9% | +0.5% |

At widths four through seven, 159 of 160 medians were lower than the
release. The sparse 7×1 canvas rose from 6.34 to 6.46 ns with overlapping
ranges. The median change across these 160 cases was −23.2% versus
release and −0.4% versus the initial PR. Opaque cases improved by a
further 10.2% at the median. Transparent ones cost 2.1% more than the
initial PR. At wider sizes, the largest increase versus release in the
short matrix was 6.1% for a mixed 16×16 canvas.
