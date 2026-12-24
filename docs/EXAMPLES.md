# Standalone examples

[Guide](USER_GUIDE.md) · [Examples](EXAMPLES.md)

After [setup](../README.md#first-drawing), you can also replace your project’s `main.go` with any one source below. Run `go run .` in that project. Press **Esc** to exit (then **Y** in Confirm Quit). Restore the original file after each experiment.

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

In [Draw a House](DRAWING.md#paths-and-polygons), move the second
roof point to (280, 90). Watch the outline follow the fill. Then change
the [window radius](DRAWING.md#rounded-rectangles) to 40.
In [Pie Chart](DRAWING.md#filled-slices), the yellow slice starts
at the right and ends at the top. Set `angle` to 60. The red slice grows
as the yellow slice shrinks. Compare the white [arcs](DRAWING.md#arcs)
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
[pen drawing](DRAWING.md#pen-drawing) edits. Change the first height from 48 to 72.
Only the first roof rises, from (40,96) at its midpoint to (40,72).
The old midpoint turns back to sky. Restore 48, then change `gap` from
12 to 16. The first building stays put. The second starts at x = 72
instead of 68 and the last ends at x = 296. Look for sky between the
white walls. Restore 12 when you finish.

In [Split-Screen Dashboard](../examples/dashboard/main.go), one function
draws both graphs using [viewports](IMAGES.md#viewports).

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
[region rule](STYLES.md#region-fills), **P** switches between solid and a diagonal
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

Two pens and a yellow line use the same [custom mask](STYLES.md#custom-strokes).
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
Look for the short guides beside the [anchors](TEXT.md#anchor-a-label).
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
| [`layers`](../examples/layers/main.go) | [Drawing Layers](IMAGES.md#drawing-layers) | Change `LightRed` to `LightBlue` after the snapshot. Which flowers change when you run the program? |
| [`house`](../examples/house/main.go) | Draw a House | Move the peak and round the window corners. |
| [`pie`](../examples/pie/main.go) | Pie Chart | Change the shared angle and compare the yellow slices. |
| [`scoreboard`](../examples/scoreboard/main.go) | [Text Scoreboard](TEXT.md#scale-and-align-text) | Change the heading and grow the first score to four digits. |
| [`roadmap`](../examples/roadmap/main.go) | [Road Map](STYLES.md#line-styles) | Narrow the road and try dots down the center. |
| [`quilt`](../examples/quilt/main.go) | [Patchwork Quilt](STYLES.md#patterned-fills) | Widen the yellow tips or turn the stripes vertical. |
| [`skyline`](../examples/skyline/main.go) | [Skyline](DRAWING.md#pen-drawing) | Raise the first roof or widen the gaps. |
| [`dashboard`](../examples/dashboard/main.go) | [Split-Screen Dashboard](IMAGES.md#viewports) | Lower one peak or move the other panel. |
| [`confirm`](../examples/confirm/main.go) | [Confirm Quit](ANIMATION.md#confirm-before-quitting) | Press Esc, cancel with N, then try again with Y. |
| [`coloring`](../examples/coloring/main.go) | [Coloring Book](#coloring-book) | Click to fill. Switch rules with B and patterns with P. Reset with R. |
| [`technical`](../examples/technical/main.go) | [Technical Drawing](#technical-drawing) | Widen the rims or shorten all three centerline marks. |
| [`arcade`](../examples/arcade/main.go) | [Arcade Title Screen](#arcade-title-screen) | Switch the lettering or add digits. |

Next → [Choose a lesson](USER_GUIDE.md) · [Guide](USER_GUIDE.md)
