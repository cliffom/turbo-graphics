# Drawing shapes and paths

[Guide](USER_GUIDE.md) · [Examples](EXAMPLES.md) · [Task reference](REFERENCE.md)

Start with the [first drawing](../README.md#first-drawing). Draw a pixel with `screen.Pixel(0, 0, graphics.Yellow)`. The top left lights up. Move it to (639,479) for the opposite corner.
Run `go run .` in your project after each edit. Press **Esc** to close a normal window.

## Paths and polygons

For a wider path or a dashed route, try [line styles](STYLES.md#line-styles).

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

## Pen drawing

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
canvas. Try the [two Skyline edits](EXAMPLES.md#graphics-examples).

## Arcs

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

## Filled slices

Use the same angles to fill from the center to the curve. Try these
side by side in place of the first drawing's circle.

```go
screen.PieSlice(160, 240, 100, 0, 90, graphics.Yellow)
screen.Sector(440, 240, 160, 80, 0, 90, graphics.LightCyan)
```

Both include the two straight edges. The last slice drawn wins on a
shared edge. Equal angles leave even the center alone. A flattened
slice extends to the center.

## Rounded rectangles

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

Next → [Fill a shape](STYLES.md#patterned-fills) · [Guide](USER_GUIDE.md)
