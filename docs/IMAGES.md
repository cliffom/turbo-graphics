# Sprites, views and layers

[Guide](USER_GUIDE.md) · [Examples](EXAMPLES.md) · [Task reference](REFERENCE.md)

Start with the [first drawing](../README.md#first-drawing). For each static experiment replace the circle and keep the display call unless directed otherwise.
Run `go run .` in your project after each edit. Press **Esc** to close a normal window.

## Pixel sprites

Choose [Pixel Sprites](EXAMPLES.md#pixel-sprites)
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
a mistake in the artwork is a bug in your program. Place the helper below outside `main`. For rows loaded from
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

Choose [Drawing Sprites](EXAMPLES.md#drawing-sprites).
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

### Freeze a tile and change the original

Return to the [first drawing](../README.md#first-drawing). Keep `log`,
add `"image"` to the imports and replace only the circle. These two
views share the root's storage. Even here, where they never overlap,
**DrawCanvas cannot copy between them**.

```go
src, err := screen.View(image.Rect(17, 11, 49, 35))
if err != nil {
    log.Fatal(err)
}
dst, err := screen.View(image.Rect(67, 11, 147, 35))
if err != nil {
    log.Fatal(err)
}
src.ClearTransparent()
src.Line(0, 12, 31, 12, graphics.Yellow)
dst.Clear(graphics.Green)
dst.DrawCanvas(0, 0, src, 1) // Shared storage. Still green.
tile := src.Sprite()
src.Clear(graphics.Blue)
dst.DrawSprite(0, 0, tile, 1)
dst.DrawSprite(48, 0, tile, 1)
```

Run `go run .`. The source turns blue, but the stamp remembers the yellow
stroke. Only the 32×24 local pixels at capture time went into `tile`.
At root y = 23 look for yellow at x = 67…98 and 115…146 inclusive.
The 16 columns between them and the transparent margins above and below
the strokes stay green. Before either stamp the entire destination is green.

Move `tile := src.Sprite()` just after the blue clear. Both stamps now
paint blue boxes. Restore the original order. For a single row, replace the
last stamp with `dst.DrawSpriteRegion(48, 12, tile, image.Rect(0, 12, 32, 13), 1, graphics.FlipNone)`.
It selects the yellow row in unscaled sprite coordinates and gives the same
picture. An invalid selection draws nothing. For an independent byte copy
before clearing, use [ReadPixels](#capture-a-frame) with exactly 3072 bytes.
Transparent black has alpha 0 and opaque black 255. Both look black to
`GetPixel`. Prepare reusable sprites before the animation loop.

See the [checked example and pixel test](../example_tile_test.go).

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

Choose [Drawing Layers](EXAMPLES.md#drawing-layers).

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
- **DrawCanvas skips all shared storage, even disjoint siblings.**
  Use the [snapshot remedy](#freeze-a-tile-and-change-the-original). A copy like `alias := *art`
  still shares its pixels. To copy a picture within the same canvas, use
  `art.DrawSprite(x, y, art.Sprite(), 1)`. Draw from one goroutine.

## Flip a pose and select a frame

In [Animate a drawing](ANIMATION.md#animate-a-drawing), replace the x, y and ink declarations with the following code and replace the entire callback body with the next block.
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

## Edit a Go image

**Checkout only**

Choose the copy that fits the job.

| I want to… | Use | What stays connected? |
|---|---|---|
| Edit a rectangle in place | [View](#viewports) | Both canvases see every change. Even a tiny view keeps the sheet alive. |
| Save a stamp | [View then Sprite](#freeze-a-tile-and-change-the-original) | Only the selected pixels are copied. Capture once and draw many times. |
| Draw part of a frozen sheet | [DrawSpriteRegion](#flip-a-pose-and-select-a-frame) | The sheet stays intact. |
| Edit a Go image | `graphics.NewFromImage(src)` | The new canvas owns a copy. Its (0, 0) is the source bounds' minimum. |
| Pass pixels to a Go encoder | [ReadPixels](#capture-a-frame) | The caller owns the buffer and can reuse it for the next save. |

Run `go test -run '^ExampleNewFromImage$' .` from the checkout root.
In the [example](../image_test.go), a red pixel at (−2, 3) becomes the
first pixel. The canvas paints its right neighbor opaque black. The
exported bytes end in `0 0 0 255`. Remove the `c.Pixel` call and change
the final expected byte to 0 to test a transparent neighbor, then restore both.

Use a valid `image.Image` with each side from 1 through `graphics.MaxDimension`.
A nil image (including a typed nil pointer), invalid dimensions or a partially
transparent pixel returns an error and no canvas. The error for a pixel
gives its coordinates in the source. Remove antialiasing or flatten the
art against a background of your choice before importing it.

| Input from `Color.RGBA()` | Canvas result |
|---|---|
| Alpha 0, even with hidden color | Transparent black |
| Alpha 65535 | Opaque, using the high byte of each channel |
| Alpha 1 through 65534 | Error, even if rounding to eight bits would hide it |

An opaque black pixel stays opaque. Supported eight-bit colors survive a
round trip exactly. For a padded subimage only its own rows are copied.
Budget four bytes per pixel plus fixed bookkeeping for a new canvas or
snapshot. Generic image implementations may also allocate during pixel
access. Import and capture when artwork changes, then reuse the result.

## Save and reload a tile

**Checkout only**

Start with [Freeze a tile](#freeze-a-tile-and-change-the-original).
For a window-free exercise, create a new folder inside your checkout,
save this complete program as `main.go` there and run `go run .` in that
folder. The PNG stays in memory. No picture files are needed.

```go
package main

import (
    "bytes"
    "fmt"
    "image"
    "image/png"
    "log"

    graphics "github.com/cliffom/turbo-graphics"
)

func main() {
    sheet, err := graphics.New(12, 8)
    if err != nil {
        log.Fatal(err)
    }
    tile, err := sheet.View(image.Rect(3, 2, 8, 6))
    if err != nil {
        log.Fatal(err)
    }
    tile.ClearTransparent()
    tile.Pixel(1, 1, graphics.Yellow)

    frame := image.NewRGBA(image.Rectangle{Max: tile.Size()})
    tile.ReadPixels(frame.Pix)
    var saved bytes.Buffer
    if err := png.Encode(&saved, frame); err != nil {
        log.Fatal(err)
    }
    tile.Clear(graphics.Blue)
    src, err := png.Decode(&saved)
    if err != nil {
        log.Fatal(err)
    }
    copyOfTile, err := graphics.NewFromImage(src)
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println(copyOfTile.Size(), copyOfTile.GetPixel(1, 1) == graphics.Yellow)
}
```

Expect `(5,4) true`. The saved pixel stays yellow even after the tile
turns blue. Move the blue clear just before `tile.ReadPixels` and run
again. Expect `(5,4) false`. Move it back and verify the original result.
Try changing the rectangle's right edge from 8 to 13. The view reports
an error because the sheet is only 12 pixels wide. Restore 8 and remove
the exercise folder when done.

Your program chooses the file and owns the stream. For a new file use
`os.OpenFile` with `os.O_CREATE|os.O_EXCL|os.O_WRONLY` to protect existing
work. Check the open, encode and close errors. For a file from someone
else, bound the input bytes first. Use `png.DecodeConfig` on that bounded
data and check both dimensions against your budget and `graphics.MaxDimension`
**before** decoding. Read the same bytes again from the start with a new
`bytes.Reader`. An import check after decoding cannot limit decoder memory.
Keep the previous canvas until decoding, closing the file and importing
have all succeeded. See the [PNG tests](../example_png_test.go).

Try the [Tile Editor](EXAMPLES.md#tile-editor) in a checkout to select a
tile, change the live sheet and save a board of frozen stamps.

Next → [Add fixed updates](GAMES.md) · [Guide](USER_GUIDE.md)
