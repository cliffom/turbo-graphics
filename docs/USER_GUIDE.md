# Drawing with Turbo Graphics

This guide uses [Turbo Graphics v0.21.0](https://github.com/cliffom/turbo-graphics/releases/tag/v0.21.0).
With Go 1.27.5 or later, follow the [first drawing](../README.md#first-drawing)
to create a module and install the library. To upgrade a project that
already imports Turbo Graphics, run these commands in its module directory.

```sh
go get github.com/cliffom/turbo-graphics@v0.21.0
go mod tidy
```

Check [`LinePattern` compatibility](#upgrading-linepattern) if you store
patterns or use generic constraints. See the [upgrade guide](../README.md#upgrade-an-existing-project)
for older imports, local replacements and vendoring.

You can run [Technical Drawing](#technical-drawing) from any directory
or try all [22 examples](#graphics-examples) from the repository root.
Press **Esc** to close a drawing. In Confirm Quit, also press **Y**.

## Draw on a canvas

`graphics.New(640, 480)` returns a black canvas and an error to check.
Each dimension must be between 1 and `graphics.MaxDimension` (4096).
On this canvas, (0, 0) is the top left and (639, 479) is the bottom right.
Increase x to move right and y to move down.
Use `screen.Size()` to get the dimensions in canvas pixels as an
`image.Point`. Its `X` is the width and its `Y` is the height. Resizing the
window leaves these dimensions unchanged.

Replace the `screen.Circle` line in the [first drawing](../README.md#first-drawing)
with a single pixel. Try one of the [16 named colors](../examples/palette/main.go)
or mix red, green and blue with `graphics.RGB`. Each intensity runs from 0 to 255.

```go
screen.Pixel(320, 240, graphics.Yellow)
```

## Shapes and text

Replace the pixel with these calls. The circle forms a boundary that
keeps the fill inside. Try moving the fill point to (0, 0).

```go
screen.Clear(graphics.Blue)
screen.Circle(320, 240, 100, graphics.Yellow)
screen.FloodFill(320, 240, graphics.RGB(40, 120, 160))
screen.Text(270, 234, "Hello, Graphics!", graphics.White)
```

Drawing clips at the edges. Rectangle corners and line endpoints are inclusive.
Negative radii have no effect. Text uses 7×13 cells for printable ASCII
with a replacement glyph for other characters.

Draw the whole picture before calling `screen.Show()` from `main`. It returns
nil on close and reports startup failures as errors. Each process gets one
display attempt, even if it fails. In a new project, run
`go doc -all github.com/cliffom/turbo-graphics` for the palette,
drawing methods and coordinate limits.

### Region fills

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
  [Transparent black](#drawing-sprites) and opaque black form separate
  patches. If the seed already matches opaque ink, flood skips the call.
- **Boundary** visits every reachable color except the exact opaque border.
  A black border lets transparent pixels through. Click the border itself
  and nothing happens. Existing ink allows passage unless it is the border.
  You can even paint with the border color. Those new pixels can stop
  your next fill. A shape fill includes its edge. A boundary fill always
  leaves its border untouched.

Choose any [patterned fill](#patterned-fills). The tile starts at local
(0,0) in each canvas or [view](#viewports), wherever you click. A zero
style paints solid. An unknown pattern, empty custom tile or pattern that
misses the whole patch leaves it unchanged.

Erase one white pixel before a boundary fill and paint can escape to
the edges. A view stops the spill at its own edges. Try this in
[Coloring Book](#coloring-book).

### Patterned fills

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
the black canvas. On a [transparent layer](#drawing-layers) they stay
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
changes later calls only. Try the [two quilt edits](#graphics-examples)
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

### Measure a label

Start with the [first drawing](../README.md#first-drawing).
To experiment without changing an existing project, follow its setup
steps in a new directory.

Replace the circle with these three lines. Subtract the label width
from the canvas width and split the remaining space between the two sides.

```go
label := "Go"
size := graphics.TextSize(label, 1)
screen.Text((screen.Size().X-size.X)/2, 40, label, graphics.Yellow)
```

At 1× each character reserves a 7×13 cell. The width includes spaces and
the gap after the last glyph. Try adding a space before the G. The whole
line stays centered while the letters move to the right.

### Scale and align text

Replace the three lines above with this sign. Use the same label and
scale for measurement and drawing. At 2×, "Go" measures 28×26 pixels.
Each ink pixel becomes a 2×2 square. [Enlarging the window](#pixel-art-windows)
magnifies the whole picture and leaves those canvas measurements alone.

```go
label, scale := "Go", 2
size := graphics.TextSize(label, scale)
left, right := 20, 120
xLeft := left
xCenter := left + (right-left-size.X)/2
xRight := right - size.X

rowHeight := 48
for row, x := range []int{xLeft, xCenter, xRight} {
    top := 40 + row*rowHeight
    screen.FillRectangle(left, top, right-1, top+rowHeight-1, graphics.Blue)
    y := top + (rowHeight-size.Y)/2
    screen.TextScaled(x, y, label, scale, graphics.Yellow)
}
```

The sign spans columns 20 through 119. Its right edge is exclusive, so
120 is the first column outside. The three rows start their text at
20, 56 and 92. The last row ends its cells at the right edge even when
the last letter leaves a gap. Each row uses the measured height to
center the label vertically. Try "Go!" at 3×.

Text stays on one line. A tab, newline, unsupported character or invalid
UTF-8 byte takes one replacement cell. Empty text, a scale of zero or
less, or a width or height too large for a Go `int` gives a zero size.
`TextScaled` then draws nothing. A valid line can be wider than the canvas.
Only the part inside the canvas appears. Keep the label small enough
to fit the sign because the sign itself does not clip the text.

Open [Text Scoreboard](../examples/scoreboard/main.go) to see the
same arithmetic with changing numbers. Try the [gallery edits](#graphics-examples).

### Anchor a label

For all four experiments from here through [Fit a score](#fit-a-score),
replace your project's `main.go` with a fresh copy of
[Arcade Title Screen](../examples/arcade/main.go) each time.
In `main`, delete the declarations of `titleFace` and `score`.
Replace just the call to `drawScreen` with the snippet, keeping the canvas
creation, error checks and window options. Run `go run .` in your module.

To line up scores, give the drawing method the edge you want to keep.

```go
style := graphics.TextStyle{Face: graphics.Arcade5x7(), Scale: 2, Align: graphics.TextRight}
screen.TextWithStyle(300, 76, "1000", style, graphics.Yellow)
```

`graphics.TextSizeWithStyle("1000", style)` gives 46×14. Four five-pixel
cells and three one-pixel gaps take 23 pixels before doubling. The first
cell starts at x = 254. The exclusive right edge is 300, so the last
possible ink is at 299. A letter can leave some of its cell blank.

Choose one anchor on each axis. Both apply to the whole measured rectangle
after scaling, including leading and trailing spaces.

| Horizontal | Vertical | What to subtract from the anchor |
| --- | --- | --- |
| `TextLeft` | `TextTop` | Nothing |
| `TextCenter` | `TextMiddle` | Half the width or height, rounded down |
| `TextRight` | `TextBottom` | The full width or height |

For example, a 17-pixel line centered at 80 starts at 72. To stack upright
letters from top to bottom, center the column on both axes.

```go
side := graphics.TextStyle{
    Face: graphics.Arcade5x7(), Scale: 2, Direction: graphics.TextVertical,
    Align: graphics.TextCenter, VAlign: graphics.TextMiddle,
}
screen.TextWithStyle(32, 110, "PLAY", side, graphics.LightCyan)
```

The gap now runs down the column. The zero style uses `TextHorizontal`,
left and top alignment, and the original 7×13 face. Its seventh column
belongs to every cell, even the last, with no extra spacing. Styled scale
zero means 1×. The earlier `TextSize` and `TextScaled` still require
positive scales. Empty text, negative scale, an unknown alignment or
direction, or a dimension overflowing `int` gives zero size and no drawing.
A canvas or view clips after placement. Blank pixels keep their color
and transparency.

### Make a bitmap face

Design a small L. Read each byte from bit 2 on the
left to bit 0 on the right, one row at a time from the top.

```go
face, err := graphics.NewBitmapFace(3, 3, 1, map[rune][]byte{
    'L': {0b100, 0b100, 0b111},
})
if err != nil {
    log.Fatal(err)
}
style := graphics.TextStyle{Face: face, Scale: 4}
screen.TextWithStyle(10, 10, "L L", style, graphics.Yellow)
screen.TextWithStyle(10, 30, "LL", style, graphics.LightCyan)
```

Build once and reuse the face with any ink. The constructor copies the
map entries and rows. Supply at least one printable ASCII key from
`!` through `~`. Width is 1–8, height 1–`MaxDimension`, spacing
0–`MaxDimension`. Each glyph needs exactly one byte per row, with all
bits above the width clear. A space always advances without painting.
Each missing character uses your `?` or a blank cell if you omit it.
Tabs, newlines and each malformed byte also take one such cell.

Both supplied faces cover printable ASCII. The default uses Go's
basicfont.Face7x13, derived from public domain X11 misc-fixed, with its
replacement glyph. Arcade5x7 uses `?` for replacements. Codex drew the
5×7 lettering for Turbo Graphics under the project's [MIT license](../LICENSE).

### Fit a score

Let your program choose how small the digits can get.
Measure at 1× before dividing. A 50-pixel field allows 3× for "9" and
2× for "1000". Even a narrower field keeps at least 1×, so use a
[view](#viewports) if you need to clip to the field.

```go
score := "1000"
style := graphics.TextStyle{Face: graphics.Arcade5x7(), Align: graphics.TextCenter}
width := graphics.TextSizeWithStyle(score, style).X
if width > 0 {
    style.Scale = min(3, max(1, 50/width))
    screen.TextWithStyle(80, 8, score, style, graphics.Yellow)
}
```

Run the [checked examples](../example_test.go) with
`go test -run 'ExampleNewBitmapFace|Example.*Text.*Style' .`.

### Paths and polygons

For a wider path or a dashed route, try [line styles](#line-styles).

Add `"image"` to the imports in the first drawing.
Replace the circle with a roof. Move the peak by changing the second point.

```go
roof := []image.Point{{120, 300}, {320, 100}, {520, 300}}
screen.Polyline(roof, graphics.Yellow)
screen.Polygon(roof, graphics.White)
```

Run with just the first call to see the open sides. The second traces
them in white and adds the base. A path needs two entries and a polygon
needs three. A coordinate outside ±`graphics.MaxCoordinate` cancels
the whole call.

To paint the roof, keep the same points and replace both calls with

```go
screen.FillPolygon(roof, graphics.LightRed)
screen.Polygon(roof, graphics.White)
```

The fill includes the boundary. Where sides cross, each crossing
switches between outside and inside (the even–odd rule).

### Pen drawing

Start with the [first drawing](../README.md#first-drawing) using
Turbo Graphics v0.16.0 or later. Replace the circle with these lines
and run `go run .` from your project directory.

```go
pen := screen.Pen(graphics.Yellow)
pen.MoveTo(24, 144)
for _, height := range []int{48, 80, 56} {
    pen.LineBy(0, -height)
    pen.LineBy(32, 0)
    pen.LineBy(0, height)
    pen.MoveBy(12, 0)
}
```

What will happen if you change the last `MoveBy` to `LineBy`? Run it.
Each trip up, across and down now ends with a yellow line along the
ground. It crosses each gap and extends 12 pixels past the last building.
Restore `MoveBy` to lift the pen for each step across the gap.

Use `Line` for a single segment when you know both endpoints. Use
[`Polyline`](#paths-and-polygons) when you already have a slice of points.
Use a pen when you find the next point as you go.

- `MoveTo` and `LineTo` take a destination. A new pen starts at (0,0).
  `pen.Position()` gives you a copy of its current point.
- `MoveBy` and `LineBy` take steps from that point. Positive x goes right
  and positive y goes down, so `-height` takes you up to the roof.
- Moves leave the picture alone. By default lines include both endpoints
  and a line back to the same point paints one pixel. See the
  [checked example](../example_test.go) for two buildings with a blue gap.

Only the picture clips. On a 5×5 canvas, move to (2,2), then draw to
(7,2), (7,4) and (2,4). The middle stroke stays hidden. The return stroke
comes in from the right on row 4, leaving row 3 clear. Now try
`pen.MoveTo(graphics.MaxCoordinate+1, 0)`. The pen stays at (2,4).
All four operations ignore a destination outside ±`graphics.MaxCoordinate`
on either axis, even when you use steps.

Try two pens in place of the circle. Each keeps its own point and ink.

```go
walls := screen.Pen(graphics.White)
lights := screen.Pen(graphics.Yellow)
walls.MoveTo(1, 4)
walls.LineTo(1, 1)
lights.MoveTo(2, 3)
lights.LineTo(3, 3)
lights.SetInk(graphics.LightCyan)
walls.LineTo(4, 1)
lights.LineTo(3, 2)
```

Only the last stroke uses cyan. It covers the yellow endpoint at (3,3)
while (2,3) stays yellow and the roof stays white. `SetInk` changes
future strokes on that pen alone. Clearing the canvas leaves both pens
ready to continue. Draw from one goroutine. A zero-value `graphics.Pen`
stays at (0,0) and draws nothing, as does a pen from a nil or uninitialized
canvas. Try the [two Skyline edits](#graphics-examples).

### Line styles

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
[two gallery edits](#graphics-examples). The yellow walking trail has
its own endpoints and style, so neither road edit changes it.

### Custom strokes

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

### Upgrading LinePattern

In v0.20.0, `LinePattern` changed from `uint8` to `uint16`. Named and
positional two-field `LineStyle` literals still work. The solid, dashed
and dotted presets keep their values of 0, 1 and 2.

- If a generic function accepts only `~uint8`, allow `~uint16` too
  or accept `graphics.LinePattern` directly.
- For old one-byte records, validate the preset value before converting
  it to `graphics.LinePattern`. Check binary layouts before writing new data.
- For custom patterns, store a separate custom flag and the original mask
  byte. Rebuild the pattern with `graphics.CustomLinePattern` when reading.
  Converting a custom pattern to a byte loses the distinction from presets.

### Closed outlines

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

### Inward curves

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

Try the [Technical Drawing edits](#technical-drawing).
Run the [checked examples](../example_test.go) from the repository root
with `go test -run 'ExampleCustomLinePattern|ExamplePen_SetStyle' .`.

### Arcs

Replace the first drawing's circle with two curves.

```go
screen.Arc(320, 240, 100, 0, 90, graphics.Yellow)
screen.EllipticalArc(320, 240, 180, 80, 300, 60, graphics.LightCyan)
```

Start at the right (0°) and count counterclockwise to the top (90°).
Both ends count. The second curve wraps through 0° for a 120° sweep.
On an oval, stretch the circle horizontally and vertically to the given
radii. Equal angles draw nothing. Different angles that finish where
they started, such as 0° and 360°, draw one full turn. A zero radius
flattens the curve onto the other axis. Two zeros give a point.

### Filled slices

Use the same angles to fill from the center to the curve. Try these
side by side in place of the first drawing's circle.

```go
screen.PieSlice(160, 240, 100, 0, 90, graphics.Yellow)
screen.Sector(440, 240, 160, 80, 0, 90, graphics.LightCyan)
```

Both include the two straight edges. The last slice drawn wins on a
shared edge. Equal angles leave even the center alone. A flattened
slice extends to the center.

### Rounded rectangles

Replace the circle with a sign. Use the same corners and radius twice
so the outline follows the fill.

```go
radius := 24
screen.FillRoundRectangle(200, 180, 440, 300, radius, graphics.Blue)
screen.RoundRectangle(200, 180, 440, 300, radius, graphics.White)
```

Try 0 for square corners or 100 for the roundest ends that fit.
The radius stops growing at half the shorter distance between corners,
rounded down. Values outside 0 through `graphics.MaxCoordinate` draw nothing.

## Animate a drawing

In the [first drawing](../README.md#first-drawing), keep the call to
`graphics.New(640, 480)` and its error check. Replace the circle and the
entire `if` block that calls `Show` with this code.
Hold an arrow to move the ball. Press Space to change its color.

```go
x, y := 320, 240
ink := graphics.Yellow
err = screen.Animate(func(in graphics.Input) bool {
    if in.KeyDown(graphics.KeyLeft) {
        x = max(16, x-3)
    }
    if in.KeyDown(graphics.KeyRight) {
        x = min(623, x+3)
    }
    if in.KeyDown(graphics.KeyUp) {
        y = max(16, y-3)
    }
    if in.KeyDown(graphics.KeyDown) {
        y = min(463, y+3)
    }
    if in.KeyPressed(graphics.KeySpace) {
        if ink == graphics.Yellow {
            ink = graphics.LightCyan
        } else {
            ink = graphics.Yellow
        }
    }
    screen.Clear(graphics.Black)
    screen.FillCircle(x, y, 16, ink)
    return true
})
if err != nil {
    log.Fatal(err)
}
```

Each focused display frame calls your function once. The rate depends on
the display and the time you spend drawing. Keep the function short and
draw only there. Returning `true` shows the complete frame. If nothing
changed, you can return `true` without drawing. The previous picture stays
visible and you keep receiving input. Remove `Clear` to leave a trail.
Return `false` to close without showing another frame.
For example, replace `return true` with `return !in.KeyPressed(graphics.KeyEnter)`.
Run again to start over. Call one display method per program.

## Keyboard and mouse

In the ball example, `KeyDown` moves the ball as long as you hold an
arrow. `KeyPressed` changes the color only once each time you press Space.

`KeyDown` includes the first frame of a press. `KeyPressed` and `KeyReleased`
are true for one frame each. Keys include the arrows, A–Z, 0–9, Space,
Enter, left and right Shift, Tab and Backspace. Several changes in one
frame are combined. Releasing and immediately pressing again can set both
`KeyReleased` and `KeyPressed` in the same frame.

For a paintbrush, replace the callback body with these lines.

```go
mx, my, inside := in.MousePosition()
if inside && in.MouseDown(graphics.MouseLeft) {
    screen.FillCircle(mx, my, 3, graphics.LightCyan)
}
return true
```

Remove the now unused `x, y` and `ink` declarations too. The mouse uses
canvas pixels even on Retina displays. The four corner pixels count as
inside. Outside the drawing, including any margins, `MousePosition` returns
`0, 0, false`. A drag can continue outside until release. A press starting
outside is ignored. Use `MousePressed` and `MouseReleased` for transitions
with `MouseLeft`, `MouseMiddle` or `MouseRight`.

Switching to the terminal pauses animation. Returning resumes without
catching up. Held controls report a release on return. Release and press
again to use them. By default, **Esc** closes the focused graphics window.

## Confirm before quitting

Run [Confirm Quit](../examples/confirm/main.go) with `go run ./examples/confirm`.
Press **Esc** or click the close button. The ball stops while you decide.
Press **N** to resume, then try closing again and press **Y** to quit.

In v0.18.0 or later, set `HandleClose: true` in the `graphics.WindowOptions`
you pass to `AnimateWithOptions` or `AnimateFixed`. Keep the decision in
your program. For example, declare `confirm := false` before the update
function and start the function with these lines.

```go
if in.CloseRequested() {
    confirm = true
    return true
}
if confirm {
    if in.KeyPressed(graphics.KeyN) {
        confirm = false
    }
    return !in.KeyPressed(graphics.KeyY)
}
```

Draw the question whenever `confirm` is true. Returning `true` keeps the
window open, even if you ignore the request. Returning `false` exits.
`Show` and `ShowWithOptions` always close normally.

**Esc**, the desktop close button and system quit commands all request a
close. On macOS, try **⌘Q** or **⌘W**. The shortcut consumes **W** until
you release it. Plain **W** still works. Holding **Esc** sends one request.
Release and press again for another.

Requests wait for the next focused update, even across a focus change.
Multiple requests before that update count as one. With fixed animation,
only the first tick in a batch sees the request. At one tick per second
the prompt can take up to a second to appear.

## Pixel sprites

Choose **Pixel Sprites** in the [graphics examples](#graphics-examples)
to see one creature in two colors over a checkerboard. The program builds
one sprite per palette with `graphics.MustNewSprite` and draws each at
1×, 2×, 4× and 8×.

For artwork built into your program, declare a sprite once above
`func main()` in the [standalone program](../README.md#first-drawing).
Go builds it at startup.

```go
var creature = graphics.MustNewSprite([]string{
    "  GGG  ",
    " GGGGG ",
    " GWGWG ",
    " GGGGG ",
    " G   G ",
}, map[rune]graphics.Color{
    'G': graphics.LightGreen,
    'W': graphics.White,
})
```

Replace the circle inside `main` with these three calls. Reuse the same
sprite at its original size, twice its size and four times its size.

```go
screen.DrawSprite(100, 80, creature, 1)
screen.DrawSprite(120, 80, creature, 2)
screen.DrawSprite(140, 80, creature, 4)
```

Each rune counts as one cell, even a symbol like `█`. An ordinary space
leaves the background alone. Every other rune needs a palette color,
which can include black. The sprite keeps its own copy of the colors.
`creature.Width()` and `creature.Height()` give the original 7×5 size,
including transparent margins.

The first two arguments place the top-left corner. At scale 2 each cell
covers a 2×2 square, so the middle creature takes up 14×10 canvas pixels.
Drawing clips at the canvas edges. A nonpositive scale, nil sprite or
zero-value sprite draws nothing.

Change a `G` to a `W` or change a palette color and run again. Then add a space to
the beginning of every row. How far does each creature move at its scale?

### Handling artwork errors

`MustNewSprite` panics if the artwork or palette is invalid. Use it when
a mistake in the artwork is a bug in your program. For rows loaded from
a file or supplied by a player, use `NewSprite`
so you can report the error and let the player try again.

```go
func drawCreature(screen *graphics.Canvas, rows []string, palette map[rune]graphics.Color) {
    sprite, err := graphics.NewSprite(rows, palette)
    if err != nil {
        log.Print(err)
        return
    }
    screen.DrawSprite(100, 80, sprite, 4)
}
```

Both constructors require equal row lengths and dimensions from 1 through
`graphics.MaxDimension`. Missing colors and a palette entry for space are
also errors. Row and column numbers start at one.

## Drawing sprites

Choose **Drawing Sprites** in the [graphics examples](#graphics-examples).
The checkerboard shows through the hollow tiles in the top row.
The bottom row uses a second snapshot with the centers filled.

Use a small canvas for the artwork. Here the first snapshot keeps its
hollow center even though both rows are drawn after the fill.

```go
art, err := graphics.New(16, 16)
if err != nil {
    log.Fatal(err)
}
art.ClearTransparent()
art.Rectangle(1, 1, 14, 14, graphics.Black)
outline := art.Sprite()

art.FillRectangle(2, 2, 13, 13, graphics.Yellow)
tile := art.Sprite()

screen.Clear(graphics.LightBlue)
for column, scale := range []int{1, 2, 4, 8} {
    screen.DrawSprite(16+column*160, 16, outline, scale)
    screen.DrawSprite(16+column*160, 176, tile, scale)
}
```

Change the outline color before the first `Sprite()` and run again.
Which copies change if you edit only the fill color instead?

- `New` and `Clear(graphics.Black)` give you opaque black. Use
  `ClearTransparent()` to start with empty space or reuse the canvas for
  another pose. Every ink color draws opaque pixels. You can draw a sprite
  into the artwork too. Its gaps leave the pixels underneath untouched.
- `GetPixel` returns black for transparent pixels, opaque black and
  coordinates outside the canvas. Transparent pixels look black in the
  window. `FloodFill` distinguishes transparent areas from black ones.
- `Sprite()` copies the whole canvas, including margins and holes. Each
  copy keeps four bytes per pixel, even for gaps. A 16×16 tile needs
  1 KiB of pixels. Save the result and call `DrawSprite` each frame.
  Take another snapshot when you need a different picture.

## Viewports

Start with the [first drawing](../README.md#first-drawing) using
Turbo Graphics v0.17.0 or later. Add `"image"` to the imports and replace
the circle with these lines. Keep `screen.Show()` and run `go run .`
from your project directory.

```go
panel, err := screen.View(image.Rect(40, 40, 200, 140))
if err != nil {
    log.Fatal(err)
}
panel.Clear(graphics.Blue)
panel.Line(-20, 50, 180, 50, graphics.Yellow)
```

The blue panel is 160×100. Its (0,0) is screen pixel (40,40). The line
runs past both edges, but only screen columns 40 through 199 turn yellow
on row 90. Change the rectangle to `image.Rect(60, 40, 220, 140)`.
The panel moves 20 pixels right without changing the line. Restore the
original rectangle before continuing.

- A view uses canvas pixels one for one. The rectangle includes `Min`
  and excludes `Max`. Drawing endpoints include both ends. An empty,
  inverted or overhanging rectangle returns a nil view and an error.
  For example, `panel.View(image.Rect(0, 0, 161, 100))` fails even
  though there is room on the screen.
- Nested views start from their immediate parent. In
  `panel.View(image.Rect(5, 8, 25, 18))`, the child's (0,0) is
  panel pixel (5,8) and screen pixel (45,48). Check each error.
  Every view starts patterns at its own (0,0) and has independent pens.
- The pixels are live in both directions, including overlapping areas.
  `panel.ClearTransparent()` zeros all four channels in the screen region.
  `panel.Clear(graphics.Black)` restores opaque black there.
  [ReadPixels](#capture-a-frame) copies only tightly packed local rows,
  here 160 × 100 × 4 bytes. A small view keeps the entire backing
  storage alive.
- Draw from one goroutine. Call `Show` or any animation method on the
  original canvas or a shallow copy of it. Even a full-size view returns
  an error before using the program's display attempt.

### Copy between panels

Use `View` to draw directly on the screen. Use `New` and
[`DrawCanvas`](#drawing-layers) to keep an independent layer you can
redraw and place elsewhere. Use [`Sprite`](#drawing-sprites) for a
frozen copy of the current pixels.

**`DrawCanvas` does nothing when both canvases share storage, even for
disjoint sibling views.** This includes shallow copies, a parent and
child, nested views and overlapping views. Add this after the yellow line
to try two separate regions of the same screen.

```go
src, err := screen.View(image.Rect(40, 40, 200, 140))
if err != nil {
    log.Fatal(err)
}
dst, err := screen.View(image.Rect(240, 40, 400, 140))
if err != nil {
    log.Fatal(err)
}
src.ClearTransparent()
src.Line(0, 50, 159, 50, graphics.Yellow)
dst.Clear(graphics.Green)
dst.DrawCanvas(0, 0, src, 1) // Still green.
snap := src.Sprite()
dst.DrawSprite(0, 0, snap, 1)
```

The yellow line appears on green. Transparent gaps leave the green
alone. Remove the last two lines to see the untouched destination.

### Mouse input in a panel

Return to the first panel and leave out the copy experiment. Replace
the entire `Show` block with this code. The mouse reports screen
coordinates. Check both the window and panel before subtracting the
panel origin.

```go
bounds := image.Rect(40, 40, 200, 140)
err = screen.Animate(func(in graphics.Input) bool {
    x, y, inside := in.MousePosition()
    point := image.Pt(x, y)
    if inside && point.In(bounds) && in.MouseDown(graphics.MouseLeft) {
        local := point.Sub(bounds.Min)
        panel.FillCircle(local.X, local.Y, 3, graphics.White)
    }
    return true
})
if err != nil {
    log.Fatal(err)
}
```

## Drawing layers

Choose **Drawing Layers** in the [graphics examples](#graphics-examples).

Watch the bee cross the garden. The yellow flower on the left is a
snapshot. The other three flowers come from one small canvas, drawn at
three sizes. Every 90 frames the program changes the petals on that
canvas. The bee moves every frame.

Try the same idea with two circles on a screen you created with `New`.

```go
art, err := graphics.New(32, 32)
if err != nil {
    log.Fatal(err)
}
art.ClearTransparent()
art.FillCircle(16, 16, 12, graphics.Yellow)
original := art.Sprite()

art.FillCircle(16, 16, 6, graphics.Red)
screen.DrawSprite(20, 20, original, 2)
screen.DrawCanvas(120, 20, art, 2)
```

Both calls draw a 64×64 area at scale 2. The snapshot on the left stays
yellow. The canvas on the right shows the red center. Try changing the
second `FillCircle` to use `graphics.LightGreen` and run again.

- Use `Sprite()` to keep an earlier picture. Use `DrawCanvas` when you only
  need the latest picture. Keep the small canvas and redraw it when the
  scene changes. Drawing it reads its pixels immediately without making a
  snapshot. Later edits leave pictures already on the screen alone.
- Both calls put the top left at `(x, y)`, including transparent margins.
  Each opaque pixel becomes a square with sides of length `scale`. Black
  draws black. Gaps preserve the background, even if it is transparent.
  The screen clips the edges. A nil source or nonpositive scale draws nothing.
- Drawing a canvas onto itself does nothing. A copy like `alias := *art`
  still shares its pixels. To copy a picture within the same canvas, use
  `art.DrawSprite(x, y, art.Sprite(), 1)`. Draw from one goroutine.

## Flip a pose and select a frame

Build one right-facing pose before animation starts. The space at the
left counts toward its width.

```go
pose := graphics.MustNewSprite([]string{
    " YY ",
    " YYY",
    " Y  ",
}, map[rune]graphics.Color{'Y': graphics.Yellow})
facing := graphics.FlipNone
```

In the frame callback, keep the last direction when neither arrow is held.

```go
if in.KeyDown(graphics.KeyLeft) {
    facing = graphics.FlipHorizontal
} else if in.KeyDown(graphics.KeyRight) {
    facing = graphics.FlipNone
}
screen.Clear(graphics.Blue)
screen.DrawSpriteFlipped(80, 60, pose, 3, facing)
return true
```

The pose turns within the same 12×9 box. Its transparent margins turn
with it. Use `graphics.FlipVertical` to turn it upside down or
`graphics.FlipHorizontal | graphics.FlipVertical` to do both.

For a sheet of three 16×16 walking poses in a row, import `"image"`
and select the middle pose. Use either a sprite made from text or a
snapshot from `art.Sprite()`.

```go
frame := image.Rect(16, 0, 32, 16)
screen.DrawSpriteRegion(80, 60, sheet, frame, 3, facing)
```

The source starts at (16, 0) and ends just before (32, 16). Only columns
16 through 31 turn and scale. Neither method changes or copies the sprite.
Transparent pixels preserve the background and drawing clips at the canvas
edges. An empty rectangle, any part outside the sheet, a nil or empty
sprite, or a scale of zero or less draws nothing.

## Fixed-rate animation

Use `Animate` or `AnimateWithOptions` for one callback per focused
display frame. Use `AnimateFixed` when a game should advance at the same
speed on different displays. For example, [Brick Breaker](../examples/bricks/main.go)
updates the paddle and ball 60 times per second and draws once after
each batch of updates.

Replace the body of `main` in the [standalone program](../README.md#first-drawing)
with this code. The ball moves 60 canvas pixels per second. Tap Space to
reverse direction.

```go
screen, err := graphics.New(320, 180)
if err != nil {
    log.Fatal(err)
}
x, dx := 160, 1
update := func(in graphics.Input) bool {
    if in.KeyPressed(graphics.KeySpace) {
        dx = -dx
    }
    if x+dx < 8 || x+dx > 311 {
        dx = -dx
    }
    x += dx
    return true
}
draw := func() {
    screen.Clear(graphics.Blue)
    screen.FillCircle(x, 90, 8, graphics.Yellow)
}
draw()
options := graphics.WindowOptions{InitialScale: 3, IntegerScale: true}
if err := screen.AnimateFixed(60, update, draw, options); err != nil {
    log.Fatal(err)
}
```

- **Update** game state, input and sounds once per tick. Both callbacks
  are required. Choose 1 through 240 ticks per second. Other rates return
  an error. Return `false` from `update` to skip the rest of the batch and
  close immediately. By default **Esc** and the close button also work between
  ticks. [HandleClose](#confirm-before-quitting) waits for an update.
- **Draw** the initial picture before starting. The first focused frame
  starts the clock. At 60 ticks per second a steady 30 Hz display runs
  two updates per frame and draws once. At 120 Hz, every other frame
  needs no update or draw. Fractional time carries forward. If the scene
  looks the same, leave the canvas untouched in `draw` to reuse its pixels
  without another upload.
- **Read input** on each tick. The first tick of a batch gets presses and
  releases observed since the last tick. A short tap can set both while
  `Down` is false. Use `pad.Pressed(graphics.ButtonSouth)` to jump once
  and `pad.Down(graphics.ButtonSouth)` to keep rising. For both quick
  taps and continuous fire, use `Pressed` **or** `Down`. Later ticks in
  that batch keep the latest held controls, mouse position and axes.
  Repeated transitions coalesce. A tap entirely between display samples
  can go unseen.
- **Handle interruptions** in the game. A slow frame catches up at most
  250 ms of simulation (15 ticks at 60 Hz). After a longer gap or a
  return to focus, the clock discards the backlog and pending gameplay actions.
  One immediate update reports `in.Interrupted()`. Previously held
  controls report a release. Release buttons and recenter sticks before
  using them again. The requested rate cannot guarantee evenly spaced
  callbacks or make up lost time after an interruption.
- **Check for disconnects** with `in.Gamepad().Disconnected()`. It reports
  an observed loss once, even if `Connected()` is already true again.
  For example, pause only if a battle is active and either signal is true.
  Leave a paused game paused and let a demo continue.

## Use a gamepad

Both animation modes support one standard gamepad.
Try these changes in [Animate a drawing](#animate-a-drawing).
Replace the two horizontal movement checks with

```go
pad := in.Gamepad()
axis, _ := pad.LeftStick()
if in.KeyDown(graphics.KeyLeft) || pad.Down(graphics.ButtonDPadLeft) || axis < -0.35 {
    x = max(16, x-3)
}
if in.KeyDown(graphics.KeyRight) || pad.Down(graphics.ButtonDPadRight) || axis > 0.35 {
    x = min(623, x+3)
}
```

Change the color test to
`if in.KeyPressed(graphics.KeySpace) || pad.Pressed(graphics.ButtonSouth) {`.
Hold a direction to move continuously. Tap the bottom face button to change
color once. The keyboard and mouse still work in the same frame.

- `Down` reports the latest held state. `Pressed` and `Released` each last one
  callback. For a variable-height jump, start on `Pressed` and use `Down`
  to keep rising. [Fixed-rate animation](#fixed-rate-animation) saves a
  press for the first tick that can use it.
- Face buttons use positions (`ButtonSouth`, `ButtonEast`, `ButtonWest`,
  `ButtonNorth`). The D-pad, shoulders, stick clicks, triggers, Back, Start
  and Guide depend on the controller and OS. On macOS, Turbo Graphics asks
  for immediate Back/Select (`ButtonBack`) input on connected controllers.
  This can disable system shortcuts tied to that button during play.
  Start and other buttons keep their normal system gestures.
- `LeftStick()` and `RightStick()` return X and Y from −1 to 1. Right and
  down are positive. Center is (0, 0). The example ignores horizontal drift
  within ±0.35. Choose your own dead zone. `Triggers()` returns left and
  right pressure from 0 (released) to 1 (fully pressed). Digital triggers
  can give just 0 and 1.

`pad.Connected()` reports whether a standard controller is selected.
The first mapped controller found at launch or during play keeps control
until it disconnects or loses its mapping. On loss, held buttons report
one release and axes and triggers return to zero. There is at least one
disconnected display sample before another controller takes over. With
no controller, all readings stay neutral after the release.

On connection or return to the window, the first sample has neutral gamepad
input and reports any releases from losing focus. Release held buttons
and recenter each deflected stick before using it again. To allow for
drift, a stick within 0.15 of center counts as centered and a released
trigger at or below 0.05 counts as at rest. These thresholds apply only
when resuming input.

## Pixel art windows

In the [first drawing](../README.md#first-drawing), use
`graphics.New(384, 216)` and center the circle at (192, 108).
Replace the entire `if` block that calls `Show` with this code.

```go
options := graphics.WindowOptions{
    Title:        "Emberfall — Mosswood Pass",
    InitialScale: 3,
    IntegerScale: true,
}
if err := screen.ShowWithOptions(options); err != nil {
    log.Fatal(err)
}
```

For animation, call `screen.AnimateWithOptions(next, options)` instead,
where `next` is your usual frame callback. An empty title keeps
**Turbo Graphics**. The options apply only to this window. Leave
`IntegerScale` off for the usual smooth fit as the window changes size.
Set [`MaxFPS`](#limit-window-work) to limit window frames and input
samples per second. Leave it at zero for the default pacing.

*`InitialScale` selects the opening size.* Here 3 requests a 1152×648
window in points, including on Retina displays. Zero and 1 both request
384×216. A negative value returns an error. Large requests shrink to fit
within 80% of the display. With `IntegerScale` on, a 1280×800 display
allows 2× (768×432). With it off, the window can use 1024×576.

*`IntegerScale` controls how the canvas fits the window.* You can use
either option alone. Resize to 1280×720 with integer fitting on. The
largest whole scale is 3×, leaving black margins of 64 points on each
side and 36 above and below. Enlarge the window further and the picture
can grow past 3×. Below 1× both settings shrink the picture proportionally
to keep it all visible. Drawing, snapshots and mouse positions stay in
384×216 canvas pixels. The pointer counts as outside in the margins.

## Limit window work

In v0.11.2 and later, `Show`, `Animate` and `AnimateFixed` automatically
reuse the previous picture between periodic redraws when you leave the
canvas untouched. The window keeps sampling input. For example,
[Paint](../examples/paint/main.go) leaves the canvas untouched while
the brush stays still, unless you change color or clear the drawing.
Writing a pixel counts as a change even if you use
the same color, so skip both clearing and drawing when nothing has changed.

On a fast display or with VSync off, the window can still process many
frames per tick. To target 60 window frames per second, add this line
just before the `AnimateFixed` call in the [fixed-rate example](#fixed-rate-animation).

```go
options.MaxFPS = 60
```

The window waits only until the next deadline. It skips missed window
frames and leaves VSync alone. The simulation still runs at the rate you
pass to `AnimateFixed`. With 60 ticks per second, try these settings.

| MaxFPS | What to expect if the window keeps up |
| --- | --- |
| 30 | Two ticks per window frame, then one draw. |
| 60 | About one window frame per tick. |
| 120 | Two input samples per tick, useful for short taps. |
| 0 (default) | The backend sets the pace, which can be very fast with VSync off. |

The backend samples controls before the wait. A limit can delay a response
and a tap between samples can go unseen. Try a higher limit or zero for
latency-sensitive controls. Rendering, VSync and timer precision can all
reduce the actual frame rate.

`MaxFPS` also limits `ShowWithOptions` and `AnimateWithOptions`. The latter
runs your callback once per focused window frame, so limiting it can slow
the animation. Use zero or 5 through 1000. Lower positive rates would put
frames at or beyond the 250 ms interruption threshold. Invalid settings
return an error before the display attempt.

## Capture a frame

Use `Canvas.ReadPixels` to check a drawing or capture an image for PNG
export. Import `"image"` and create a buffer once, after `graphics.New`
succeeds.

```go
size := screen.Size()
frame := image.NewRGBA(image.Rect(0, 0, size.X, size.Y))
```

After each draw, copy the canvas into the same image without allocating
a new buffer. You can do this without opening a window.

```go
screen.ReadPixels(frame.Pix)
```

`ReadPixels` copies four bytes per pixel (red, green, blue, alpha) from
left to right, top to bottom, with no padding between rows. It panics
before copying unless the slice length is exactly `4 * width * height`.
Unlike `GetPixel`, the copy distinguishes transparent pixels (alpha 0)
from opaque black (alpha 255).

Drawing again leaves the image unchanged until the next read. You can
edit the image without changing the canvas. To run the
[two-frame example](../example_test.go) from the repository root, use
`go test -run '^ExampleCanvas_ReadPixels$' .`.

## Test a fixed-rate animation

Import `time` and `github.com/cliffom/turbo-graphics/graphicstest` in a Go test.
Pass the same canvas and callbacks you use with
[`AnimateFixed`](#fixed-rate-animation). Each call
to `Frame` supplies one display sample. In this test, Space goes down and
back up before the first tick. The first update still sees the press.

```go
driver, err := graphicstest.NewFixed(screen, 60, update, draw)
if err != nil {
    t.Fatal(err)
}
start := time.Unix(1, 0)
driver.Frame(start, graphicstest.Sample{})
driver.Frame(start.Add(5*time.Millisecond), graphicstest.Sample{
    Keys: []graphics.Key{graphics.KeySpace},
})
driver.Frame(start.Add(8*time.Millisecond), graphicstest.Sample{})
driver.Frame(start.Add(17*time.Millisecond), graphicstest.Sample{})
```

See the [complete example](../graphicstest/example_test.go) for a check
that the tap moves a pixel just once across two updates. The
[Brick Breaker test](../examples/bricks/main_test.go) checks that a serve
moves the ball the same distance at 30, 60 and 120 display frames per second.

- Draw the initial picture yourself. Supply timestamps in order. The first
  focused sample starts the clock and buffers input. Set `Unfocused` to
  pause. The next focused sample follows the usual interruption rules.
- Describe everything currently held in each sample. Omit a key or button
  to release it. Mouse coordinates use canvas pixels, with (0, 0) inside.
  Use a negative coordinate for outside. Keep `Connected` true on every
  frame with a gamepad, including the initial neutral sample. Supply
  trigger pressures separately from digital buttons.
- Supply `graphicstest.Sample{CloseRequested: true}` for one frame to test
  a close request without a window.
- `Frame` runs callbacks before returning. If `update` returns false,
  `Frame` skips the remaining updates and draw and returns false. Later
  frames return false until you reset.
- `driver.Reset(start)` clears the clock, pending and held input, focus
  history and stop state, then primes a focused, neutral frame at `start`.
  Begin with the next timestamp. Reset your own game state and pixels
  separately. Reuse the driver and input slices for benchmarks.

Each driver runs independently on its calling goroutine. It leaves the
program's one window attempt available. Use a native window to check
display pacing, resizing, focus delivery and closing. Check hardware
mapping and input latency with real devices. A sample cannot describe a
release and re-press that both happened between two samples.

## Graphics examples

Run `go run ./examples/circles` from the repository root. Substitute any
directory below for `circles`. Each program has its own `main.go` and
uses the example name below as its window title.

Try these examples from the repository root.

```sh
go run ./examples/house
go run ./examples/pie
go run ./examples/scoreboard
go run ./examples/roadmap
go run ./examples/quilt
go run ./examples/skyline
```

In [Draw a House](#paths-and-polygons), move the second
roof point to (280, 90). Watch the outline follow the fill. Then change
the [window radius](#rounded-rectangles) to 40.
In [Pie Chart](#filled-slices), the yellow slice starts
at the right and ends at the top. Set `angle` to 60. The red slice grows
as the yellow slice shrinks. Compare the white [arcs](#arcs)
on the circle and oval.

In [Text Scoreboard](../examples/scoreboard/main.go), change "SCORES"
to "TOP SCORES" and run again. Reduce the heading scale from 3 to 2.
Does it stay centered? Replace "9" with "1000". Which edge of the
score stays fixed?

In [Road Map](../examples/roadmap/main.go), change
`surface` from width 9 to 5. The edges move inward around the same
white center. Restore 9, then change `center` from `LineDashed` to
`LineDotted`. The yellow walking trail stays in place both times.

In [Patchwork Quilt](../examples/quilt/main.go), change
just the first row of `diamond` from `0b00011000` to `0b00111100`.
Run again. The yellow tips widen at (26,32) and (34,40). The white
frame and the other patches stay put. Restore that row and switch
`stripes` from `FillHorizontal` to `FillVertical`. In the second patch,
(105,32) turns teal and (104,33) turns cyan. What happens to the diamonds?

In [Skyline](../examples/skyline/main.go), try two
[pen drawing](#pen-drawing) edits. Change the first height from 48 to 72.
Only the first roof rises, from (40,96) at its midpoint to (40,72).
The old midpoint turns back to sky. Restore 48, then change `gap` from
12 to 16. The first building stays put. The second starts at x = 72
instead of 68 and the last ends at x = 296. Look for sky between the
white walls. Restore 12 when you finish.

In [Split-Screen Dashboard](../examples/dashboard/main.go), one function
draws both graphs using [viewports](#viewports).

```sh
go run ./examples/dashboard
```

Both traces extend past the plots. Look for the untouched gap and
divider. Change `leftPeak` from 24 to 48 and run again. The yellow peak
drops from (68,68) to (68,92). Restore 24, then change `rightTop` from
44 to 56. The entire right panel moves down 12 pixels, taking the cyan
line at (188,116) to (188,128). The labels and left panel stay fixed.
Restore 44 when you finish.

### Coloring Book

Run [Coloring Book](../examples/coloring/main.go) from any directory.

```sh
go run github.com/cliffom/turbo-graphics/examples/coloring@v0.21.0
```

Each fresh left click paints once. **B** switches the
[region rule](#region-fills), **P** switches between solid and a diagonal
tile, and **R** restores just the art. **Esc** exits.

Click screen pixel (97,88). The art starts at (32,40), so this is local
(65,48). All coordinates below are local. Only the left patch turns
yellow. Press **R**, then **B** and click again. Yellow crosses the red
stripe up to the white frame. Press **R**, then **P** and repeat.
Look for yellow at (64,48), (128,48) and (192,48). The gaps at (65,48),
(128,49) and (192,49) stay blue, red and blue. Try **R**, then **B** to
keep the pattern on the left.

To try the edits, change [main.go](../examples/coloring/main.go) and run
`go run ./examples/coloring` from the repository root. Start each edit
from the defaults.

1. Set `openBorder` to `true`. Press **B** and click the same spot. Yellow
   escapes through (64,8) to (0,0). The remaining white and the legend
   stay intact. Restore `false`.
2. Change just the first byte in `rows` from `0x80` to `0xc0`. Press
   **B** and **P** and click again. Now (65,48) turns yellow and (66,48)
   stays blue. The frame stays white. Restore `0x80`.

### Technical Drawing

Run [Technical Drawing](../examples/technical/main.go) from any directory.

```sh
go run github.com/cliffom/turbo-graphics/examples/technical@v0.21.0
```

Two pens and a yellow line use the same [custom mask](#custom-strokes).
The pens split each vertical line after 19 steps. Each remembers its
own place. Look for ink at (88,75), a gap at (88,76) and ink at (88,80).

To try the edits, copy [main.go](../examples/technical/main.go) into a
new module with Turbo Graphics v0.21.0 and run `go run .` after each edit.
Alternatively, edit the example in the repository and run
`go run ./examples/technical` from the repository root.

1. Change only `outline` from width 2 to 4. The white frame grows
   through (160,42) and (160,43). Pixels (160,39) and (160,44) stay
   navy. Both holes gain two rings on the inside. Restore width 2.
2. Change only `center` from `0b11110000` to `0b11000000`. The marks at
   (50,90), (88,58) and (232,58) disappear. The marks at (48,90),
   (88,56) and (232,56) stay. The white rims still cross over the axes.
   Restore `0b11110000`.

### Arcade Title Screen

From any directory run
`go run github.com/cliffom/turbo-graphics/examples/arcade@v0.21.0`.
To edit, run a copy in your module with `go run .` or run
[Arcade Title Screen](../examples/arcade/main.go)
with `go run ./examples/arcade` from the repository root after each edit.
Look for the short guides beside the [anchors](#anchor-a-label).
The ranges below exclude the upper edge.

1. Change `titleFace` from `graphics.Arcade5x7()` to `graphics.BitmapFace{}`.
   The 3× title stays centered at (160,12) along its top. Its cells change
   from [108,213) × [12,33) to [97,223) × [12,51). Restore the arcade face.
2. Change `score` from `"9"` to `"1000"`. The 2× digits grow left from
   [290,300) to [254,300), staying within rows [76,90). Restore `"9"`.

The upright PLAY column stays centered at (32,110) in [27,37) × [79,141).
The playfield and guides stay fixed through both changes.

### Gallery

| Source | Example | What to try |
| --- | --- | --- |
| [`circles`](../examples/circles/main.go) | Hello Graphics | Draw ten rings. Swap `Yellow` for `LightCyan`. |
| [`palette`](../examples/palette/main.go) | Color Palette | Compare the 16 VGA colors. Change `gap` between swatches. |
| [`lines`](../examples/lines/main.go) | Random Lines | Run twice to see a new pattern. Double `count`. |
| [`mandelbrot`](../examples/mandelbrot/main.go) | Mandelbrot | Increase `limit` to see more detail along the fractal boundary. |
| [`bounce`](../examples/bounce/main.go) | Bouncing Ball | Increase `dx` to move faster between the side walls. |
| [`starfield`](../examples/starfield/main.go) | Starfield | Increase `speed` to fly faster through the stars. |
| [`paint`](../examples/paint/main.go) | Paint | Drag with the left button or hold arrows. Space changes color and C clears. Increase `radius` for a wider brush. |
| [`bricks`](../examples/bricks/main.go) | Brick Breaker | Move with ←/→. Space serves or restarts after a miss or win. Increase `paddleWidth` to make catches easier. |
| [`sprites`](../examples/sprites/main.go) | Pixel Sprites | Change a palette color. Add a space to the beginning of every row and compare the shift at 1×, 2×, 4× and 8×. |
| [`drawsprites`](../examples/drawsprites/main.go) | Drawing Sprites | Change the outline color before the first snapshot. Then change the fill color and compare the two rows. |
| [`layers`](../examples/layers/main.go) | [Drawing Layers](#drawing-layers) | Change `LightRed` to `LightBlue` after the snapshot. Which flowers change when you run the program? |
| [`house`](../examples/house/main.go) | Draw a House | Move the peak and round the window corners. |
| [`pie`](../examples/pie/main.go) | Pie Chart | Change the shared angle and compare the yellow slices. |
| [`scoreboard`](../examples/scoreboard/main.go) | [Text Scoreboard](#scale-and-align-text) | Change the heading and grow the first score to four digits. |
| [`roadmap`](../examples/roadmap/main.go) | [Road Map](#line-styles) | Narrow the road and try dots down the center. |
| [`quilt`](../examples/quilt/main.go) | [Patchwork Quilt](#patterned-fills) | Widen the yellow tips or turn the stripes vertical. |
| [`skyline`](../examples/skyline/main.go) | [Skyline](#pen-drawing) | Raise the first roof or widen the gaps. |
| [`dashboard`](../examples/dashboard/main.go) | [Split-Screen Dashboard](#viewports) | Lower one peak or move the other panel. |
| [`confirm`](../examples/confirm/main.go) | [Confirm Quit](#confirm-before-quitting) | Press Esc, cancel with N, then try again with Y. |
| [`coloring`](../examples/coloring/main.go) | [Coloring Book](#coloring-book) | Click to fill. Switch rules with B and patterns with P. Reset with R. |
| [`technical`](../examples/technical/main.go) | [Technical Drawing](#technical-drawing) | Widen the rims or shorten all three centerline marks. |
| [`arcade`](../examples/arcade/main.go) | [Arcade Title Screen](#arcade-title-screen) | Switch the lettering or add digits. |
