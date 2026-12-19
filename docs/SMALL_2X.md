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

## Reproduce the comparison

Build the current checkout and v0.11.0 with identical benchmark files.
Run each binary once per round, reversing the order every other round.
The commands below leave the binaries and results in a temporary directory.

```sh
(
set -e
export GOWORK=off
out=$(mktemp -d)
mkdir "$out/base"
git archive v0.11.0 | tar -x -C "$out/base"
cp draw_canvas_bench_test.go sprite_bench_test.go "$out/base/"
(cd "$out/base" && go test -c -o "$out/release.test" .)
go test -c -o "$out/current.test" .
cd "$out"
pwd
compare_draws() {
    for round in 1 2 3 4 5 6; do
        first=release
        second=current
        if [ $((round % 2)) = 0 ]; then
            first=current
            second=release
        fi
        for side in "$first" "$second"; do
            "./$side.test" -test.run '^$' -test.bench "$2" \
                -test.benchmem -test.benchtime="$1" >> "$side.txt"
        done
    done
}
compare_draws 15ms '^BenchmarkSmall2x$'
cases='^BenchmarkSmall(Controls|Art)$|^BenchmarkProjectileBatch$/DrawSprite'
cases="$cases"'|^BenchmarkDrawCanvas$/^(Mountain|Shelter|Transparent|Irregular|Checkerboard)$'
cases="$cases"'|^BenchmarkSpriteCoverage$/^(Dense2x|Sparse2x)$'
compare_draws 85ms "$cases"
compare_draws 150ms '^BenchmarkSmall2x$/^16x(11|12)$/^Mixed$|^BenchmarkSmall2x$/^(3|7)x12$/^Sparse$'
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
and only the constant in the width comparison changed. With the new views,
`drawPixels2x` shrank from 784 to 656 bytes and the general loop moved
128 bytes earlier. [Issue #12](https://github.com/cliffom/turbo-graphics/issues/12)
documents sensitivity to code placement. Recheck in a consumer binary
and on other CPUs before extrapolating these timings.

## Results against v0.11.0

The matrix crosses nine widths with heights 1, 7, 11, 12 and 16, four
coverage patterns and two draw methods. Each case measures one call with
a reused source and destination. All graphics comparisons here measured
**0 B/op and 0 allocs/op** on both sides.

For each case, compare the medians of six runs. The table gives the
median of those percentage changes at each width. Each method covers
20 cases per width. The sparse column combines the ten sparse cases
across both methods. Negative values mean less time per draw.

| Width | DrawSprite | DrawCanvas | Sparse only |
| ---: | ---: | ---: | ---: |
| 3 | +0.2% | −0.1% | +0.5% |
| 4 | −27.8% | −28.2% | −12.6% |
| 5 | −20.3% | −24.9% | −13.0% |
| 6 | −25.0% | −24.5% | −12.0% |
| 7 | −19.1% | −19.7% | −9.7% |
| 8 | −9.1% | −9.4% | −12.0% |
| 9 | −14.2% | −15.3% | −20.5% |
| 12 | −6.6% | −7.2% | −9.4% |
| 16 | −4.8% | −4.5% | −12.8% |

All 160 cases newly using the grouped path had lower medians. A sparse
7×1 canvas saved only 0.10 ns (6.54 to 6.44 ns). The short samples
help identify trends. Small differences with overlapping ranges may
reflect measurement noise.

### Artwork and controls

Median ns/op [minimum–maximum] for the longer 85 ms samples.

| Draw | v0.11.0 | Paired views, cutoff 4 | Change |
| --- | ---: | ---: | ---: |
| 5×7 A, sprite | 31.08 [30.48–32.49] | 24.07 [23.53–24.58] | −22.5% |
| 5×7 A, canvas | 31.11 [30.76–31.56] | 23.80 [23.56–24.42] | −23.5% |
| 5×7 digit 1, sprite | 26.29 [25.74–26.62] | 20.95 [20.70–21.11] | −20.3% |
| 5×7 digit 1, canvas | 26.45 [25.61–26.77] | 21.12 [20.79–21.50] | −20.1% |
| 5×11 laser, sprite | 54.70 [54.17–56.86] | 34.90 [34.41–35.90] | −36.2% |
| 5×11 laser, canvas | 55.70 [53.42–56.93] | 34.84 [34.54–58.79] | −37.5% |
| 5×11 charged, sprite | 55.02 [54.44–55.26] | 34.73 [34.18–35.11] | −36.9% |
| 5×11 charged, canvas | 54.83 [53.41–59.21] | 34.83 [34.40–35.95] | −36.5% |
| 7×12 shot, sprite | 87.53 [86.96–91.14] | 57.27 [56.45–58.04] | −34.6% |
| 7×12 shot, canvas | 90.45 [86.20–91.38] | 57.45 [56.67–57.75] | −36.5% |
| 5×11 region | 55.43 [54.85–57.42] | 35.47 [35.13–35.68] | −36.0% |
| Three projectiles, sprites | 207.65 [201.9–211.1] | 126.30 [125.1–127.4] | −39.2% |

The 32×32 dense and sparse sprite controls took 4.1% and 8.4% less time.
The mountain canvas took 0.8% less. The 1×, 3× and 4× laser controls
ranged from −3.4% to +0.8%. The clipped sprite (+1.2%), flipped sprite
(+1.1%) and 3× canvas (+0.8%) all had overlapping ranges.

### Trade-offs

Width three stayed on the general loop. Six of its ten sparse cases
had slightly higher medians, up to +3.3% for a 3×1 sprite (5.53 to
5.71 ns). The largest absolute sparse increase was 0.59 ns for a
3×16 sprite. All six ranges overlapped. The 3×12 mixed sprite was
8.4% slower in the short runs.

Seven of the 160 cases at widths 8, 9, 12 and 16 had higher medians.
The largest increases were mixed 16×11 and 16×12 draws (+5.1% to
+12.4%). These use the grouped loop in both builds.

Six additional alternating rounds at 150 ms confirmed a cost for those
two specific mixed patterns. The sparse 7×12 improvement also persisted.

| Draw | v0.11.0 ns/op [range] | Paired views ns/op [range] | Change |
| --- | ---: | ---: | ---: |
| 3×12 sparse sprite | 27.33 [26.73–28.04] | 26.94 [26.68–28.02] | −1.4% |
| 3×12 sparse canvas | 26.95 [26.78–28.03] | 27.43 [26.55–29.95] | +1.8% |
| 7×12 sparse sprite | 38.97 [38.74–39.62] | 35.55 [34.86–35.82] | −8.8% |
| 7×12 sparse canvas | 39.11 [38.54–39.36] | 35.29 [34.82–36.00] | −9.8% |
| 16×11 mixed sprite | 79.62 [76.68–83.94] | 86.11 [83.48–91.41] | +8.2% |
| 16×11 mixed canvas | 82.09 [77.92–82.32] | 85.94 [83.64–91.98] | +4.7% |
| 16×12 mixed sprite | 87.89 [82.43–90.46] | 94.84 [90.72–97.79] | +7.9% |
| 16×12 mixed canvas | 86.97 [84.59–91.77] | 89.50 [88.73–95.33] | +2.9% |

The other three heights at width 16 showed no comparable slowdown.
Keeping one grouped renderer avoids splitting the implementation around
two masks on one CPU.
