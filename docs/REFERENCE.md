# Which operation do I need?

[Guide](USER_GUIDE.md) · [Gallery](EXAMPLES.md)

Follow a method name for Go documentation. Offline, run
`go doc -all github.com/cliffom/turbo-graphics` in your module
or read the linked lessons and source files.

## Draw and label

**How do I connect points?** Use [Line](https://pkg.go.dev/github.com/cliffom/turbo-graphics#Canvas.Line) for two endpoints.
Use [Polyline](https://pkg.go.dev/github.com/cliffom/turbo-graphics#Canvas.Polyline) for an open route or [Polygon](https://pkg.go.dev/github.com/cliffom/turbo-graphics#Canvas.Polygon)
to close it. Try the [roof](DRAWING.md#paths-and-polygons) in [House](../examples/house/main.go).
Discovering the next point as you go? Move a [Pen](https://pkg.go.dev/github.com/cliffom/turbo-graphics#Canvas.Pen)
without ink between [buildings](DRAWING.md#pen-drawing) as in [Skyline](../examples/skyline/main.go).

**Should paint cross a stripe?** [FloodFill](https://pkg.go.dev/github.com/cliffom/turbo-graphics#Canvas.FloodFill) stays on
the starting color. [BoundaryFill](https://pkg.go.dev/github.com/cliffom/turbo-graphics#Canvas.BoundaryFill) crosses other
colors up to the specified border. A hole lets paint escape.
Use [FloodFillWithStyle](https://pkg.go.dev/github.com/cliffom/turbo-graphics#Canvas.FloodFillWithStyle) or
[BoundaryFillWithStyle](https://pkg.go.dev/github.com/cliffom/turbo-graphics#Canvas.BoundaryFillWithStyle) for patterns.
Compare the [two rules](STYLES.md#region-fills) in [Coloring Book](../examples/coloring/main.go).

**How do I center a score?** For a plain label at the top left use
[Text](https://pkg.go.dev/github.com/cliffom/turbo-graphics#Canvas.Text). For larger type use [TextScaled](https://pkg.go.dev/github.com/cliffom/turbo-graphics#Canvas.TextScaled)
with [TextSize](https://pkg.go.dev/github.com/cliffom/turbo-graphics#TextSize) and [subtract half the measured width](TEXT.md#measure-a-label)
as in [Scoreboard](../examples/scoreboard/main.go).
To keep a score centered as it grows, use [TextWithStyle](https://pkg.go.dev/github.com/cliffom/turbo-graphics#Canvas.TextWithStyle)
with `Align: graphics.TextCenter` at the midpoint. Add `VAlign: graphics.TextMiddle`
to center vertically. [Measure for fit](TEXT.md#fit-a-score) with
[TextSizeWithStyle](https://pkg.go.dev/github.com/cliffom/turbo-graphics#TextSizeWithStyle). Try [Arcade](../examples/arcade/main.go).

## Edit and reuse

**How do I draw inside a panel?** [View](https://pkg.go.dev/github.com/cliffom/turbo-graphics#Canvas.View) edits the root
immediately and clips at the [panel edges](IMAGES.md#viewports).
See [Dashboard](../examples/dashboard/main.go). For independent artwork,
use [New](https://pkg.go.dev/github.com/cliffom/turbo-graphics#New) and [DrawCanvas](https://pkg.go.dev/github.com/cliffom/turbo-graphics#Canvas.DrawCanvas) to draw the
[current layer](IMAGES.md#drawing-layers) as in [Drawing Layers](../examples/layers/main.go).

**How do I copy between siblings?** Freeze the source with
[Sprite](https://pkg.go.dev/github.com/cliffom/turbo-graphics#Canvas.Sprite), then stamp with [DrawSprite](https://pkg.go.dev/github.com/cliffom/turbo-graphics#Canvas.DrawSprite).
Later edits stay out of the snapshot. Try [copying panels](IMAGES.md#freeze-a-tile-and-change-the-original)
and the [checked example](../example_tile_test.go).

**How do I select a frame?** [DrawSpriteRegion](https://pkg.go.dev/github.com/cliffom/turbo-graphics#Canvas.DrawSpriteRegion)
uses [unscaled sprite coordinates](IMAGES.md#flip-a-pose-and-select-a-frame).
An overhanging selection draws nothing. See [region tests](../sprite_region_test.go).

**How do I edit a decoded picture?** In a checkout, [NewFromImage](../image.go)
copies a [Go image](IMAGES.md#edit-a-go-image) into its own canvas. If the
error names a partially transparent pixel, flatten the picture against
a background first. See the [working example](../image_test.go) and [PNG round trip](IMAGES.md#save-and-reload-a-tile).

**How do I inspect color?** [GetPixel](https://pkg.go.dev/github.com/cliffom/turbo-graphics#Canvas.GetPixel) gives RGB at a point.
Use [ReadPixels](https://pkg.go.dev/github.com/cliffom/turbo-graphics#Canvas.ReadPixels) for [all four channels](IMAGES.md#capture-a-frame).
See `ExampleCanvas_ReadPixels` in [the tests](../example_test.go).

## Display and interact

**Which loop fits?** [Show](https://pkg.go.dev/github.com/cliffom/turbo-graphics#Canvas.Show) holds a [finished picture](../README.md#first-drawing).
Use [Animate](https://pkg.go.dev/github.com/cliffom/turbo-graphics#Canvas.Animate) for one callback per focused frame.
For consistent simulation speed use [AnimateFixed](https://pkg.go.dev/github.com/cliffom/turbo-graphics#Canvas.AnimateFixed).
Several [updates](GAMES.md#fixed-rate-animation) can precede one draw in
[Brick Breaker](../examples/bricks/main.go).

**How do I move or click once?** Use [KeyDown](https://pkg.go.dev/github.com/cliffom/turbo-graphics#Input.KeyDown) for continuous motion,
[KeyPressed](https://pkg.go.dev/github.com/cliffom/turbo-graphics#Input.KeyPressed) for one change. Check the inside flag from
[MousePosition](https://pkg.go.dev/github.com/cliffom/turbo-graphics#Input.MousePosition) and use [MousePressed](https://pkg.go.dev/github.com/cliffom/turbo-graphics#Input.MousePressed)
for clicks or [MouseDown](https://pkg.go.dev/github.com/cliffom/turbo-graphics#Input.MouseDown) for [dragging](ANIMATION.md#keyboard-and-mouse)
in [Paint](../examples/paint/main.go).

## Troubleshooting

- **Extra column.** Rectangle endpoints include both ends. For ten columns from 5, end at 14. A view excludes Max, so use 15.
- **Panel shifted.** Local (0,0) already includes the offset. Subtract the [view origin](IMAGES.md#mouse-input-in-a-panel) once from mouse coordinates.
- **Nothing copied.** `DrawCanvas` ignores shared storage, even disjoint siblings. Use `dst.DrawSprite(0, 0, src.Sprite(), 1)`.
- **Black box.** New pixels are opaque black. Call `ClearTransparent` before drawing artwork to leave gaps. Both read black with `GetPixel`. Alpha distinguishes them.
- **Readback panic.** Supply exactly four bytes per local pixel. A 32×24 view needs a slice of length 3072, regardless of capacity.
- **Missing text.** Styled scale zero means 1×. Legacy `TextScaled` and `TextSize` need a positive scale.
- **Label one pixel short.** Right and bottom anchors are exclusive. At (100,50) the last possible ink is (99,49).
- **Unexpected size.** Drawing at 2× doubles canvas dimensions of the artwork. [Window scale](GAMES.md#pixel-art-windows) enlarges the whole scene and leaves coordinates alone.
- **Second window fails.** A display attempt consumes the process allowance even on startup failure. Start a fresh process.
- **Repeated setup slows drawing.** Build faces and snapshot static artwork once outside callbacks. Refresh a snapshot only when its source should change.
