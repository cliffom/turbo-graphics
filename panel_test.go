package graphics_test

import (
	"bytes"
	"image"
	"testing"

	graphics "github.com/cliffom/turbo-graphics"
)

func packed(c *graphics.Canvas) []byte {
	size := c.Size()
	buf := make([]byte, 4*size.X*size.Y)
	c.ReadPixels(buf)
	return buf
}

// Replace rows directly, including transparent pixels that DrawCanvas skips.
func replacePanel(dst []byte, width int, at image.Point, panel *graphics.Canvas) {
	src := packed(panel)
	row := 4 * panel.Size().X
	for y := range panel.Size().Y {
		i := 4 * ((at.Y+y)*width + at.X)
		copy(dst[i:i+row], src[y*row:(y+1)*row])
	}
}

func guarded(t testing.TB, w, h int) *graphics.Canvas {
	c := canvas(t, w, h)
	c.ClearTransparent()
	for y := range h {
		for x := range w {
			switch (x + 2*y) % 5 {
			case 0:
				c.Pixel(x, y, graphics.Black)
			case 1: // Transparent.
			default:
				c.Pixel(x, y, graphics.RGB(byte(x+1), byte(y+1), 113))
			}
		}
	}
	return c
}

func drawPanel(c *graphics.Canvas) {
	c.Clear(graphics.Blue)
	c.Line(-2, 2, 8, 2, graphics.Yellow)
}

func TestPanelBaseline(t *testing.T) {
	parent := guarded(t, 9, 7)
	want := packed(parent)
	panel := canvas(t, 5, 4)
	drawPanel(panel)
	parent.DrawCanvas(2, 1, panel, 1)
	for y, row := range []string{
		".........",
		"..BBBBB..",
		"..BBBBB..",
		"..YYYYY..",
		"..BBBBB..",
		".........",
		".........",
	} {
		for x, ch := range row {
			i := 4 * (9*y + x)
			switch ch {
			case 'B':
				copy(want[i:], []byte{0, 0, 170, 255})
			case 'Y':
				copy(want[i:], []byte{255, 255, 85, 255})
			}
		}
	}
	if got := packed(parent); !bytes.Equal(got, want) {
		t.Fatalf("parent = %x, want %x", got, want)
	}

	panel.ClearTransparent()
	panel.Pixel(0, 0, graphics.Black)
	replacePanel(want, 9, image.Pt(2, 1), panel)
	parent.DrawCanvas(2, 1, panel, 1)
	// The black corner copies, but a hole leaves blue behind.
	if !bytes.Equal(want[44:52], []byte{0, 0, 0, 255, 0, 0, 0, 0}) || !bytes.Equal(packed(parent)[44:52], []byte{0, 0, 0, 255, 0, 0, 170, 255}) {
		t.Fatal("unexpected black or transparent pixel")
	}
}

func tracePanel(panel *graphics.Canvas) {
	panel.Clear(graphics.Blue)
	panel.Polyline([]image.Point{{-12, 72}, {32, 72}, {56, 24}, {80, 72}, {160, 72}}, graphics.Yellow)
}

func BenchmarkPanelLayer(b *testing.B) {
	screen, panel := canvas(b, 320, 180), canvas(b, 136, 104)
	for b.Loop() {
		tracePanel(panel)
		screen.DrawCanvas(12, 44, panel, 1)
	}
}
