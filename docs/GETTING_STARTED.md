# Your first picture

[Guide](USER_GUIDE.md) · [Examples](EXAMPLES.md) · [Task reference](REFERENCE.md)

Start with the [yellow circle](../README.md#first-drawing).
Run `go run .` in your project after each edit. Press **Esc** to close a normal window.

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

## Loops and functions

Replace the pixel with a row of five circles. The function remembers
which canvas to draw on. The loop chooses the center of each circle.

```go
dot := func(x int) {
    screen.FillCircle(x, 240, 16, graphics.LightCyan)
}
for x := 120; x <= 520; x += 100 {
    dot(x)
}
```

Change the step from 100 to 50. Nine circles now fit. Restore the pixel.

## Shapes and text

Replace the pixel with these calls. The circle forms a boundary that
keeps the fill inside. Move the fill point to (0, 0) to paint the outside. Restore (320, 240).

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

Next → [Draw a roof](DRAWING.md) · [Guide](USER_GUIDE.md)
