package graphics_test

import (
	"math"
	"testing"

	graphics "github.com/cliffom/turbo-graphics"
)

func TestArc(t *testing.T) {
	c := canvas(t, 11, 11)
	c.Arc(5, 5, 4, 0, 90, graphics.Yellow)
	pixel(t, c, 9, 5, graphics.Yellow)
	pixel(t, c, 5, 1, graphics.Yellow)
	for _, p := range [][2]int{{5, 5}, {1, 5}, {5, 9}, {7, 5}, {5, 3}, {6, 4}} {
		pixel(t, c, p[0], p[1], graphics.Black)
	}
	for _, angles := range [][2]int{{0, 90}, {90, 180}, {180, 270}, {-90, 0}, {300, 60}, {math.MinInt, math.MaxInt}, {27, 27}, {0, 360}} {
		a, b := angles[0], angles[1]
		got, want := canvas(t, 11, 11), canvas(t, 11, 11)
		got.Arc(5, 5, 4, a, b, graphics.White)
		want.EllipticalArc(5, 5, 4, 4, a%360, b%360, graphics.White)
		if a == 0 && b == 360 {
			want.Circle(5, 5, 4, graphics.White)
		}
		samePixels(t, got, want)
	}
	c.Clear(graphics.Black)
	c.EllipticalArc(5, 5, 4, 2, 300, 60, graphics.White)
	for _, y := range []int{3, 7} {
		pixel(t, c, 7, y, graphics.White)
	}
	pixel(t, c, 9, 5, graphics.White)
	pixel(t, c, 5, 3, graphics.Black)
}

func TestArcTurns(t *testing.T) {
	const m = graphics.MaxCoordinate
	for _, g := range [][4]int{{5, 5, 4, 4}, {5, 5, 5, 2}, {0, 9, 4, 7}, {-m, 5, m, 5}, {2, 2, 0, 0}, {3, 4, 0, 3}, {4, 5, 3, 0}, {-9, -9, 2, 1}} {
		x, y, rx, ry := g[0], g[1], g[2], g[3]
		full, parts, want := canvas(t, 11, 11), canvas(t, 11, 11), canvas(t, 11, 11)
		full.ClearTransparent()
		parts.ClearTransparent()
		want.ClearTransparent()
		full.EllipticalArc(x, y, rx, ry, -13, 707, graphics.Black)
		for a := 0; a < 360; a += 90 {
			parts.EllipticalArc(x, y, rx, ry, a, a+90, graphics.Black)
		}
		want.Ellipse(x, y, rx, ry, graphics.Black)
		samePixels(t, full, want)
		samePixels(t, parts, want)
	}
}

func TestArcLimits(t *testing.T) {
	c, want := canvas(t, 11, 11), canvas(t, 11, 11)
	c.Arc(5, 5, 4, 30, 30, graphics.White)
	c.EllipticalArc(0, 0, -1, 3, 0, 90, graphics.White)
	c.Arc(0, 0, graphics.MaxCoordinate+1, 0, 360, graphics.White)
	c.Arc(math.MinInt, 0, 2, 0, 90, graphics.White)
	samePixels(t, c, want)
	c.EllipticalArc(5, 5, 0, 4, 0, 90, graphics.White)
	want.Line(5, 5, 5, 1, graphics.White)
	c.EllipticalArc(5, 5, 4, 0, 180, 270, graphics.White)
	want.Line(1, 5, 5, 5, graphics.White)
	c.Arc(8, 8, 0, 22, 23, graphics.White)
	want.Pixel(8, 8, graphics.White)
	samePixels(t, c, want)
}

func TestArcQuadrants(t *testing.T) {
	for i, start := range []int{0, 90, 180, -90} {
		c := canvas(t, 11, 11)
		c.Arc(5, 5, 4, start, start+90, graphics.White)
		for j, p := range [][2]int{{8, 2}, {2, 2}, {2, 8}, {8, 8}} {
			want := graphics.Black
			if i == j {
				want = graphics.White
			}
			pixel(t, c, p[0], p[1], want)
		}
	}
	c := canvas(t, 11, 11)
	c.Arc(5, 5, 5, 30, 31, graphics.White)
	pixel(t, c, 9, 2, graphics.White)
}
