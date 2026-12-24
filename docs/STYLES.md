# Strokes and fills

[Guide](USER_GUIDE.md) · [Examples](EXAMPLES.md) · [Task reference](REFERENCE.md)

Try a road first or skip to [fills](#patterned-fills) with the [first drawing](../README.md#first-drawing).
Run `go run .` in your project after each edit. Press **Esc** to close a normal window.

## Line styles

Start with the [first drawing](../README.md#first-drawing).
To experiment without changing an existing project, follow its setup
steps in a new directory. Run `go run .` after each edit.

Replace the circle with an ordinary one-pixel road.

```go
screen.Line(24, 112, 146, 112, graphics.DarkGray)
```

Replace that line with a wider road and paint a dashed center on top.
Each style belongs to its call. The next ordinary `Line` still draws
a single pixel wide.

```go
surface := graphics.LineStyle{Width: 9}
center := graphics.LineStyle{Pattern: graphics.LineDashed}
screen.LineWithStyle(24, 112, 146, 112, surface, graphics.DarkGray)
screen.LineWithStyle(24, 112, 146, 112, center, graphics.White)
```

Each `#` below marks a center that gets ink. Each dot skips a center.
These are the first 12 centers at width 1.

```text
LineSolid   ############
LineDashed  ####....####
LineDotted  #...#...#...
```

Count from the first endpoint, starting at zero. One step moves one pixel
along the longer axis, even on a diagonal. Dashes paint four widths of
centers and skip four widths. Dots start every four widths. Reversing
the endpoints starts the pattern at the other end. The last endpoint
can fall in a gap.

Each selected center paints a square, giving square ends and joins.
Even widths extend one pixel farther right and down. At width 2 the
dots start eight steps apart, but each covers a 2×2 square. On a
horizontal trail that leaves six empty columns between squares.

To turn the road, add `"image"` to the imports. Keep the two style
declarations and replace the two drawing calls with these lines.

```go
road := []image.Point{{24, 112}, {146, 112}, {146, 48}, {296, 48}}
screen.PolylineWithStyle(road, surface, graphics.DarkGray)
screen.PolylineWithStyle(road, center, graphics.White)
```

Separate `LineWithStyle` calls would restart the dashes at every bend.
One open path counts each corner once. The first turn comes after 122
steps, leaving two white centers including the corner before the next
gap. Repeated points add no steps. Distance outside the canvas still
counts, and a square centered just outside can reach the drawing.

- `graphics.LineStyle{}` gives an ordinary solid line. Width 0 means 1.
  Use widths from 0 through `graphics.MaxDimension`. A zero-length line
  or a path of identical points paints one square if selected.
- An invalid width, unknown pattern or coordinate outside
  ±`graphics.MaxCoordinate` cancels the entire call. A path needs at
  least two entries.

Open [Road Map](../examples/roadmap/main.go) and try the
[two gallery edits](EXAMPLES.md#graphics-examples). The yellow walking trail has
its own endpoints and style, so neither road edit changes it.

## Custom strokes

Start with the [first drawing](../README.md#first-drawing) using
Turbo Graphics v0.20.0 or later. Replace the circle with this line
and run `go run .` from your project directory.

```go
style := graphics.LineStyle{Pattern: graphics.CustomLinePattern(0b10110000)}
screen.LineWithStyle(0, 0, 15, 0, style, graphics.Yellow)
```

Read the bits left to right. Predict the second eight pixels, then try
changing the first bit. The original gives `#.##....#.##....`. A custom
mask repeats every eight centers at every width. A zero byte skips all
centers. With wider squares, neighboring marks can cover a gap.

Keep the style above and replace the line call with this route.

```go
pen := screen.Pen(graphics.Yellow)
pen.SetStyle(style)
pen.MoveTo(1, 1)
pen.LineTo(4, 1)
// pen.MoveBy(0, 0)
pen.LineTo(4, 6)
```

The marks are (1,1), (3,1), (4,1) and (4,6). The corner is step 3.
The next mark waits for step 8. Uncomment the move to lift the pen.
Even a zero move restarts the mask, so the vertical marks land at
y = 1, 3 and 4. Reassigning a valid style also restarts it. Invalid
styles and destinations leave the pen alone. Each pen keeps its own
copy. A repeated point samples the current bit without advancing.
Changing ink keeps the pattern going and can repaint a selected join.

## Closed outlines

A `PolygonWithStyle` needs three entries. Imagine appending the first
point to the path. The pattern keeps going around the closing leg and
either visit can paint the start. Use `RectangleWithStyle` to line up
opposite sides instead. Each horizontal side starts at the original left
edge and each vertical side at the original top, even when clipped.
The width grows inward across each side. Where sides overlap, either
can paint. A single row or column uses its long axis. A point uses bit zero.

```go
ghost := graphics.LineStyle{Width: 2, Pattern: graphics.CustomLinePattern(0x78)}
screen.RectangleWithStyle(0, 0, 21, 21, ghost, 0xfff3d4)
```

Each side has three short dashes at offsets 1–4, 9–12 and 17–20.
The four outside corners stay clear because the first and last bits
sampled there are both zero.

For a comparison, add `"image"` to the imports. Keep `ghost` and
draw a continuous path beside the box. Look at the corners and
compare the alignment of the top and bottom dashes.

```go
corners := []image.Point{{32, 0}, {53, 0}, {53, 21}, {32, 21}}
screen.PolygonWithStyle(corners, ghost, graphics.Yellow)
```

## Inward curves

**Curved outlines accept only solid or a full custom mask (`0xff`).**
Other patterns draw nothing, even on a flattened curve or a rounded
box with radius zero. Curves sample both axes without a single order
for counting dashes.

```go
screen.CircleWithStyle(20, 20, 3, graphics.LineStyle{Width: 2}, 0x8185b8)
```

This replaces two ordinary circles at (20,20) with radii 3 and 2.
Each layer shrinks both radii by one. Include the last layer with a
zero radius, then stop. Arcs keep the original angles on every layer,
including empty and full turns. A rounded box clamps its corner radius
first, then shrinks it toward zero while the sides move inward. Stop
before the bounds invert.

| Drawing call | Patterns | Width |
| --- | --- | --- |
| `LineWithStyle`, `PolylineWithStyle`, `PolygonWithStyle`, `Pen.SetStyle` | All | Square about each selected center |
| `RectangleWithStyle` | All | Inward bands |
| `RoundRectangleWithStyle`, `CircleWithStyle`, `EllipseWithStyle`, `ArcWithStyle`, `EllipticalArcWithStyle` | Solid or custom `0xff` | Inward contours |

Try the [Technical Drawing edits](EXAMPLES.md#technical-drawing).
Run the [checked examples](../example_test.go) from the repository root
with `go test -run 'ExampleCustomLinePattern|ExamplePen_SetStyle' .`.

## Patterned fills

Start with the [first drawing](../README.md#first-drawing).
To experiment without changing an existing project, follow its setup
steps in a new directory. For each experiment, replace the circle
and run `go run .`.

Draw just the blue rectangle. Add the yellow hatching, then draw
a white frame last.

```go
screen.FillRectangle(16, 24, 79, 87, graphics.Blue)
hatch := graphics.FillStyle{Pattern: graphics.FillHatch}
screen.FillRectangleWithStyle(16, 24, 79, 87, hatch, graphics.Yellow)
screen.Rectangle(16, 24, 79, 87, graphics.White)
```

Yellow marks replace blue pixels. Gaps keep all four color channels,
so you see blue between the marks. Omit the blue base and the gaps show
the black canvas. On a [transparent layer](IMAGES.md#drawing-layers) they stay
transparent. Move the frame just before the patterned fill and some yellow
marks cross the white edge. Draw the outline last for a continuous frame.

Each style belongs to one call. The ordinary fill still works as before.
Try splitting a checkerboard after column 4. Both ends count, so the
second piece starts at 5.

```go
screen.FillRectangle(0, 0, 11, 7, graphics.Blue)
checks := graphics.FillStyle{Pattern: graphics.FillCheckerboard}
screen.FillRectangleWithStyle(0, 0, 4, 7, checks, graphics.Yellow)
screen.FillRectangleWithStyle(5, 0, 11, 7, checks, graphics.Yellow)
```

Here are the first twelve pixels of two rows. Each `#` is yellow and
each dot is blue. Run the [checked example](../example_test.go) with
`go test -run ExampleCanvas_FillRectangleWithStyle .` at the repository root.

```text
y = 0   ####....####
y = 4   ....####....
```

The tile starts at canvas pixel (0,0). Column 5 continues the same
four-pixel square as column 4. Move the left edge to −3 and the visible
pattern stays put. Reversing corners or clipping a shape never restarts
the tile. Moving a shape one pixel changes which part of the tile it covers.

| Pattern | Pixels that get ink |
| --- | --- |
| `FillSolid` or `graphics.FillStyle{}` | Every pixel in the fill |
| `FillHorizontal` | Rows 0, 4, 8 and so on |
| `FillVertical` | Columns 0, 4, 8 and so on |
| `FillHatch` | Diagonals where x + y is a multiple of four |
| `FillCrossHatch` | Those diagonals plus the ones where x − y is a multiple of four |
| `FillCheckerboard` | Alternating 4×4 squares, starting with ink at the top left |
| `FillCustom` | The ones in your own eight rows |

Design a diamond with eight bytes. Read each row from left to right.
The high bit of the first byte is the top-left pixel. The comments show
the tile as a picture, with a dot for each zero and a `#` for each one.

```go
diamond := graphics.FillStyle{
    Pattern: graphics.FillCustom,
    Rows: [8]byte{
        0b00011000, // ...##...
        0b00111100, // ..####..
        0b01111110, // .######.
        0b11111111, // ########
        0b11111111, // ########
        0b01111110, // .######.
        0b00111100, // ..####..
        0b00011000, // ...##...
    },
}
screen.FillRectangle(16, 24, 79, 87, graphics.Blue)
screen.FillRectangleWithStyle(16, 24, 79, 87, diamond, graphics.Yellow)
screen.Rectangle(16, 24, 79, 87, graphics.White)
```

The tile repeats every eight pixels across and down. Eight zero bytes
leave the picture untouched. Eight `0xff` bytes fill it solid. Presets
ignore `Rows`. An unknown pattern draws nothing. Editing your style
changes later calls only. Try the [two quilt edits](EXAMPLES.md#graphics-examples)
in [Patchwork Quilt](../examples/quilt/main.go).

Use the same coordinates as the ordinary fill and insert the style just
before the color. The pattern applies to the entire boundary too.

| Ordinary fill | With a pattern | Draw last for a solid edge |
| --- | --- | --- |
| `FillRectangle` | `FillRectangleWithStyle` | `Rectangle` |
| `FillCircle` | `FillCircleWithStyle` | `Circle` |
| `FillEllipse` | `FillEllipseWithStyle` | `Ellipse` |
| `FillRoundRectangle` | `FillRoundRectangleWithStyle` | `RoundRectangle` |
| `FillPolygon` | `FillPolygonWithStyle` | `Polygon` |
| `PieSlice` | `PieSliceWithStyle` | `Arc` and two lines to the center |
| `Sector` | `SectorWithStyle` | `EllipticalArc` and two lines to the center |

Try two curved patches with stripes at the same height.

```go
stripes := graphics.FillStyle{Pattern: graphics.FillHorizontal}
screen.FillCircleWithStyle(48, 56, 31, stripes, graphics.Yellow)
screen.FillEllipseWithStyle(124, 56, 31, 20, stripes, graphics.Yellow)
```

Round the corners of a checkerboard. Trace a continuous edge last.

```go
checks := graphics.FillStyle{Pattern: graphics.FillCheckerboard}
screen.FillRoundRectangleWithStyle(16, 24, 79, 87, 10, checks, graphics.Yellow)
screen.RoundRectangle(16, 24, 79, 87, 10, graphics.White)
```

Add `"image"` to the imports for a triangle with vertical stripes.

```go
triangle := []image.Point{{16, 87}, {48, 24}, {79, 87}}
vertical := graphics.FillStyle{Pattern: graphics.FillVertical}
screen.FillPolygonWithStyle(triangle, vertical, graphics.Yellow)
```

Use crosshatching on a circular slice and an oval wedge.

```go
cross := graphics.FillStyle{Pattern: graphics.FillCrossHatch}
screen.PieSliceWithStyle(48, 56, 31, 0, 270, cross, graphics.Yellow)
screen.SectorWithStyle(124, 56, 31, 20, 300, 60, cross, graphics.Yellow)
```

## Region fills

Start with the [first drawing](../README.md#first-drawing) using
Turbo Graphics v0.19.0 or later. Replace the circle with a tiny box
split by a red stripe. Run `go run .` from your project directory after
each edit to start with a fresh box.

```go
screen.FillRectangle(1, 1, 7, 5, graphics.Blue)
screen.Line(4, 1, 4, 5, graphics.Red)
screen.Rectangle(0, 0, 8, 6, graphics.White)
screen.FloodFill(2, 2, graphics.Yellow)
```

Flood changes the connected blue patch on the left. To cross the stripe
and stop at white, replace only the last line and run again.

```go
screen.BoundaryFill(2, 2, graphics.White, graphics.Yellow)
```

To keep some blue and red, replace the final call with these two lines.

```go
style := graphics.FillStyle{Pattern: graphics.FillHorizontal}
screen.FloodFillWithStyle(2, 2, style, graphics.Yellow)
```

Keep the style and try this last line on another fresh box.

```go
screen.BoundaryFillWithStyle(2, 2, graphics.White, style, graphics.Yellow)
```

Read each row from x = 0 through 8. W is white, B blue, R red and Y yellow.

| Fresh box or fill | Row 2 (seed) | Row 4 |
| --- | --- | --- |
| Original | `WBBBRBBBW` | `WBBBRBBBW` |
| Flood | `WYYYRBBBW` | `WYYYRBBBW` |
| White boundary | `WYYYYYYYW` | `WYYYYYYYW` |
| Horizontal flood | `WBBBRBBBW` | `WYYYRBBBW` |
| Horizontal boundary | `WBBBRBBBW` | `WYYYYYYYW` |

Solid flood paints 15 pixels. Boundary paints all 35 inside. With stripes,
only row 4 changes. The seed stays blue because gaps let the fill pass
through while keeping all four original bytes. Run the
[checked examples](../example_test.go) with
`go test -run 'ExampleCanvas_BoundaryFill' .` at the repository root.

Both rules follow left, right, up and down through the starting picture.
Diagonal contact alone doesn't connect patches. A seed outside the canvas
does nothing.

- **Flood** follows the seed's exact red, green, blue and alpha bytes.
  [Transparent black](IMAGES.md#drawing-sprites) and opaque black form separate
  patches. If the seed already matches opaque ink, flood skips the call.
- **Boundary** visits every reachable color except the exact opaque border.
  A black border lets transparent pixels through. Click the border itself
  and nothing happens. Existing ink allows passage unless it is the border.
  You can even paint with the border color. Those new pixels can stop
  your next fill. A shape fill includes its edge. A boundary fill always
  leaves its border untouched.

Choose any [patterned fill](#patterned-fills). The tile starts at local
(0,0) in each canvas or [view](IMAGES.md#viewports), wherever you click. A zero
style paints solid. An unknown pattern, empty custom tile or pattern that
misses the whole patch leaves it unchanged.

Erase one white pixel before a boundary fill and paint can escape to
the edges. A view stops the spill at its own edges. Try this in
[Coloring Book](EXAMPLES.md#coloring-book).

Next → [Add a label](TEXT.md) · [Guide](USER_GUIDE.md)
