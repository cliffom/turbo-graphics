# Upgrading Turbo Graphics

[First drawing](../README.md#first-drawing) · [Guide](USER_GUIDE.md)

## Moving from Turbo Go

This repository starts from [Turbo Graphics v0.8.0](https://github.com/cliffom/turbo-go/tree/8a32f883240bf4e646be26063ce5bb982bfd7e49/graphics).
The extracted history retains the original authors and messages. Earlier
versions remain under `github.com/cliffom/turbo-go/graphics`.

Existing Turbo Go projects can keep their imports and vendored dependencies.
To use the standalone release, follow the upgrade steps below.

## Upgrade an existing project

[Turbo Graphics v0.21.0](https://github.com/cliffom/turbo-graphics/releases/tag/v0.21.0)
adds [text anchors](USER_GUIDE.md#anchor-a-label), vertical labels and bitmap faces.
Try fitting a score in Arcade. Existing v0.20.0 calls still work.

**Upgrading from v0.19.0?** Existing two-field `LineStyle` literals and
preset values still work. `LinePattern` changed from `uint8` to `uint16`.
If you store patterns in one byte, depend on a binary layout or use a
`~uint8` constraint, review the [migration steps](USER_GUIDE.md#upgrading-linepattern).

Work in a copy of your project. If your source still imports
`github.com/cliffom/turbo-go/graphics`, change that path to
`github.com/cliffom/turbo-graphics`. Keep calls such as `graphics.New`
unchanged. If you added a local replacement for the standalone module,
remove it with `go mod edit -dropreplace github.com/cliffom/turbo-graphics`.

Turbo Graphics v0.11.0 added `MaxFPS` to `graphics.WindowOptions`. Since v0.18.0
both these options and `graphicstest.Sample` have new fields. Switch positional literals to
[named fields](USER_GUIDE.md#pixel-art-windows). Omit `MaxFPS` to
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
adds [custom line patterns and styled pens](USER_GUIDE.md#custom-strokes).
Create an eight-step pattern with `graphics.CustomLinePattern` and apply it
with `pen.SetStyle`. Use `Canvas.PolygonWithStyle` to continue a pattern
around a closed path or `Canvas.RectangleWithStyle` to align opposite
edges. Solid [curved outlines](USER_GUIDE.md#inward-curves) grow
inward as you increase the width.

[Turbo Graphics v0.19.0](https://github.com/cliffom/turbo-graphics/releases/tag/v0.19.0)
adds [region fills](USER_GUIDE.md#region-fills). Use `Canvas.BoundaryFill`
to paint across several colors up to a chosen border. Use
`Canvas.FloodFillWithStyle` or `Canvas.BoundaryFillWithStyle` to apply a
pattern. Gaps keep their original colors and transparency. Existing
programs can upgrade from v0.18.0 without code changes. `Canvas.FloodFill`
works as before.

[Turbo Graphics v0.18.0](https://github.com/cliffom/turbo-graphics/releases/tag/v0.18.0)
lets animations [confirm before quitting](USER_GUIDE.md#confirm-before-quitting).
Set `HandleClose: true` in `graphics.WindowOptions` and check
`in.CloseRequested()` in your update. By default, closing still exits
immediately. If you construct `graphics.WindowOptions` or
`graphicstest.Sample` by position, switch to named fields before upgrading.

[Turbo Graphics v0.17.0](https://github.com/cliffom/turbo-graphics/releases/tag/v0.17.0)
adds [viewports](USER_GUIDE.md#viewports). Use `Canvas.View` to draw
directly in a panel. Each panel starts at (0,0) and clips drawing at its
edges. Changes appear immediately on the original canvas. Call `Show` or
`Animate` on that canvas. Existing programs can upgrade from v0.16.0
without code changes.

[Turbo Graphics v0.16.0](https://github.com/cliffom/turbo-graphics/releases/tag/v0.16.0)
adds [pen drawing](USER_GUIDE.md#pen-drawing). Each call to
`Canvas.Pen` gives you a pen with its own position and ink. Draw to a
point with `LineTo` or take a relative step with `LineBy`. Use `MoveTo`
or `MoveBy` to cross a gap without drawing. Existing programs can upgrade
from v0.15.0 without code changes.

[Turbo Graphics v0.15.0](https://github.com/cliffom/turbo-graphics/releases/tag/v0.15.0)
adds [patterned fills](USER_GUIDE.md#patterned-fills) for seven shapes.
Use `graphics.FillStyle` to choose stripes, hatching or a checkerboard,
or design your own 8×8 tile. Existing programs can upgrade from v0.14.0
without code changes. Solid fills draw the same pixels as before.

[Turbo Graphics v0.14.0](https://github.com/cliffom/turbo-graphics/releases/tag/v0.14.0)
adds `Canvas.LineWithStyle` and `Canvas.PolylineWithStyle` for
[wide, dashed and dotted lines](USER_GUIDE.md#line-styles).
Existing programs can upgrade from v0.13.0 without code changes.
`Canvas.Line` and `Canvas.Polyline` draw the same pixels as before.

[Turbo Graphics v0.13.0](https://github.com/cliffom/turbo-graphics/releases/tag/v0.13.0)
adds `graphics.TextSize` and `Canvas.TextScaled` for
[measuring and aligning bitmap text](USER_GUIDE.md#measure-a-label).
Existing programs can upgrade from v0.12.0 without code changes.
`Canvas.Text` draws the same pixels as before.

[Turbo Graphics v0.12.0](https://github.com/cliffom/turbo-graphics/releases/tag/v0.12.0)
adds nine canvas methods for [paths and polygons](USER_GUIDE.md#paths-and-polygons),
[arcs](USER_GUIDE.md#arcs), [filled slices](USER_GUIDE.md#filled-slices)
and [rounded rectangles](USER_GUIDE.md#rounded-rectangles).
Existing programs can upgrade from v0.11.3 without code changes.

[Turbo Graphics v0.11.3](https://github.com/cliffom/turbo-graphics/releases/tag/v0.11.3)
updates the [user guide](USER_GUIDE.md) and all 11 examples. Brick Breaker
now runs at [60 ticks per second](USER_GUIDE.md#fixed-rate-animation),
and Paint [skips drawing when idle](USER_GUIDE.md#limit-window-work).
The public API and dependencies are unchanged. Upgrading from v0.11.2
requires no code changes.
