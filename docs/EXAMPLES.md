# Standalone examples

[Guide](USER_GUIDE.md) · [Task reference](REFERENCE.md) · [Capture instructions](CONTRIBUTING.md#gallery-captures)

## Graphics examples

Pick a picture and open its source. Each of these 23 programs fits in one
`main.go`. The headings match the window titles.

- **Run a release** from any directory with the versioned command in an entry.
- **Edit a released example** after [setup](../README.md#first-drawing). Replace your project's
  `main.go` with one source file and run `go run .` there.
- **In a checkout**, use each short command from the repository root.

Press **Esc** or close the window to exit (confirm with **Y** in Confirm Quit).
For each experiment, save the original file, change the indicated value,
run again and restore your saved copy before moving on.

## Gallery

Start with [pictures](#first-pictures), try [styles](#styles-and-labels),
add [interaction](#motion-and-input) or explore [games](#sprites-and-games).

## First pictures

### Hello Graphics

![Ten concentric yellow rings on black](assets/circles.png)

[Source](../examples/circles/main.go) · [Lesson](GETTING_STARTED.md#loops-and-functions) · `go run ./examples/circles`

Release · `go run github.com/cliffom/turbo-graphics/examples/circles@v0.22.0`

Draw a ring at each radius. Replace `Yellow` with `LightCyan` to recolor all ten.

### Color Palette

![Sixteen labeled VGA swatches in four rows](assets/palette.png)

[Source](../examples/palette/main.go) · [Lesson](GETTING_STARTED.md#draw-on-a-canvas) · `go run ./examples/palette`

Release · `go run github.com/cliffom/turbo-graphics/examples/palette@v0.22.0`

Compare named colors. Increase `gap` from 8 to 12 for more dark navy between swatches.

### Random Lines

![Random colored segments crossing a black canvas](assets/lines.png)

[Source](../examples/lines/main.go) · [Lesson](STYLES.md#line-styles) · `go run ./examples/lines`

Release · `go run github.com/cliffom/turbo-graphics/examples/lines@v0.22.0`

Run twice to see different endpoints. Double `count` from 100 to 200 for a denser web. This is one random run.

### Draw a House

![House with a red triangular roof and rounded window](assets/house.png)

[Source](../examples/house/main.go) · [Lesson](DRAWING.md#paths-and-polygons) · `go run ./examples/house`

Release · `go run github.com/cliffom/turbo-graphics/examples/house@v0.22.0`

Move the second
roof point to (280, 90). Watch the outline follow the fill. Then change
the [window radius](DRAWING.md#rounded-rectangles) to 40. The sides become semicircular.

### Pie Chart

![Circular and elliptical charts with yellow and red slices](assets/pie.png)

[Source](../examples/pie/main.go) · [Lesson](DRAWING.md#filled-slices) · `go run ./examples/pie`

Release · `go run github.com/cliffom/turbo-graphics/examples/pie@v0.22.0`

The yellow slice starts
at the right and ends at the top. Set `angle` to 60. The red slice grows
as the yellow slice shrinks. Compare the white [arcs](DRAWING.md#arcs)
on the circle and oval.

### Mandelbrot

![Dark Mandelbrot set surrounded by colored bands](assets/mandelbrot.png)

[Source](../examples/mandelbrot/main.go) · [Lesson](GETTING_STARTED.md#draw-on-a-canvas) · `go run ./examples/mandelbrot`

Release · `go run github.com/cliffom/turbo-graphics/examples/mandelbrot@v0.22.0`

Color each pixel by its escape time. Raise `limit` from 100 to 200 to reveal more detail along the boundary.

## Styles and labels

### Skyline

![White building outlines separated by gaps](assets/skyline.png)

[Source](../examples/skyline/main.go) · [Lesson](DRAWING.md#pen-drawing) · `go run ./examples/skyline`

Release · `go run github.com/cliffom/turbo-graphics/examples/skyline@v0.22.0`

Try two
[pen drawing](DRAWING.md#pen-drawing) edits. Change the first height from 48 to 72.
Only the first roof rises, from (40,96) at its midpoint to (40,72).
The old midpoint turns back to sky. Restore 48, then change `gap` from
12 to 16. The first building stays put. The second starts at x = 72
instead of 68 and the last ends at x = 296. Look for sky between the
white walls. Restore 12 when you finish.

### Road Map

![Gray road with a dashed center and a yellow dotted trail](assets/roadmap.png)

[Source](../examples/roadmap/main.go) · [Lesson](STYLES.md#line-styles) · `go run ./examples/roadmap`

Release · `go run github.com/cliffom/turbo-graphics/examples/roadmap@v0.22.0`

Change `surface` from width 9 to 5. The edges move inward around the same
white center. Restore 9, then change `center` from `LineDashed` to
`LineDotted`. The yellow walking trail stays in place both times.

### Patchwork Quilt

![Framed patches with diamonds and stripes](assets/quilt.png)

[Source](../examples/quilt/main.go) · [Lesson](STYLES.md#patterned-fills) · `go run ./examples/quilt`

Release · `go run github.com/cliffom/turbo-graphics/examples/quilt@v0.22.0`

Change just the first row of `diamond` from `0b00011000` to `0b00111100`.
Run again. The yellow tips widen at (26,32) and (34,40). The white
frame and the other patches stay put. Restore that row and switch
`stripes` from `FillHorizontal` to `FillVertical`. In the second patch,
(105,32) turns teal and (104,33) turns cyan. What happens to the diamonds? The diamonds stay put.

### Technical Drawing

![White mechanical plate with two circular holes and dashed axes](assets/technical.png)

[Source](../examples/technical/main.go) · [Lesson](STYLES.md#custom-strokes) · `go run ./examples/technical`

Release · `go run github.com/cliffom/turbo-graphics/examples/technical@v0.22.0`

Two pens and a yellow line use the same [custom mask](STYLES.md#custom-strokes).
The pens split each vertical line after 19 steps. Each remembers its
own place. Look for ink at (88,75), a gap at (88,76) and ink at (88,80).

1. Change only `outline` from width 2 to 4. The white frame grows
   through (160,42) and (160,43). Pixels (160,39) and (160,44) stay
   navy. Both holes gain two rings on the inside. Restore width 2.
2. Change only `center` from `0b11110000` to `0b11000000`. The marks at
   (50,90), (88,58) and (232,58) disappear. The marks at (48,90),
   (88,56) and (232,56) stay. The white rims still cross over the axes.
   Restore `0b11110000`.

### Text Scoreboard

![Centered SCORES heading over three right-aligned numbers](assets/scoreboard.png)

[Source](../examples/scoreboard/main.go) · [Lesson](TEXT.md#scale-and-align-text) · `go run ./examples/scoreboard`

Release · `go run github.com/cliffom/turbo-graphics/examples/scoreboard@v0.22.0`

Change "SCORES"
to "TOP SCORES" and run again. Reduce the heading scale from 3 to 2.
Does it stay centered? Replace "9" with "1000". Which edge of the
score stays fixed? The title stays centered and the right edge stays fixed.

### Arcade Title Screen

![Yellow ARCADE title, upright PLAY column and tiny paddle game](assets/arcade.png)

[Source](../examples/arcade/main.go) · [Lesson](TEXT.md#anchor-a-label) · `go run ./examples/arcade`

Release · `go run github.com/cliffom/turbo-graphics/examples/arcade@v0.22.0`

Look for the short guides beside the [anchors](TEXT.md#anchor-a-label).
The ranges below exclude the upper edge.

1. Change `titleFace` from `graphics.Arcade5x7()` to `graphics.BitmapFace{}`.
   The 3× title stays centered at (160,12) along its top. Its cells change
   from [108,213) × [12,33) to [97,223) × [12,51). Restore the arcade face.
2. Change `score` from `"9"` to `"1000"`. The 2× digits grow left from
   [290,300) to [254,300), staying within rows [76,90). Restore `"9"`.

The upright PLAY column stays centered at (32,110) in [27,37) × [79,141).
The playfield and guides stay fixed through both changes.

## Motion and input

### Bouncing Ball

![Yellow ball to the right of center](assets/bounce.png)

[Source](../examples/bounce/main.go) · [Lesson](ANIMATION.md#animate-a-drawing) · `go run ./examples/bounce`

Release · `go run github.com/cliffom/turbo-graphics/examples/bounce@v0.22.0`

Reverse velocity at a wall. Change the first value in `dx, dy` from 3 to 6 to reach the side sooner.

### Starfield

![Scattered stars against dark blue](assets/starfield.png)

[Source](../examples/starfield/main.go) · [Lesson](ANIMATION.md#animate-a-drawing) · `go run ./examples/starfield`

Release · `go run github.com/cliffom/turbo-graphics/examples/starfield@v0.22.0`

Project moving stars onto a plane. Double `speed` from 0.007 to 0.014 to fly faster. Positions vary each run.

### Paint

![Yellow and cyan strokes meeting at a peak](assets/paint.png)

[Source](../examples/paint/main.go) · [Lesson](ANIMATION.md#keyboard-and-mouse) · `go run ./examples/paint`

Release · `go run github.com/cliffom/turbo-graphics/examples/paint@v0.22.0`

Hold arrows or drag with the left button. Space changes ink and C clears. Raise `radius` from 2 to 5 for wider brush dots. Then try [Dashboard](#split-screen-dashboard).

### Coloring Book

![Yellow and blue patches separated by a red stripe](assets/coloring.png)

[Source](../examples/coloring/main.go) · [Lesson](STYLES.md#region-fills) · `go run ./examples/coloring`

Release · `go run github.com/cliffom/turbo-graphics/examples/coloring@v0.22.0`

Each fresh left click paints once. **B** switches the
[region rule](STYLES.md#region-fills), **P** switches between solid and a diagonal
tile, and **R** restores just the art. **Esc** exits.

Click screen pixel (97,88). The art starts at (32,40), so this is local
(65,48). All coordinates below are local. Only the left patch turns
yellow. Press **R**, then **B** and click again. Yellow crosses the red
stripe up to the white frame. Press **R**, then **P** and repeat.
Look for yellow at (64,48), (128,48) and (192,48). The gaps at (65,48),
(128,49) and (192,49) stay blue, red and blue. Try **R**, then **B** to
keep the pattern on the left.

1. Set `openBorder` to `true`. Press **B** and click the same spot. Yellow
   escapes through (64,8) to (0,0). The remaining white and the legend
   stay intact. Restore `false`.
2. Change just the first byte in `rows` from `0x80` to `0xc0`. Press
   **B** and **P** and click again. Now (65,48) turns yellow and (66,48)
   stays blue. The frame stays white. Restore `0x80`.

### Split-Screen Dashboard

![Yellow and cyan traces in separate graph panels](assets/dashboard.png)

[Source](../examples/dashboard/main.go) · [Lesson](IMAGES.md#viewports) · `go run ./examples/dashboard`

Release · `go run github.com/cliffom/turbo-graphics/examples/dashboard@v0.22.0`

One function
draws both graphs using [viewports](IMAGES.md#viewports).

Both traces extend past the plots. Look for the untouched gap and
divider. Change `leftPeak` from 24 to 48 and run again. The yellow peak
drops from (68,68) to (68,92). Restore 24, then change `rightTop` from
44 to 56. The entire right panel moves down 12 pixels, taking the cyan
line at (188,116) to (188,128). The labels and left panel stay fixed.
Restore 44 when you finish.

Try [freezing and stamping a panel](IMAGES.md#freeze-a-tile-and-change-the-original).

### Confirm Quit

![Quit prompt above a paused cyan ball](assets/confirm.png)

[Source](../examples/confirm/main.go) · [Lesson](ANIMATION.md#confirm-before-quitting) · `go run ./examples/confirm`

Release · `go run github.com/cliffom/turbo-graphics/examples/confirm@v0.22.0`

Press Esc then N to resume. Click the close button then Y to quit. Either request accepts either answer. Change `LightCyan` to `Yellow` to recolor the ball in both states.

## Sprites and games

### Tile Editor

[Source](../examples/tileeditor/main.go) · [Lesson](IMAGES.md#save-and-reload-a-tile)

Checkout · `go run ./examples/tileeditor`

Release · `go run github.com/cliffom/turbo-graphics/examples/tileeditor@v0.22.0`

![A blue selection on the live sheet, a pink flower on the frozen stamp and two matching flowers among trees and gems on the board](assets/tileeditor.png)

Left-click the flower at the top left of the sheet. Press **C** to
capture it, then **E** to paint the selection blue. Click two different
squares on the board. Both stamps still show the pink flower. Now press
**C** again and stamp an empty square. This time you get a blue block.
Press **R** to reset the sheet, stamp and board. Right-click the sheet
to paint a single gold pixel. Capture again to use your edit.

Press **S** to save the board, **R** to clear it and **L** to load it.
The save survives a reset. Only the 96×64 artwork is stored. The grid,
labels and preview belong to the editor. **Q** or **Esc** exits. By
default the PNG lives in memory until you quit.

For a file, run `go run ./examples/tileeditor -png garden.png` from a
writable checkout. Choose an unused path. Press **S** once, quit, rerun
the same command and press **L**. Saving refuses
to overwrite an existing file. Choose another name for a new save.
The editor accepts 96×64 PNGs up to 1 MiB with only transparent and
opaque pixels. A failed load keeps the board intact. Check the terminal
for the reason. Keep your own PNGs out of commits.

### Pixel Sprites

![Two rows of green and magenta creatures at four scales](assets/sprites.png)

[Source](../examples/sprites/main.go) · [Lesson](IMAGES.md#pixel-sprites) · `go run ./examples/sprites`

Release · `go run github.com/cliffom/turbo-graphics/examples/sprites@v0.22.0`

Change `LightGreen` to `Yellow` to recolor only the first row. Restore it and prefix every art row with one space. Ink moves right by 1, 2, 4 and 8 pixels.

### Drawing Sprites

![Hollow tiles above solid blue tiles on a checkerboard](assets/drawsprites.png)

[Source](../examples/drawsprites/main.go) · [Lesson](IMAGES.md#drawing-sprites) · `go run ./examples/drawsprites`

Release · `go run github.com/cliffom/turbo-graphics/examples/drawsprites@v0.22.0`

Change the black outline to yellow before the first snapshot. Both rows change. Restore black and replace `LightBlue` with `LightGreen` in the fill. Only the lower row changes.

### Drawing Layers

![A bee above a garden with one yellow flower and three white flowers](assets/layers.png)

[Source](../examples/layers/main.go) · [Lesson](IMAGES.md#drawing-layers) · `go run ./examples/layers`

Release · `go run github.com/cliffom/turbo-graphics/examples/layers@v0.22.0`

Replace `LightRed` with `LightBlue` after the snapshot. The three canvas flowers start blue and change every 90 frames. The frozen flower stays yellow.

### Brick Breaker

![Five bands of bricks above a ball waiting on the paddle](assets/bricks.png)

[Source](../examples/bricks/main.go) · [Lesson](GAMES.md#fixed-rate-animation) · `go run ./examples/bricks`

Release · `go run github.com/cliffom/turbo-graphics/examples/bricks@v0.22.0`

Move with ←/→. Space serves or restarts after a miss or win. Increase `paddleWidth` from 100 to 140 to make catches easier without changing the tick rate.

[Back to the guide](USER_GUIDE.md)
