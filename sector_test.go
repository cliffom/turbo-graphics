package graphics_test

import (
	"math"
	"testing"

	graphics "github.com/cliffom/turbo-graphics"
)

func TestPieSlice(t *testing.T) {
	for _, tc := range []struct {
		a, b            int
		inside, outside [][2]int
	}{
		{0, 90, [][2]int{{5, 5}, {6, 4}, {9, 5}, {5, 1}}, [][2]int{{4, 4}, {6, 6}, {9, 1}}},
		{0, 1, [][2]int{{5, 5}, {8, 5}}, [][2]int{{8, 4}, {8, 6}}},
		{90, 360, [][2]int{{4, 4}, {4, 6}, {6, 6}}, [][2]int{{6, 4}}},
		{300, 60, [][2]int{{7, 5}, {8, 4}, {8, 6}}, [][2]int{{5, 3}, {4, 5}}},
	} {
		c, want := canvas(t, 11, 11), canvas(t, 11, 11)
		c.PieSlice(5, 5, 4, tc.a, tc.b, graphics.LightCyan)
		want.Sector(5, 5, 4, 4, tc.a, tc.b, graphics.LightCyan)
		samePixels(t, c, want)
		for _, p := range tc.inside {
			pixel(t, c, p[0], p[1], graphics.LightCyan)
		}
		for _, p := range tc.outside {
			pixel(t, c, p[0], p[1], graphics.Black)
		}
	}
}

func TestSectorTurns(t *testing.T) {
	const m = graphics.MaxCoordinate
	for _, g := range [][4]int{
		{5, 5, 4, 4}, {5, 5, 5, 2}, {-2, 5, 7, 4}, {5, 12, 3, 8}, {-m, 5, m, 5},
		{m, m, m, m}, {2, 2, 0, 0}, {3, 4, 0, 3}, {4, 5, 3, 0}, {-9, -9, 2, 1},
	} {
		x, y, rx, ry := g[0], g[1], g[2], g[3]
		full, parts, want := canvas(t, 11, 11), canvas(t, 11, 11), canvas(t, 11, 11)
		full.ClearTransparent()
		parts.ClearTransparent()
		want.ClearTransparent()
		full.Sector(x, y, rx, ry, 360, 0, graphics.Black)
		for a := 0; a < 360; a += 90 {
			parts.Sector(x, y, rx, ry, a, a+90, graphics.Black)
		}
		want.FillEllipse(x, y, rx, ry, graphics.Black)
		samePixels(t, full, want)
		samePixels(t, parts, want)
	}
}

func TestSectorEdges(t *testing.T) {
	c, want := canvas(t, 11, 11), canvas(t, 11, 11)
	c.PieSlice(5, 5, 4, 30, 30, graphics.White)
	c.Sector(5, 5, 4, -1, 0, 90, graphics.White)
	c.PieSlice(0, 0, graphics.MaxCoordinate+1, 0, 360, graphics.White)
	c.PieSlice(math.MaxInt, 0, 2, 0, 90, graphics.White)
	samePixels(t, c, want)
	c.Sector(5, 5, 0, 4, 60, 90, graphics.White)
	want.Line(5, 5, 5, 1, graphics.White)
	c.Sector(5, 5, 4, 0, 180, 190, graphics.White)
	want.Line(1, 5, 5, 5, graphics.White)
	c.PieSlice(8, 8, 0, 22, 23, graphics.White)
	want.Pixel(8, 8, graphics.White)
	samePixels(t, c, want)
	c.Clear(graphics.Red)
	c.Sector(-2, 5, 8, 4, 0, 90, graphics.White)
	pixel(t, c, 0, 5, graphics.White)
	pixel(t, c, 1, 3, graphics.White)
	pixel(t, c, 1, 6, graphics.Red)
	c.Sector(-2, 5, 8, 4, 90, 360, graphics.Blue)
	pixel(t, c, 0, 5, graphics.Blue)
	c.Clear(graphics.Black)
	want.Clear(graphics.Black)
	c.Sector(5, 5, 5, 3, math.MinInt, math.MaxInt, graphics.White)
	want.Sector(5, 5, 5, 3, math.MinInt%360, math.MaxInt%360, graphics.White)
	samePixels(t, c, want)
}
