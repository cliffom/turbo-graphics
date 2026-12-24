# Reviewing the rendering optimizations

These are offscreen measurements for [milestone 6](https://github.com/cliffom/turbo-graphics/milestone/6).
They exclude presentation, device polling and audio. See the
[release review policy](CONTRIBUTING.md#performance-regression-review)
for the decision rules and shell loop.

## Reproduce the comparisons

Use an idle Apple M4 Max on AC power, macOS 27.2.1 arm64, Go 1.27.5,
benchstat 331cfee220ce, GOWORK off, CGO_ENABLED=0, GOMAXPROCS=1 for
timing and empty GOFLAGS. No race detector or profiling during timing.
The host rejected x86_64 execution. Keep these results specific to arm64.

Use git archive for each tree. The reference is 5cf44eb (policy only,
after main 1b7f49b and v0.21.1 at 702c804). The production Go files
also match v0.21.0. Apply each implementation commit separately to the
reference, or use all three in sequence. Copy the matching public
benchmarks into both sides. Run each binary once to warm it up, then
six times at 100 ms, reversing the order on even rounds. Use these
filters with the contribution guide recipe.

```sh
export GOWORK=off CGO_ENABLED=0 GOMAXPROCS=1 GOFLAGS=''
go test -run '^$' -bench '^Benchmark(Shapes|FillBaseline|Pattern.*|SolidSpans)$' -benchmem -benchtime=100ms .
go test -run '^$' -bench '^BenchmarkGlyphScale$' -benchmem -benchtime=100ms .
go test -run '^$' -bench '^BenchmarkFillLayout$' -benchmem -benchtime=100ms .
```

The [measurement table](optimization.csv) records paired medians,
benchstat interval widths, p-values, absolute and relative differences,
allocation medians, decimal MB/s and estimated budget shares. CI columns
give the larger relative distance from median to either end of the 95%
interval, rounded by benchstat. Read p=0.000 as p<0.001. Counts are one
operation per frame unless marked otherwise. FillBaseline uses a
hypothetical 1,000 calls. Packed 960×8 and 960×64 use 90 and two
calls respectively to model the sky and HUD. A full replay contributes a fraction of an
operation per frame. Do not add overlapping rows.

The prefix names the series. The suffix identifies a build, sometimes
prefixed by the consumer name. In history, old and pat mean 7306c23
and v0.15.0, twenty and stable mean v0.21.0 and v0.21.1. Main, policybase,
ref and row use unchanged production code. Extra denotes the radius
sweep. Shape and fast use packed spans, alt the retained glyph switch,
rect the retained fill change and together the combined renderer.
Experimental builds include hoist (duplicate loops), span (pairs),
short (pairs up to 64), glyph (explicit fourth case), allrect (unbounded
doubling), chunk (bounded copies) and loop (final copy loop). Oldglyph and oldrect apply the
issue prototypes to v0.21.0.

The screen column flags large observed losses for inspection. Accept
below-screen changes and treat uncertain rows as inconclusive unless
discussed below. In particular the historical arc and outline increases
(up to 144 ns) predate this patch. They are controls here. No historical
timing difference between versions with identical production sources
establishes a code effect.

Use temporary git archives of Space Gophers at
[turbo-graphics-v0.21.0-baseline](https://github.com/cliffom/space-gophers/tree/83fb073511880db5e39fc14b39b8c496ebe84076)
and [Gotris](https://github.com/cliffom/gotris/tree/da617fd1b499c19541fe9f6713d8981e8408ada4).
From each temporary game root set TG to an absolute library tree and
GAME to space-gophers or gotris. Use a new output directory per build.

```sh
out=$(mktemp -d)
cp go.mod "$out/game.mod"
cp go.sum "$out/game.sum"
go mod edit -modfile="$out/game.mod" -replace="github.com/cliffom/turbo-graphics=$TG"
go test -modfile="$out/game.mod" -count=1 ./...
go test -modfile="$out/game.mod" -c -o "$out/game.test" "./cmd/$GAME"
```

Alternate the binaries as above. For Space Gophers select
`^Benchmark(Text|HUDNumbers|HUD|Title|SkyGradient|Gameplay|TitleLettering|Swarm)$`
and separately `^BenchmarkFullWave$/^Reused$`.
For Gotris use `^Benchmark(DrawScore|DrawFrame|DrawTitle|Gameplay|Label2x)$`.
Normalize wave time over 1,882 frames and Gotris Gameplay over 120.
The separate Space Gophers correctness replay includes 192 additional
cases. For local examples benchmark the unchanged initial draw in a
b.Loop with setup outside, calling drawBoard in scoreboard and rally.draw
in bricks. Neither calls TextWithStyle.

In a separate trace build, subtract counts from one iteration from
those for two to exclude setup. Count nonempty glyph cells by scale
and visibility, and rectangles by clipped width, height and byte stride.

| Workload | Visible styled cells per operation | Rectangle path |
| --- | --- | --- |
| Space Gophers Text / HUDNumbers | 5 at 2× and 6 at 3× / 14 at 3× | None |
| HUD | 39 at 2× and 14 at 3× | Two 960×64 and two 960×2, stride 3,840, plus partial icons |
| SkyGradient | None | 90 packed 960×8 bands |
| Title | 39 at 2×, 2 at 3× and 20 at 4× | Gradient and 960×48 plus partial rectangles |
| Gameplay | Same as HUD | Gradient and HUD plus partial rectangles |
| Swarm / TitleLettering | None | Partial / none |
| Gotris DrawScore | 25 at 2× and 12 at 3× | Partial, including 185×31 on stride 3,600 |
| Gotris Gameplay | 45 at 2× and 86 at 3× | 2,092 partial, including 28×28 on stride 3,600 |
| Gotris DrawTitle / Label2x / DrawFrame | 6× / 2× / none | Partial or none |
| Text Scoreboard | TextScaled at 2× and 3× | 320×180 clear on stride 1,280 plus small blocks |
| Brick Breaker | Text at 1× | 640×480 clear on stride 2,560 and 40 partial 70×22 bricks |

## Solid shapes (#60)

The first series ran 7306c23, v0.15.0, v0.21.0, v0.21.1, main and
the policy build in alternating forward and reverse order. The original
had no patterns. Here are small public fills in ns/op. The last pair
is a separate alternating confirmation of 8c4e2d1. Both columns show
benchstat's 95% interval as a percentage of the median.

| Fill | 7306c23 | v0.15.0 | Policy | Paired control | Packed spans | Change |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Circle | 1,636 | 1,817 | 1,778 | 1,764.5 ±9% | 910.9 ±4% | −48.37% |
| Ellipse | 1,184 | 1,317 | 1,260 | 1,253 ±8% | 712.3 ±5% | −43.15% |
| Pie slice | 2,666 | 2,956 | 2,896 | 2,889 ±4% | 2,075 ±1% | −28.18% |
| Sector | 1,054 | 1,107 | 1,104 | 1,112 ±3% | 864.4 ±1% | −22.27% |
| Rounded rectangle | 1,721 | 1,755 | 1,674 | 1,673 ±3% | 1,674 ±2% | inconclusive |

The historical +11% circle change costs about 0.181 ms at a hypothetical
1,000 draws. The pie slice would cost 0.290 ms at that volume, crossing
both screens if representative. Neither game showed that load.
All four targeted improvements had p=0.002 and zero bytes and allocations.
At the same stress count the circle saves an estimated 0.854 ms
(5.1% of 60 Hz or 10.2% of 120 Hz). Brick Breaker paints one radius-five
ball. Its ready scene was inconclusive (35.17 → 35.13 µs, p=0.180).

Profiling the four small cases for one second each put 54% of samples
in FillRectangle including copies. Moving tile checks out duplicated
geometry for little benefit (circle p=0.394, pie −6.36%). Writing pairs
alone slowed the large ellipse 42%. Eight pixels per iteration, pairs
and a possible tail, with prefix doubling above 256 pixels, improved
the large circle 26% and ellipse 8%. Radius 1,500 was inconclusive.
The outline circle rose 2.09% (49 ns), below both screens. A noisy
patterned ellipse increase (+10%) did not repeat in ten 250 ms pairs
(2.570 → 2.590 µs, p=0.143). Wide pattern +2.58%, about 270 ns per
call, is below both screens for one draw. Keep the bounded writer.

## Bitmap lettering (#118)

The [prototype](https://github.com/cliffom/turbo-graphics/issues/118)
unrolls three rows and sends fully visible 4× cells through the bit
walker. On v0.21.0 six alternating 250 ms pairs reproduced the game
result (Text −36.10%, HUDNumbers −45.68%, HUD −3.53%). But four explicit
switch cases slowed the custom 1× score 9.62% (+9.39 ns) and line 6.97%
(+30 ns). A second series reproduced both losses. They warrant
investigation even though neither reaches 0.20 ms at one line per frame.

Use 84eccbb instead. The visibility guard leaves only 4× for the default
arm. This keeps three explicit cases. In ten 250 ms pairs both 1× scores
and lines were inconclusive (all p≥0.239). The custom 3× score fell
341.5 → 187.1 ns (−45.23%), 4× fell 1,198.5 → 241.4 ns (−79.86%),
both p=0.002. Paid for by slightly smaller gains at the target scales,
this avoids a repeatable cost on common controls.

With just this revision, Space Gophers Text fell 469.9 → 323.9 ns
(−31.07%), HUDNumbers 853.9 → 522.8 ns (−38.77%), HUD 11.01 → 10.41 µs
(−5.48%) and Title 115.2 → 111.4 µs (−3.32%, all p=0.002).
The smaller text gains versus the issue match the switch tradeoff.

Gotris DrawScore fell 2.621 → 2.378 µs (−9.25%, p=0.002). Gameplay
(p=0.180), DrawTitle, Label2x and Text Scoreboard were inconclusive.
One clipped custom 3× cell rose 10.8 ns (+5.33%). It still uses the
general renderer. Ten longer pairs gave +8.1 ns (+4.01%, p<0.001).
Accept this small cost below both thresholds. Even 100 clipped cells
would add an estimated 0.00081 ms.

## Solid rectangles and clears (#119)

The [initial patch](https://github.com/cliffom/turbo-graphics/issues/119)
merged every packed fill. Applied alone to v0.21.0 in six 260 ms pairs,
HUD fell 10.981 → 9.121 µs (−16.93%, p=0.002). SkyGradient was inconclusive
(p=0.699). But the direct 960×8 clear rose 296 → 350 ns (+18.31%),
960×16 rose 17.22% and 640×480 rose 8.23%. Reject unrestricted doubling.

In 01d6221 the clipped byte width must match the backing stride and
the visible height must reach 32 rows. The first trial's 960-wide
crossover was between 16 and 32 rows. Reusing at most 32 KiB of source
also avoids reading an ever larger prefix on big clears. This is a
measurement-based choice on one machine. The 32-row result itself was
inconclusive with the cap. These are independent results against row
copying, with ns/op and decimal GB/s for Clear.

| Packed size | Clear before → after | GB/s before → after | FillRectangle before → after |
| --- | ---: | ---: | ---: |
| 960×8 | 291 → 298 | 105.6 → 103.0 | 289 → 304 |
| 960×64 | 3,913 → 2,997 | 62.8 → 82.0 | 3,928 → 2,935 |
| 320×240 | 4,864 → 3,619 | 63.2 → 84.9 | 4,871 → 3,617 |
| 640×480 | 18,112 → 13,164 | 67.8 → 93.4 | 18,130 → 13,545 |
| 1280×720 | 67,656 → 38,568 | 54.6 → 95.6 | 69,189 → 38,596 |
| 1920×1080 | 159,493 → 85,350 | 52.0 → 97.2 | 155,402 → 86,173 |

All rows except 960×8 had p=0.002. A single 1080p clear saved an
estimated 0.074 ms, 0.44% and 0.89% of the two frame budgets. Shallow
960×8 Clear was inconclusive (p=0.115). FillRectangle rose 14.9 ns
(+5.16%, p=0.015), about 0.00134 ms even at 90 bands per frame.
The 960×8 difference was inconclusive over ten 250 ms pairs with
the rectangle patch (p=0.725) and combined (p=0.137).

**Follow-up for the graphics maintainers.** In ten longer combined
pairs, 8×8 Clear rose 16.25 → 17.20 ns and FillRectangle 15.56 →
16.79 ns (+5.82% and +7.87%, both p<0.001). The extra packed-path
check and bounded loop affect short fills too. Investigate reducing
setup for tiny rows on the next fill change. Even 1,000 calls add at
most 0.00123 ms in this repeat. Track the relative loss without
blocking. Adding another size-specific branch for this case would
need scene evidence.

## Combined results

Gotris DrawScore improved 2.627 → 2.365 µs (−9.98%, p=0.002).
Its 120-frame Gameplay remained inconclusive (389.3 → 386.1 µs,
p=0.310). The 6× glitch title rose 1.63% (+134 ns), below both
screens. Scoreboard was inconclusive (12.24 → 12.16 µs, p=0.310).
Brick Breaker improved 35.84 → 32.74 µs (−8.66%, p=0.002), consistent
with the isolated rectangle result (−8.28%). The example still uses
76 B and seven allocations per scene.

Space Gophers, six alternating 200 ms samples per build. Times are
µs/op except where shown. The glyph-only results above used their own
paired controls. All these game rows used zero bytes and allocations.

| Benchmark | Policy | Rectangle alone | Combined | Combined vs policy | p |
| --- | ---: | ---: | ---: | ---: | ---: |
| Text (ns) | 463.1 | 463.8 | 322.2 | −30.42% | 0.002 |
| HUDNumbers (ns) | 847.5 | 849.6 | 518.6 | −38.81% | 0.002 |
| HUD | 10.625 | 9.592 | 9.109 | −14.27% | 0.002 |
| Title | 113.4 | 113.2 | 110.3 | −2.74% | 0.041 |
| SkyGradient | 41.85 | 42.48 | 42.32 | inconclusive | 0.394 |
| Gameplay | 84.06 | 82.38 | 81.63 | −2.90% | 0.026 |
| TitleLettering | 14.14 | 14.17 | 14.13 | inconclusive | 0.818 |
| Swarm | 7.818 | 7.894 | 7.903 | +1.09% | 0.026 |

The HUD saved 1.516 µs, an estimated 0.009% of a 60 Hz budget or
0.018% at 120 Hz. The rectangle alone saved 9.72% (p=0.002).
The unrestricted prototype saved more on the bars, helping explain
the earlier 19.62% combined gain. Keep the cap for larger canvases.
Swarm draws many partial rectangles and added 85 ns, below both screens.

Ten 250 ms pairs confirmed combined Text −30.01%, HUDNumbers −38.87%,
HUD −14.77%, Gameplay −2.51% and Title −2.67% (all p<0.001).
SkyGradient remained inconclusive (p=0.105).

The first six warmed FullWave/Reused samples (one wave each) went
161.9 → 157.7 ms combined (p=0.132). Ten alternating samples of two
waves each gave 158.6 → 155.6 ms per wave (−1.88%, p=0.001).
That is about 1.6 µs per simulated frame, an estimated 0.010% or
0.019% of a frame budget. The earlier −2.76% prototype result used
different fill and glyph choices. The direction repeated, with
a smaller effect.

Clipped glyphs and rounded fills call FillRectangle repeatedly for
tiny blocks and single rows. Investigate them together with the tiny
fill follow-up above. Ten 250 ms pairs confirmed +5.51% and +6.17%
for clipped Arcade 1× and 3× and +5.46% for custom 3×, each at most
15 ns per clipped cell. Even 100 such cells would add 0.0015 ms.
Track these relative losses. The large rounded fill rose 5.79% initially
and 4.79% on repeat (11.72 → 12.28 µs). At one per scene this is
0.00056 ms. Accept below both screens and include it in the follow-up.
No tested representative workload crossed both release thresholds.

## Correctness and release checks

In disposable test builds compare a digest of the entire parent RGBA
storage and shared dirty flag against the unmodified reference. Use
rand/v2 PCG seeds 121 and 212, 6,000 draws each for shapes, text and
rectangles, random colors, clipped positions, root and two-level views,
and both pending and clean states. All three digests matched for the
isolated and combined builds. Permanent tests also compare pixels
directly, including identical-color writes, blank cells, gaps and padding.
Drawing microbenchmarks for the changed operations remained at 0 B/op
and 0 allocs/op. Setup and unrelated scene work are separate costs.

See the milestone PR for native evidence. Ebitengine v2.10.7 is still
the latest release. Upstream main ec71276 has not changed since the
previous review. The pinned backend can still wait at 60 Hz on the
fourth unmodified draw. Keep the three-skip limit.

Native pixel comparisons passed with cgo disabled and with the race
detector. All six idle polling cases passed at 119.99–120.01 Hz on a
PG32UCDM at 2×. All 24 redraw runs completed with zero static uploads,
60 fixed uploads and an upload per moving draw. Uncapped VSync-off
fixed p99 rose 17.656 → 23.247 ms, then reversed (stock 24.308,
periodic 21.163). Two direct periodic comparisons measured reference
23.996 and 24.737 versus candidate 21.160 and 19.894 ms. This test
toggles individual pixels. The controls varied, with no persistent
loss or catch-up. Accept with uncertainty about uncapped jitter.
Physical input latency, controller and multi-display behavior were
not observed firsthand.
