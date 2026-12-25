# Contributing to Turbo Graphics

## Design principles

Turbo Graphics helps people draw pictures and build small interactive
programs with ordinary Go.

- Keep the [first drawing](../README.md#first-drawing) simple. A beginner
  should be able to create a canvas, draw with loops and functions, and
  call `Show` without learning how the window backend works.
- Keep advanced features optional. A single `Animate` callback should be
  enough to move a shape or respond to a mouse click.
- Keep game rules in the program. Before adding a shared abstraction,
  show how several programs solve the same problem and how the proposed
  API would simplify their code.
- Prefer straightforward code. When an optimization adds complexity,
  measure its benefit in a representative program as well as a benchmark
  of the public method.

## Documentation organization

Choose the reader's task first. Extend its existing lesson and link back
to that explanation from other pages. Give a topic its own page only if
it teaches a distinct task with its own starting point and outcome.

| Home | What belongs there |
| --- | --- |
| [README](../README.md) | First success, the circle and one callback, then a few ways to explore |
| [User guide](USER_GUIDE.md) | The three learning paths, topic index and links from older versions |
| [Getting started](GETTING_STARTED.md) | Coordinates, colors, loops and functions |
| [Drawing](DRAWING.md) | Geometry, paths and pens |
| [Styles](STYLES.md) | Strokes, patterns and fill rules |
| [Text](TEXT.md) | Lettering, measurement, anchors and faces |
| [Animation](ANIMATION.md) | Frame callbacks, keyboard, mouse, focus and closing |
| [Images](IMAGES.md) | Sprites, layers, views, copying and readback |
| [Games](GAMES.md) | Fixed updates, gamepads, window options and deterministic tests |
| [Reference](REFERENCE.md) | Task choices, symptoms and remedies with direct lesson and API links |
| [Examples](EXAMPLES.md) | One entry per program, with source, controls, picture and experiments |
| [Upgrading](UPGRADING.md) | Migration steps, compatibility warnings and release history |

Link every new reader page directly from the guide and include a link
back. Keep the picture, interaction and game paths short. Offer advanced
topics as optional branches. When moving material, update internal links
and leave the previous heading with a working onward link. Preserve
licenses, attribution and historical warnings. Keep benchmark reports and
contributor procedures linked from CONTRIBUTING.md.

### Teach one change at a time

1. Name the prerequisite and link to a runnable starting point. Say where
   to save the file, which imports to add, exactly what to replace and
   which directory to run the command in. Identify checkout-only steps.
2. Show the smallest useful result. Describe what appears, where to look,
   which controls to use and how to quit. Keep rules in ordinary caller
   code. Avoid requiring a game loop to draw a picture.
3. Give a **change → observe → restore** exercise. For example, in
   [Road Map](EXAMPLES.md#road-map), change the surface width from 9 to 5.
   Its edges move inward while the center stays put. Restore 9 before
   changing the dash pattern.
4. Explain relevant errors, boundaries and costs such as repeated setup or
   allocation. Link the Go symbol, a local example, the guide and a next
   step. Keep the lesson usable offline with relative links and descriptive
   image alternatives.

### Feature documentation checklist

Copy these items into feature and milestone issues. In the PR, link the
affected sections and record results or a short reason for each omission.

- [ ] Identify the reader's task, the lesson that owns it and its place in
      the guide. Check all three routes, return links and older URLs.
- [ ] Update public Go comments, checked examples, edge-case tests and
      reference choices or troubleshooting alongside the behavior.
- [ ] Try the exact lesson edit in a fresh file. Check the expected result
      and restore step. Register new contexts in the [documentation checks](#documentation-checks).
- [ ] Keep each example independently copyable as one `main.go`. Review
      commands, controls and edits against the source. For changed visuals
      [recapture the scene](#gallery-captures), compare pixels and update
      the image and description. Inspect random scenes by eye.
- [ ] Distinguish checkout features from released functionality. Review
      compatibility and upgrade notes. Follow the [release procedure](#verify-a-published-release)
      before promoting published instructions.
- [ ] Record automated and offline checks, rendered review, applicable
      public-module and native checks, and physical observations separately.
      Identify any unavailable checks.

For a proposed image-region feature, start in [Images](IMAGES.md) beside
the existing view and snapshot choices. Plan a reference row explaining
when to choose it, a checked boundary example and a gallery exercise with
before and after observations. Keep the first circle unchanged. Mark any
new checkout material until the public dependency supports it.

## Development checks

Start with [the examples](EXAMPLES.md#graphics-examples) and use the Go
version in [go.mod](../go.mod). Run these checks from the repository root.

```sh
make fmt
git diff
make check
make integration
git diff --check
```

`make check` verifies module metadata, vets and lints the code, runs tests
under the race detector and builds all packages with cgo disabled.
`make integration` copies the examples into a temporary consumer module.
Only that module uses a local replacement. It vendors the library and its
dependencies, then builds and tests offline with an empty module cache.
It also runs the public `graphicstest` example in that module. Neither
target requires a desktop. Use the native checks below for window changes.

Keep the canvas independent of the window backend. Confine Ebitengine
to the window and input adapters and their tests. Exercise public APIs
from package `graphics_test` and keep gallery programs self-contained in
`examples/<name>/main.go` so a project can copy one file. Cover clipping,
invalid input and cancellation where applicable. Name shared limits and
reuse existing identifiers. Update the guide alongside public API changes.

Keep pixel copying, clipping, flipping and scaling in `internal/blit`.
It uses only the standard library. The public package validates regions and
prevents self-draws. Pass the destination canvas's shared dirty flag to the
blitter. Set it directly on a write, even when the color is unchanged.
Leave the flag alone for transparent or clipped pixels. Only the display
adapter clears it after synchronizing the texture.
Keep performance benchmarks on the public draw methods.

## Releases

The module lives at the repository root. Use a root version tag such as
`vX.Y.Z` for an authorized release. Historical `graphics/v...` tags
belong to Turbo Go. Verify the new version from a fresh consumer through
the public Go proxy before updating the IDE's starter pin and checksums.
Turbo Go owns the offline bundle, menu entries and debugger walkthroughs.

## Performance regression review

See the [rendering measurements](OPTIMIZATION.md) for a worked review
of shapes, bitmap text and packed rectangle fills.

Compare the candidate with its merge base on current main and the last
stable tag. Isolate each change against the same base before combining.
Record full SHAs, harness differences, CPU, architecture, OS, power mode,
Go and benchstat versions, cgo, build flags and scheduler settings. Use
the same idle machine on power, with profiling and race detection off.
Separate architectures. Keep shared CI timing informational until runner
repeatability is demonstrated.

Choose workloads and counts before measuring. Pair public methods with
a real example or consumer, typical and heavy scenes, small and large
inputs, clipped cases and unchanged controls. Count calls from the scene
or label a hypothetical stress estimate. Time drawing after setup. Check
pixels and allocations separately. Use identical benchmark files, copying
new tests that compile against both into disposable trees.

From the checkout root with benchstat on PATH, run this shell example
for existing shape benchmarks. Substitute refs and filters as needed.

```sh
sh <<'EOF'
set -eu
export GOWORK=off CGO_ENABLED=0 GOMAXPROCS=1 GOFLAGS=''
out=$(mktemp -d)
git merge-base HEAD origin/main > "$out/base.ref"
git rev-parse HEAD > "$out/new.ref"
for name in base new; do
    mkdir "$out/$name"
    git archive "$(cat "$out/$name.ref")" > "$out/src.tar"
    tar -xf "$out/src.tar" -C "$out/$name"
    (cd "$out/$name" && go test -c -o "$out/$name.test" .)
done
sample() {
    "$out/$1.test" -test.run '^$' -test.bench '^BenchmarkShapes$' \
        -test.benchmem -test.benchtime=100ms
}
for name in base new; do sample "$name" >/dev/null; done
for round in 1 2 3 4 5 6; do
    order='base new'
    if [ $((round % 2)) = 0 ]; then order='new base'; fi
    for name in $order; do sample "$name" >> "$out/$name.txt"; done
done
benchstat "$out/base.txt" "$out/new.txt"
EOF
```

Discard one warm-up per binary. Start with six alternating pairs so each
order runs three times and benchstat can estimate a 95% median interval.
Report both medians, intervals, sample count and two-sided p-value.
Use p < 0.05 as evidence, never as a measure of cost. Inspect raw samples
for drift and order effects. Repeat affected cases in a separate series
of at least ten alternating pairs at 250 ms or longer for conflicting
directions, drift, or uncertainty that could change a release decision.
Keep both series. Investigate isolated outliers across many comparisons
before attributing them to code. Confirm claimed wins and potential
blocks in a second series. If still inconclusive, claim no gain, record
the gap and hold a plausible material loss for profiling and isolation.

### Decide per workload

Subtract baseline median ns/op from candidate. Divide by baseline and
multiply by 100 for percent. Multiply the delta by calls per frame and
divide by 1,000,000 for estimated ms/frame. Divide by 16.667 or 8.333
and multiply by 100 for the share of a 60 or 120 Hz budget. Normalize
multi-frame replays first. Avoid counting both components and their scene.

- **Accept** small changes below both screens, or noise safely below
  material impact. **Repeat** uncertain cases as above.
- **Investigate** a significant slowdown of at least 5% or an extra
  0.20 ms per representative frame (200,000 ns/op for one call,
  200 ns/op for 1,000). Five percent flags a twentieth of existing work,
  while 0.20 ms consumes 1.2% or 2.4% of a frame before other changes.
  Check profiles, controls and actual call volume.
- **Block** a confirmed timing loss meeting both thresholds on any
  representative workload. A win elsewhere cannot offset it. **Track**
  a confirmed one-screen loss as a follow-up with evidence and owner.
  For new features set a scene and allocation budget up front and test
  against it. Apply the regression rules to existing operations throughout.
- **Block** any correctness failure or new allocation or byte on a
  zero-allocation path. Use allocation tests for rare events hidden by
  rounding. Investigate any increase in either B/op or allocs/op on
  allocating paths and block confirmed increases without explicit budget
  justification. More heap traffic can trigger collections outside the draw.
- Run the [native checks](#periodic-redraw) separately. Preserve all
  [polling outcomes](#idle-polling-regression-check), including repeats
  and inconclusive controls. Block FAIL, incorrect uploads or stale pixels.
  For matched native scenes investigate a p99 interval increase of 1 ms
  or 10% and block when both persist in reversed order with stable controls.
  One millisecond costs 12% at 120 Hz and the relative screen filters
  small shifts on already slow displays. Repeat unstable results and
  document unresolved coverage separately from physical input checks.

In [the pattern comparison](https://github.com/cliffom/turbo-graphics/pull/52),
1,596 → 1,743 ns per circle (+9.2%, +147 ns) would cost 0.147 ms at
1,000 per frame (0.88% and 1.76%). The shorter +4.6% run calls for
repeat measurement and investigation, not a timing block at that count.
By contrast, a confirmed 2,000 → 2,300 ns (+15%, +300 ns) at an observed
1,000 calls adds 0.30 ms (1.8% and 3.6%). Block and fix it.

### PR performance report

- Base, candidate, harness, machine, toolchain, environment and commands
- Workload, calls/frame, warm-up, sample order and count
- Before → after medians and intervals, ns/op delta, percent, p-value
- B/op and allocs/op before → after, throughput where applicable
- Estimated ms/frame and both budget shares, measured scene results
- Correctness, native and physical evidence, uncertainty, decision and reason

### Image region measurements

The [paired results](image-regions.csv) use the columns and timing
protocol of [the optimization report](OPTIMIZATION.md). Compare within
a series. Each row assumes one operation per frame for scale. Snapshots
are usually events. The checkout used Go 1.27.5, benchstat 331cfee220ce,
macOS 27.2.1 arm64 and an Apple M4 Max on AC. Main
`e47a8c26250e47f8ebf9bd60a4fa8cd2e85650d2` and v0.21.2
`84a1c0b91088576deb1f39fef04b88a26f19b8b6` have identical Go sources.
Copy the candidate's `region_capture_test.go` to a disposable baseline
archive. Build that as `base`, the checkout as `new` and a second copy
of the baseline with only `image.go` added as `same`. Use the alternating
loop above with the following filters (six 100 ms pairs for the screen,
ten 250 ms rounds for the repeat, reversing all three builds each round).

```sh
screen='^BenchmarkRegionCapture$|^BenchmarkReadPixels$/ReadPixels$|^BenchmarkViewBlit$/(Standalone|Nested)$|^BenchmarkSpriteRow$/(1x|2x|4x)/(Whole|Flipped|Region|RegionFlipped)$|^BenchmarkSpriteCoverage$|^BenchmarkDrawCanvas$/(Small|Dense|Clipped)/2x/(Canvas|Sprite)$|^BenchmarkProceduralSprite$/Tile/(Capture|DrawSprite)$'
repeat='^BenchmarkDrawCanvas$/Small/2x/(Sprite|Canvas)$|^BenchmarkRegionCapture$/1024/32x24/Nested/Snapshot$'
```

A nested 32×24 snapshot used 3,120 B and two allocations on both
256² and 1024² sheets. Including selection took 3,208 B and four
allocations. The whole 1024² snapshot used 4,194,352 B. Capture copies
only the selected rows. A live view still retains the sheet.

The full test binary repeated a relative-only slowdown for 5×5 sources at
2× (+0.955 ns sprite, +1.075 ns canvas, both p<0.001). The production
change with identical tests gave +0.055 and +0.070 ns (p=0.753 and
0.447). The normalized instructions of `drawPixels2x` matched, but
adding the new tests moved the function. Keep these controls under
graphics maintainer review. No draw allocation changed. Even 1,000
such canvas draws would add about 0.0011 ms in the slower binary.

Measure `BenchmarkNewFromImage` separately. Six 100 ms runs on a 320×180
opaque image took 156 µs for RGBA, 155 µs for offset RGBA and 194 µs for
NRGBA, each with four allocations. Hiding the concrete pixel accessor
behind an `image.Image` wrapper took 993 µs and about 57,600 allocations
because `At` returned a boxed color for every pixel. Import at setup.

## Fixed-rate checks

Keep scheduling, focus, input filtering and callback dispatch in
`internal/animation`. It uses only the standard library. The window
adapter supplies time, device readings and logical pointer coordinates.
The `graphicstest` package supplies synthetic readings to the same loop.

Run `go test -bench Fixed -benchmem ./internal/animation ./graphicstest` to compare the
scheduler alone with the public driver. Each driver benchmark includes
reset. The three-second replays count updates and draws at 30, 60 and
120 Hz. `WithDraw` also clears a 320×180 canvas and paints a moving ball.
Check for zero allocations after setup. Use the native checks below for
window presentation and device input.

Run `go test -run '^$' -bench BenchmarkInput -benchmem ./graphicstest`
to measure public input queries on neutral and active snapshots. The
combined case maps several devices to game actions once per tick. It
excludes frame advancement so extra snapshot copies are easier to spot.

### Native window pacing

On an Apple Silicon Mac with a desktop, run `sh scripts/bench-window.sh`.
Keep each window focused and at its opening size. The script builds once
and opens a fresh 900×612 window for each of 12 runs. It tests VSync on
and off with both an unchanged canvas and a pixel written every fourth
tick. Each set compares a callback waiting for absolute 60 Hz deadlines
(`baseline`), 60 Hz fixed animation with `MaxFPS: 60` (`fixed`) and the
same fixed simulation with the default window options (`unlimited`).

After 120 warm-up ticks, compare the next 240 ticks (about four seconds).
Look for about 240 window updates and draws with the limit on, even without
VSync. Expect no uploads when idle and about 60 otherwise. Window draws
count backend calls, not physical refreshes. Compare game draws and p99
tick intervals separately from ticks per second. A slow frame can batch
ticks together. Allocation bytes, object counts and collections cover the
measured interval. Add the `user` and `sys` seconds from `/usr/bin/time`
for process CPU including startup, warm-up and shutdown. Compare both
CPU and allocation volume with the baseline on the same machine.

For physical checks, repeat the [gamepad checks](#gamepad-checks) with
the fixed-rate example and `MaxFPS` set to 0, 60 and 120. Bind a direction
change to either Space or the bottom face button. Compare short taps and
button-to-screen latency separately from the scripted benchmark.

### Periodic redraw

Run `sh scripts/bench-redraw.sh` on an Apple Silicon Mac with a desktop.
Keep each of the 24 windows focused at its opening size. Each pair compares
the original renderer (`stock=true`, automatic clearing and a submission
every draw) with the current window adapter. The order alternates between
pairs. Test both VSync settings at `MaxFPS` 120 and zero. Allow about three
minutes. Pass `--reverse` to repeat with each pair in reverse order.

| Mode | Canvas writes | What to check |
| --- | --- | --- |
| `show` | None after setup | Zero uploads and about one submission per four draws. |
| `fixed` | One pixel every fourth 60 Hz tick | About 60 uploads in four seconds. Compare catch-up ticks and p99 tick intervals. |
| `animate` | A pixel toggles every update | Every draw submits and uploads. Compare throughput and p99 frame intervals. |

The two frame-paced modes count window updates as ticks. After two seconds
of warm-up, compare four seconds of work. Divide `window_updates` by
`seconds` for the polling rate and `bytes` by `window_draws` for Go heap
traffic per frame. Also compare bytes per second, especially uncapped
with VSync off, where a faster renderer can run more frames. `submits`
counts calls to `DrawImage` on the offscreen target. The backend can
still present a retained image on skipped draws.

#### Idle polling regression check

Run `sh scripts/check-polling.sh` after Ebitengine upgrades or changes
to drawing, pacing or input. In v2.10.7 the fourth consecutive unmodified
draw can suppress buffer swaps and introduce a 60 Hz wait. The check
is opt-in and requires a desktop. Use a display capable of 120 Hz, keep
each window focused on the same display and prevent sleep. Allow about
75 seconds, longer if a comparison repeats.

The script prints the Ebitengine version and opens six windows. It tests
`Show`, an idle `Animate` callback and `AnimateFixed(60, …)` with VSync
on and off. In each window the stock renderer runs first, then periodic
redraw. Both use an unchanged canvas and `MaxFPS: 120`.
Each renderer warms up for about two seconds before measuring four seconds.

Read `polls/s` as focused window updates divided by elapsed seconds.
Expect about 480 polls, zero uploads and roughly one submission per four
draws with periodic redraw. Only fixed animation reports simulation ticks
(about 240) and catch-up ticks. The p99 columns show the 99th percentile
of polling and simulation intervals in milliseconds, respectively.

| Result | Interpretation |
| --- | --- |
| `PASS` | Stock reaches 114 Hz (within 5% of 120) and periodic redraw reaches 108 Hz (within 10%). |
| `REPEAT` | Stock reaches 114 Hz but periodic redraw falls below 108 Hz. The same window repeats in reverse order to check for a transient slowdown. |
| `FAIL` | Both stock runs reach 114 Hz and both periodic runs fall below 108 Hz. Investigate the backend swap behavior and the draw skip limit. |
| `INCONCLUSIVE` | Either control falls below 114 Hz, the repeat recovers, or the comparison is interrupted. Rerun under stable conditions on a capable display. |

Focus loss, a display change, a timeout, early exit or a gap over 250 ms
invalidates the comparison. The script exits 0 if all six cases pass,
1 for a regression or execution error, and 2 for incomplete coverage
without a failure. This measures polling cadence only. Check physical
input latency separately and repeat the native pixel and physical checks
below, including covering and restoring the window and moving it between
displays.

## Gamepad checks

Run `go test -run Gamepad -bench Gamepad -benchmem . ./internal/animation`.
The headless benchmark compares keyboard and mouse input with discovery
skipped, no connected devices and a supplied standard controller sample.
The supplied sample measures selection and filtering only. Measure native
polling separately inside a focused `Animate` callback with a mapped pad.

For a physical check, try the [gamepad example](GAMES.md#use-a-gamepad)
with the controller already connected and again after plugging it in.
Hold the stick to one side and the bottom face button down. Switch windows
and back, then repeat with a disconnect and reconnect. Check for a single
release, no movement or color change on return and a fresh response after
releasing and recentering. Check keyboard input throughout. Record the
controller, OS and any delays. On macOS, compare a short Back/Select tap
with Start before and after reconnecting. `TestGamepadBackGesture` checks
the gesture preference on a controller snapshot. Only the physical check
can confirm delivery timing.

## Window geometry

Keep launch sizing, integer fitting and pointer conversion in
`internal/viewport`. It uses only the standard library. Drawing and input
must use the same view from the last layout. The window backend handles
fractional fitting and Retina scaling.

## Standalone window checks

On an Apple Silicon Mac with a desktop, run these commands from the repository root.

```sh
export GOWORK=off
TGO_TEST_GRAPHICS_WINDOW=1 CGO_ENABLED=0 go test -count=1 .
CGO_ENABLED=0 go run ./examples/circles
CGO_ENABLED=0 go run -gcflags='all=-N -l' ./examples/circles
CGO_ENABLED=0 go run ./examples/bounce
CGO_ENABLED=0 go run ./examples/paint
CGO_ENABLED=0 go run ./examples/tileeditor
CGO_ENABLED=0 go run ./examples/bricks
```

For [Tile Editor](EXAMPLES.md#tile-editor), capture a tile, edit its
source and stamp near both edges. Save, reset and reload. Check that
holding a key causes just one action. Try a second save to an existing
file and a failed load. Verify the board survives both errors.

The native test compares every byte of the rendered image with the canvas
across static, idle and moving frames, writes through a canvas copy and
texture recreation. It also compares a 384×216 checkerboard presented
at 2× and 3× with `DrawCanvas`, including the margins at 1280×720.
Repeat with `TGO_TEST_GRAPHICS_WINDOW=1 go test -race -count=1 .`.
Ordinary tests count texture creations and uploads without opening a window.
Try the [window options](GAMES.md#pixel-art-windows) with Show and
Animate in separate processes on Retina. Try the
[fixed-rate example](GAMES.md#fixed-rate-animation) with the local module
too. Check the requested opening size against 80% of the display. Compare
`go test -run Fixed -bench FixedAnimation -benchmem . ./internal/animation` with a native run.
The benchmark uses synthetic timestamps and excludes the window and device
polling. Record physical controller latency separately. Switch away while
holding a control and verify one interruption on return, with no catch-up
burst. Check the Unicode title and the default **Turbo Graphics** title
in the [first drawing](../README.md#first-drawing). Each gallery window
should match its [example name](EXAMPLES.md#graphics-examples), including
**Hello Graphics** for `circles`. Resize through 3×, 2×, below 1× and back.
Check the four corners and click just outside each edge in the margins.
For the two circles commands, check that ten rings remain circular after
covering the window and switching focus. Exit once with Esc and once with
the close button.
For a startup failure, set `EBITENGINE_GRAPHICS_LIBRARY=invalid` on a single
run and confirm a nonzero exit with a graphics error.

Check that the ball bounces without trails, pauses in the background and
resumes without a burst. In Paint, hold an arrow, tap Space to change ink,
drag with the left button and clear with C. Resize to add margins. Check
the corners and margins at normal and Retina scale. Switch to the terminal
mid-drag, type, press Esc and return. Check for stray strokes or stuck
keys. In Brick Breaker, check that the scoreboard and window both say
**Brick Breaker**. Check that the ball starts on the paddle, follows
it before the serve and launches on Space. Compare the speed of play at
different display refresh rates. Test Esc and window close in the drawing.
Keep physical observations separate from deterministic tests.

For sprite changes, run the following benchmark from the repository root. Each
SpriteRow operation scrolls a row of tiles across a 384-pixel canvas.
Compare whole and flipped sprites with regions at the same scale.
Check for zero allocations on every draw path. For changes to dirty tracking,
compare `SpriteStrip` and `SpriteCoverage/Sparse2x` against v0.9.0 on the same
machine with the same Go version. Alternate the order of the two binaries
between runs to reduce the effect of load and temperature on timings.

```sh
go test -run '^$' -bench 'SpriteBatch|SpriteCoverage|SpriteRow|SpriteStrip' -benchmem -count=5 .
```

For small 2× draws, compare a snapshot with a live canvas built from the
same pixels. The [2× benchmark notes](SMALL_2X.md) cover the width and
coverage matrix, native-scale disks, controls and v0.11.0 comparison.

```sh
go test -run '^$' -bench '^Benchmark(Small|NativeDisk)' -benchmem -benchtime=100ms .
```

For large 2× draws, use the [destination alignment benchmarks](DRAW_CANVAS_ALIGNMENT.md)
to compare views and root canvases at the same addresses.

For fully visible 4× draws, compare `DrawSprite` and `DrawCanvas` on the
same artwork. Each operation draws one 13×8 body, 13×1 row of feet or
52×8 strip. Each size includes opaque, mixed, sparse and transparent
sources. To compare with v0.9.2, copy both `draw_canvas_bench_test.go` and
`sprite_bench_test.go` into a temporary checkout of that tag and alternate
the two builds as above.

```sh
go test -run '^$' -bench '^BenchmarkDrawCanvas$/(13x8|13x1|52x8)/' -benchmem .
```

## Gallery captures

From the checkout root run `out=$(mktemp -d) && sh scripts/capture-gallery.sh "$out"`
or pass an empty output directory of your choice. Inspect the resulting PNGs
before copying selected files into `docs/assets`. The script substitutes
display calls in temporary copies, runs the original drawing code and
encodes `ReadPixels` with Go's PNG encoder at canvas resolution. Keep
the native aspect ratio. Compare decoded RGBA pixels on a second run.
Random Lines and Starfield are representative runs with fresh randomness.

Static captures use the picture at Show. Animated captures use
`graphicstest` with a neutral starting sample and one tick per sample
at 60 Hz. Count callbacks from one. Unless listed, leave controls up.

| Canvas | Scene |
| --- | --- |
| 640×480 | Hello Graphics, Color Palette, Random Lines, Draw a House, Mandelbrot |
| 640×360 | Pie Chart |
| 320×180 | Skyline, Road Map, Patchwork Quilt, Technical Drawing, Text Scoreboard, Arcade Title Screen, Split-Screen Dashboard |
| 640×320 | Pixel Sprites, Drawing Sprites |
| 640×480 | Bouncing Ball 41, Starfield 60, Brick Breaker before serve (initial draw) |
| 640×480 | Paint 161, holding Right with Up for 80 ticks then Down for 81, Space on tick 81 |
| 640×320 | Drawing Layers 221 (white petals) |
| 320×180 | Coloring Book 1, left click at (97,88) |
| 480×270 | Tile Editor 31, stamp two trees, a mushroom and two gems, then capture the flower, change its source and stamp twice |
| 320×120 | Confirm Quit 73, close request on final tick |

From the checkout, measure `go test -run '^$' -bench '^BenchmarkEditor$' -benchmem ./examples/tileeditor`.
On the same M4 Max, six 100 ms samples gave 18.50 µs for an empty
board and 20.01 µs for a board with 24 stamps (both zero allocations).
Each frame draws the two canvases and one preview sprite. Capturing a
16×16 tile on request took 179 ns, four allocations and 1,160 B.
Encoding and file I/O happen only on explicit actions.

## Documentation checks

Run `make check-docs` from the checkout root with Python 3 and the module's
Go version after downloading dependencies. It also runs in `make check`
in Go checks. It uses the standard libraries, disables the Go proxy and
never launches the window programs. The negative tests use temporary
fixtures. The checkout consumer uses a temporary local replacement.
Run `make integration` separately for a vendored checkout build with an
empty module cache, proxy and cgo off, including the public driver example.

Use relative inline links, local PNGs with descriptions and Markdown
headings. Keep the linked headings in the [guide](USER_GUIDE.md) for
incoming URLs. Each third-level gallery heading names a window and needs
one image, source, lesson and both run commands. Keep current commands
explicit. Describe older versions in prose and label upcoming material
**Checkout only** with a checkout command. For an unreleased gallery
entry put that bold marker alone on a line in place of its release command.
The offline consumer still builds every entry. The checkout also runs
both variants of the PNG lesson headlessly. When promoting it, include
that lesson in published checks and remove its checkout-only exception
in `tutorials` and the matching test.

The [checker](../scripts/check_docs.py) treats new Markdown pages under
`docs/` as reader pages by default. Add a contributor-only report to
`CONTRIBUTOR_PAGES` and link it here. Keep required stops in `ROUTES` in
order when adding optional links. Update those stops and the tests together
if a learning path intentionally changes.

Use a `go` fence for Go code. Complete `package main` programs build
directly. By default, shorter blocks replace the README circle and get
the `image` import if needed. For a different context, use `snippets` in
`tutorials` or its helpers to assemble the actual fences with their
prerequisites. Add a failing fixture for each new rule. Shell commands
are never executed. Compilation checks syntax and types. Reviewers still
need to check placement instructions, visual results, exercise outcomes,
accessibility and whether every changed feature is covered.

Also inspect the rendered pages offline at phone and desktop widths, follow
the three guide routes and repeat the [window checks](#standalone-window-checks).

## Verify a published release

1. Before publication keep current instructions and `STABLE` in
   [check_docs.py](../scripts/check_docs.py) on the last verified release.
   Keep new checkout material separate from the published examples.
2. After an authorized release check the [latest stable release](https://github.com/cliffom/turbo-graphics/releases/latest)
   and its public root tag. Wait for the public proxy to serve the tag.
   In a documentation follow-up update `STABLE`, the README, guide,
   [upgrade commands](UPGRADING.md) and gallery together. Promote released
   lessons and examples, retire checkout warnings and preserve migration
   advice in history. Update the upgrade fixture to the previous release.
3. From the repository root run the following with the independently
   confirmed tag, Python 3, curl and Go. Rerun on the final Markdown.

```sh
python3 scripts/check_docs.py --published v0.21.2
```

The script compares the supplied tag with GitHub's latest release,
the tag commit and public proxy origin. It sets `GOWORK=off` and
`GOPROXY=https://proxy.golang.org` with a fresh module cache. It creates
a fresh module, installs the tag, saves the actual first program, tidies,
checks `go list -m -json` for the exact version without a replacement and
builds it. It checks every advertised gallery path is a main package in
the pinned module and builds those commands without launching them.
It then builds each released example's copied file alone and builds and
tests the copied packages. It also upgrades a separate copy of an older project.
No vendor directory or workspace supplies the release.

Record the command, tag, hash and results separately from checkout tests.
If GitHub or the proxy is unavailable, report the failing endpoint and
retry before declaring the release verified. If no desktop is available,
record the unobserved interactions separately. A successful build alone
cannot verify inputs or appearance. No release or Turbo Go changes run here.
