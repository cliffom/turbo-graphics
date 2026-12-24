# Turbo Graphics

[![Go checks](https://github.com/cliffom/turbo-graphics/actions/workflows/check.yml/badge.svg?branch=main)](https://github.com/cliffom/turbo-graphics/actions/workflows/check.yml)

Draw with pixels, shapes and text in Go. Turn a drawing into a sprite,
animate it at a fixed rate, and control it with a keyboard, mouse or
gamepad. Turbo Graphics opens its own window and works independently of
[Turbo Go](https://github.com/cliffom/turbo-go).

![Overlapping cyan and magenta rings on a black canvas](docs/assets/turbo-graphics.png)

Start with [your first drawing](#first-drawing) or try a ready-to-run example.

## Try the examples

With Go 1.27.5 or later on an Apple Silicon Mac, run these commands from
the repository root. The first build may download dependencies. Press **Esc**
in each window to close it.

```sh
go run ./examples/circles
go run ./examples/paint
go run ./examples/bricks
```

In Paint, drag to draw and press Space to change color. In Brick Breaker,
press Space to serve and use the arrow keys to move.

Try the drawing methods added in Turbo Graphics v0.12.0.
Move the roof peak in [Draw a House](examples/house/main.go) or change
one angle in [Pie Chart](examples/pie/main.go).

```sh
go run ./examples/house
go run ./examples/pie
```

Try [measuring and scaling text](docs/USER_GUIDE.md#measure-a-label)
in [Text Scoreboard](examples/scoreboard/main.go).
Change the first score from 9 to 1000. Which edge stays fixed?

```sh
go run ./examples/scoreboard
```

Try [line styles](docs/USER_GUIDE.md#line-styles) in
[Road Map](examples/roadmap/main.go).
Change the road width from 9 to 5. Restore 9 and switch the white
center from `LineDashed` to `LineDotted`. Watch the yellow trail.

```sh
go run ./examples/roadmap
```

Try [patterned fills](docs/USER_GUIDE.md#patterned-fills) in
[Patchwork Quilt](examples/quilt/main.go). Change the first diamond row
to `0b00111100` and watch the yellow tips widen.

```sh
go run ./examples/quilt
```

Try [pen drawing](docs/USER_GUIDE.md#pen-drawing) in
[Skyline](examples/skyline/main.go). Change the first height from 48 to 72
to raise one roof.
Restore 48 and change the gap from 12 to 16 to spread the buildings apart.

```sh
go run ./examples/skyline
```

Try [viewports](docs/USER_GUIDE.md#viewports) in
[Split-Screen Dashboard](examples/dashboard/main.go) to draw two graphs
with one function. Change `leftPeak` from 24 to 48 to lower the yellow
peak. Restore 24 and change `rightTop` from 44 to 56 to move the whole
cyan graph down 12 pixels.

```sh
go run ./examples/dashboard
```

Try [Confirm Quit](examples/confirm/main.go) with `go run ./examples/confirm`.
Press **Esc** and then **N** to keep playing. Close the window again
and press **Y** to quit.

Try [region fills](docs/USER_GUIDE.md#region-fills) in
[Coloring Book](examples/coloring/main.go) with Turbo Graphics v0.19.0 or later.

```sh
go run ./examples/coloring
```

Click screen (97,88) to fill the left patch. Press **R** to reset, then
**B** to cross the stripe on the next click. Press **R** and **P** to
try a diagonal pattern. Try the [two edits](docs/USER_GUIDE.md#coloring-book)
separately. Set `openBorder` to true for solid boundary paint to escape
to local (0,0). Restore false and change `0x80` to `0xc0` for a patterned
boundary fill that paints local (65,48) and leaves (66,48) blue.

Try [custom strokes](docs/USER_GUIDE.md#custom-strokes) in
[Technical Drawing](examples/technical/main.go) with Turbo Graphics v0.20.0 or later.

```sh
go run ./examples/technical
```

Try the [two edits](docs/USER_GUIDE.md#technical-drawing) separately.
Change the outline width from 2 to 4. The frame grows inward through
(160,43). Restore 2, then change `0b11110000` to `0b11000000`. The marks
at (50,90), (88,58) and (232,58) disappear. Restore the first mask when
you finish.

From the repository root, try [Arcade Title Screen](examples/arcade/main.go)
with `go run ./examples/arcade`. [Change the title face](docs/USER_GUIDE.md#arcade-title-screen),
restore it, then grow the score from 9 to 1000. Watch the center and
right guides. Learn to [anchor a label](docs/USER_GUIDE.md#anchor-a-label).

See all [22 examples](docs/USER_GUIDE.md#graphics-examples).

## First drawing

Use Go 1.27.5 or later (tested on macOS with Apple Silicon).
In a writable folder outside any module, create your project.
The first build may download dependencies.

```sh
mkdir first-drawing && cd first-drawing
go mod init drawing
go get github.com/cliffom/turbo-graphics@v0.21.0
```

Save this as `main.go` inside `first-drawing`. Import the module by its
GitHub path and call its functions using the package name `graphics`.

```go
package main

import (
	"log"

	graphics "github.com/cliffom/turbo-graphics"
)

func main() {
	screen, err := graphics.New(640, 480)
	if err != nil {
		log.Fatal(err)
	}
	screen.Circle(320, 240, 100, graphics.Yellow)
	if err := screen.Show(); err != nil {
		log.Fatal(err)
	}
}
```

From that directory run `go mod tidy` and `go run .`. Close the yellow circle with **Esc**.
To draw the picture above, replace the `screen.Circle` line with this loop.

```go
for r := 10; r <= 200; r += 10 {
	screen.Circle(220, 240, r, graphics.LightCyan)
	screen.Circle(420, 240, r, graphics.LightMagenta)
}
```

Next, [animate a drawing](docs/USER_GUIDE.md#animate-a-drawing) and
[control it with the keyboard or mouse](docs/USER_GUIDE.md#keyboard-and-mouse).
The [user guide](docs/USER_GUIDE.md) also covers
[sprites and layers](docs/USER_GUIDE.md#pixel-sprites),
[fixed-rate animation](docs/USER_GUIDE.md#fixed-rate-animation) and
[frame capture](docs/USER_GUIDE.md#capture-a-frame).
Run `go doc -all github.com/cliffom/turbo-graphics` for the API.

## Moving from Turbo Go

This repository starts from [Turbo Graphics v0.8.0](https://github.com/cliffom/turbo-go/tree/8a32f883240bf4e646be26063ce5bb982bfd7e49/graphics).
The extracted history retains the original authors and messages. Earlier
versions remain under `github.com/cliffom/turbo-go/graphics`.

Existing Turbo Go projects can keep their imports and vendored dependencies.
To use the standalone release, follow the upgrade steps below.

## Upgrade an existing project

[Turbo Graphics v0.21.0](https://github.com/cliffom/turbo-graphics/releases/tag/v0.21.0)
adds [text anchors](docs/USER_GUIDE.md#anchor-a-label), vertical labels and bitmap faces.
Try fitting a score in Arcade. Existing v0.20.0 calls still work.

**Upgrading from v0.19.0?** Existing two-field `LineStyle` literals and
preset values still work. `LinePattern` changed from `uint8` to `uint16`.
If you store patterns in one byte, depend on a binary layout or use a
`~uint8` constraint, review the [migration steps](docs/USER_GUIDE.md#upgrading-linepattern).

Work in a copy of your project. If your source still imports
`github.com/cliffom/turbo-go/graphics`, change that path to
`github.com/cliffom/turbo-graphics`. Keep calls such as `graphics.New`
unchanged. If you added a local replacement for the standalone module,
remove it with `go mod edit -dropreplace github.com/cliffom/turbo-graphics`.

Turbo Graphics v0.11.0 added `MaxFPS` to `graphics.WindowOptions`. Since v0.18.0
both these options and `graphicstest.Sample` have new fields. Switch positional literals to
[named fields](docs/USER_GUIDE.md#pixel-art-windows). Omit `MaxFPS` to
keep the previous window pacing.

Run these commands from your project directory.

```sh
go get github.com/cliffom/turbo-graphics@v0.21.0
go mod tidy
```

If the project uses vendoring, save any changes under `vendor/` elsewhere
before running `go mod vendor`. Run `go test ./...` and `go build ./...`.

### Earlier releases

[Turbo Graphics v0.20.0](https://github.com/cliffom/turbo-graphics/releases/tag/v0.20.0)
adds [custom line patterns and styled pens](docs/USER_GUIDE.md#custom-strokes).
Create an eight-step pattern with `graphics.CustomLinePattern` and apply it
with `pen.SetStyle`. Use `Canvas.PolygonWithStyle` to continue a pattern
around a closed path or `Canvas.RectangleWithStyle` to align opposite
edges. Solid [curved outlines](docs/USER_GUIDE.md#inward-curves) grow
inward as you increase the width.

[Turbo Graphics v0.19.0](https://github.com/cliffom/turbo-graphics/releases/tag/v0.19.0)
adds [region fills](docs/USER_GUIDE.md#region-fills). Use `Canvas.BoundaryFill`
to paint across several colors up to a chosen border. Use
`Canvas.FloodFillWithStyle` or `Canvas.BoundaryFillWithStyle` to apply a
pattern. Gaps keep their original colors and transparency. Existing
programs can upgrade from v0.18.0 without code changes. `Canvas.FloodFill`
works as before.

[Turbo Graphics v0.18.0](https://github.com/cliffom/turbo-graphics/releases/tag/v0.18.0)
lets animations [confirm before quitting](docs/USER_GUIDE.md#confirm-before-quitting).
Set `HandleClose: true` in `graphics.WindowOptions` and check
`in.CloseRequested()` in your update. By default, closing still exits
immediately. If you construct `graphics.WindowOptions` or
`graphicstest.Sample` by position, switch to named fields before upgrading.

[Turbo Graphics v0.17.0](https://github.com/cliffom/turbo-graphics/releases/tag/v0.17.0)
adds [viewports](docs/USER_GUIDE.md#viewports). Use `Canvas.View` to draw
directly in a panel. Each panel starts at (0,0) and clips drawing at its
edges. Changes appear immediately on the original canvas. Call `Show` or
`Animate` on that canvas. Existing programs can upgrade from v0.16.0
without code changes.

[Turbo Graphics v0.16.0](https://github.com/cliffom/turbo-graphics/releases/tag/v0.16.0)
adds [pen drawing](docs/USER_GUIDE.md#pen-drawing). Each call to
`Canvas.Pen` gives you a pen with its own position and ink. Draw to a
point with `LineTo` or take a relative step with `LineBy`. Use `MoveTo`
or `MoveBy` to cross a gap without drawing. Existing programs can upgrade
from v0.15.0 without code changes.

[Turbo Graphics v0.15.0](https://github.com/cliffom/turbo-graphics/releases/tag/v0.15.0)
adds [patterned fills](docs/USER_GUIDE.md#patterned-fills) for seven shapes.
Use `graphics.FillStyle` to choose stripes, hatching or a checkerboard,
or design your own 8×8 tile. Existing programs can upgrade from v0.14.0
without code changes. Solid fills draw the same pixels as before.

[Turbo Graphics v0.14.0](https://github.com/cliffom/turbo-graphics/releases/tag/v0.14.0)
adds `Canvas.LineWithStyle` and `Canvas.PolylineWithStyle` for
[wide, dashed and dotted lines](docs/USER_GUIDE.md#line-styles).
Existing programs can upgrade from v0.13.0 without code changes.
`Canvas.Line` and `Canvas.Polyline` draw the same pixels as before.

[Turbo Graphics v0.13.0](https://github.com/cliffom/turbo-graphics/releases/tag/v0.13.0)
adds `graphics.TextSize` and `Canvas.TextScaled` for
[measuring and aligning bitmap text](docs/USER_GUIDE.md#measure-a-label).
Existing programs can upgrade from v0.12.0 without code changes.
`Canvas.Text` draws the same pixels as before.

[Turbo Graphics v0.12.0](https://github.com/cliffom/turbo-graphics/releases/tag/v0.12.0)
adds nine canvas methods for [paths and polygons](docs/USER_GUIDE.md#paths-and-polygons),
[arcs](docs/USER_GUIDE.md#arcs), [filled slices](docs/USER_GUIDE.md#filled-slices)
and [rounded rectangles](docs/USER_GUIDE.md#rounded-rectangles).
Existing programs can upgrade from v0.11.3 without code changes.

[Turbo Graphics v0.11.3](https://github.com/cliffom/turbo-graphics/releases/tag/v0.11.3)
updates the [user guide](docs/USER_GUIDE.md) and all 11 examples. Brick Breaker
now runs at [60 ticks per second](docs/USER_GUIDE.md#fixed-rate-animation),
and Paint [skips drawing when idle](docs/USER_GUIDE.md#limit-window-work).
The public API and dependencies are unchanged. Upgrading from v0.11.2
requires no code changes.

## Contributing

See the [contribution guide](docs/CONTRIBUTING.md) for checks, benchmarks
and native window tests.

Turbo Graphics uses the [MIT License](LICENSE). The default bitmap face comes from
[Go's basicfont.Face7x13](https://pkg.go.dev/golang.org/x/image/font/basicfont),
derived from the public domain X11 misc-fixed font.
Turbo Graphics includes Arcade5x7, original printable ASCII lettering
designed by Codex for Turbo Graphics under the same MIT license.
