# Labels and lettering

[Guide](USER_GUIDE.md) · [Examples](EXAMPLES.md) · [Task reference](REFERENCE.md)

Use the [first drawing](../README.md#first-drawing) for the sign and a fresh copy of Arcade for the [anchor exercises](#anchor-a-label).
Run `go run .` in your project after each edit. Press **Esc** to close a normal window.

## Measure a label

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

## Scale and align text

Replace the three lines above with this sign. Use the same label and
scale for measurement and drawing. At 2×, "Go" measures 28×26 pixels.
Each ink pixel becomes a 2×2 square. [Enlarging the window](GAMES.md#pixel-art-windows)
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
same arithmetic with changing numbers. Try the [gallery edits](EXAMPLES.md#graphics-examples).

## Anchor a label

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

## Make a bitmap face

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

## Fit a score

Let your program choose how small the digits can get.
Measure at 1× before dividing. A 50-pixel field allows 3× for "9" and
2× for "1000". Even a narrower field keeps at least 1×, so use a
[view](IMAGES.md#viewports) if you need to clip to the field.

```go
score := "1000"
style := graphics.TextStyle{Face: graphics.Arcade5x7(), Align: graphics.TextCenter}
width := graphics.TextSizeWithStyle(score, style).X
if width > 0 {
    style.Scale = min(3, max(1, 50/width))
    screen.TextWithStyle(80, 8, score, style, graphics.Yellow)
}
```

From the repository root run the [checked examples](../example_test.go) with
`go test -run 'ExampleNewBitmapFace|Example.*Text.*Style' .`.

Next → [Try the scoreboard](EXAMPLES.md#graphics-examples) · [Guide](USER_GUIDE.md)
