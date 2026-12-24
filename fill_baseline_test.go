package graphics_test

import (
	"fmt"
	"image"
	"testing"

	graphics "github.com/cliffom/turbo-graphics"
)

type solidDraw func(*graphics.Canvas, graphics.Color)

// Draw black on transparency so even opaque black is distinguishable by alpha.
func fillCoverage(t *testing.T, w, h int, draw solidDraw) []byte {
	c := canvas(t, w, h)
	c.ClearTransparent()
	draw(c, graphics.Black)
	p := make([]byte, w*h*4)
	c.ReadPixels(p)
	return p
}

func TestFillCoverage(t *testing.T) {
	const m = graphics.MaxCoordinate
	for _, tc := range []struct {
		name string
		draw solidDraw
		rows [5]string
	}{
		{"Rectangle", func(c *graphics.Canvas, k graphics.Color) { c.FillRectangle(m, m, -m, -m, k) }, [5]string{"#####", "#####", "#####", "#####", "#####"}},
		{"Circle", func(c *graphics.Canvas, k graphics.Color) { c.FillCircle(2, 2, 2, k) }, [5]string{".###.", "#####", "#####", "#####", ".###."}},
		{"Ellipse", func(c *graphics.Canvas, k graphics.Color) { c.FillEllipse(1, 2, 3, 0, k) }, [5]string{".....", ".....", "#####", ".....", "....."}},
		{"Rounded", func(c *graphics.Canvas, k graphics.Color) { c.FillRoundRectangle(-1, -1, 3, 3, 1, k) }, [5]string{"####.", "####.", "####.", "###..", "....."}},
		{"Polygon", func(c *graphics.Canvas, k graphics.Color) { c.FillPolygon([]image.Point{{0, 0}, {4, 4}, {0, 4}}, k) }, [5]string{"#....", "##...", "###..", "####.", "#####"}},
		{"Pie", func(c *graphics.Canvas, k graphics.Color) { c.PieSlice(2, 2, 2, 0, 90, k) }, [5]string{"..##.", "..###", "..###", ".....", "....."}},
		{"Sector", func(c *graphics.Canvas, k graphics.Color) { c.Sector(1, 1, m+1, 2, 0, 90, k) }, [5]string{".....", ".....", ".....", ".....", "....."}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := fillCoverage(t, 5, 5, tc.draw)
			got, want := canvas(t, 5, 5), canvas(t, 5, 5)
			got.Clear(graphics.Blue)
			want.Clear(graphics.Blue)
			tc.draw(got, graphics.Yellow)
			for y, row := range tc.rows {
				for x, ch := range row {
					var alpha byte
					if ch == '#' {
						alpha = 255
						want.Pixel(x, y, graphics.Yellow)
					}
					i := 4 * (5*y + x)
					if [4]byte(p[i:i+4]) != [4]byte{0, 0, 0, alpha} {
						t.Fatalf("(%d,%d) = %v, want black with alpha %d", x, y, p[i:i+4], alpha)
					}
				}
			}
			samePixels(t, got, want)
		})
	}
}

func BenchmarkFillBaseline(b *testing.B) {
	points := []image.Point{{16, 24}, {79, 24}, {47, 87}}
	for _, tc := range []struct {
		name string
		draw solidDraw
	}{
		{"Rectangle", func(c *graphics.Canvas, k graphics.Color) { c.FillRectangle(16, 24, 79, 87, k) }},
		{"Circle", func(c *graphics.Canvas, k graphics.Color) { c.FillCircle(48, 56, 31, k) }},
		{"Ellipse", func(c *graphics.Canvas, k graphics.Color) { c.FillEllipse(48, 56, 31, 20, k) }},
		{"RoundRectangle", func(c *graphics.Canvas, k graphics.Color) { c.FillRoundRectangle(16, 24, 79, 87, 10, k) }},
		{"Polygon", func(c *graphics.Canvas, k graphics.Color) { c.FillPolygon(points, k) }},
		{"PieSlice", func(c *graphics.Canvas, k graphics.Color) { c.PieSlice(48, 56, 31, 0, 270, k) }},
		{"Sector", func(c *graphics.Canvas, k graphics.Color) { c.Sector(48, 56, 31, 20, 300, 60, k) }},
		{"Clipped", func(c *graphics.Canvas, k graphics.Color) { c.FillEllipse(-28, 56, 31, 20, k) }},
	} {
		b.Run(tc.name, func(b *testing.B) {
			c := canvas(b, 320, 180)
			for b.Loop() {
				tc.draw(c, graphics.Yellow)
			}
		})
	}
}

func BenchmarkSolidSpans(b *testing.B) {
	for _, radius := range []int{4, 31, 32, 100, 128, 512, 1500} {
		b.Run(fmt.Sprint(radius), func(b *testing.B) {
			c := canvas(b, 2*radius+1, 2*radius+1)
			for b.Loop() {
				c.FillCircle(radius, radius, radius, graphics.Yellow)
			}
		})
	}
}
