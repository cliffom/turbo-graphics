package graphics_test

import (
	"fmt"
	"image"
	"math"
	"testing"

	graphics "github.com/cliffom/turbo-graphics"
)

func TestRounded(t *testing.T) {
	for _, fill := range []bool{false, true} {
		draw, box, circle := (*graphics.Canvas).RoundRectangle, (*graphics.Canvas).Rectangle, (*graphics.Canvas).Circle
		center := graphics.Black
		if fill {
			draw, box, circle = (*graphics.Canvas).FillRoundRectangle, (*graphics.Canvas).FillRectangle, (*graphics.Canvas).FillCircle
			center = graphics.White
		}
		c := canvas(t, 11, 9)
		draw(c, 1, 1, 9, 7, 2, graphics.White)
		pixel(t, c, 1, 1, graphics.Black)
		pixel(t, c, 3, 1, graphics.White)
		pixel(t, c, 1, 3, graphics.White)
		pixel(t, c, 5, 4, center)
		for _, r := range []int{4, graphics.MaxCoordinate} {
			got, want := canvas(t, 11, 11), canvas(t, 11, 11)
			got.ClearTransparent()
			want.ClearTransparent()
			draw(got, 9, 9, 1, 1, r, graphics.Black)
			circle(want, 5, 5, 4, graphics.Black)
			samePixels(t, got, want)
		}
		for _, b := range [][4]int{
			{1, 1, 9, 7}, {2, 1, 2, 8}, {3, 4, 8, 4}, {1, 1, 1, 1},
			{math.MinInt, math.MaxInt, math.MaxInt, math.MinInt}, {-20, -20, -2, -2},
		} {
			x, y, u, v := b[0], b[1], b[2], b[3]
			got, want := canvas(t, 11, 9), canvas(t, 11, 9)
			draw(got, x, y, u, v, -1, graphics.White)
			draw(got, x, y, u, v, graphics.MaxCoordinate+1, graphics.White)
			samePixels(t, got, want)
			box(want, x, y, u, v, graphics.White)
			draw(got, x, y, u, v, 0, graphics.White)
			samePixels(t, got, want)
			if x == u || y == v || x < 0 {
				got.Clear(graphics.Black)
				draw(got, x, y, u, v, graphics.MaxCoordinate, graphics.White)
				samePixels(t, got, want)
			}
		}
	}
}

func TestRoundedJoins(t *testing.T) {
	for _, s := range []image.Point{{12, 6}, {6, 12}, {11, 7}, {7, 11}} {
		x, y := s.X-1, s.Y-1
		r := min(x, y) / 2
		outline, solid := canvas(t, 12, 12), canvas(t, 12, 12)
		outline.RoundRectangle(x, 0, 0, y, 100, graphics.White)
		solid.FillRoundRectangle(0, y, x, 0, r, graphics.White)
		for i := r; i <= x-r; i++ {
			pixel(t, outline, i, 0, graphics.White)
			pixel(t, outline, i, y, graphics.White)
		}
		for j := r; j <= y-r; j++ {
			pixel(t, outline, 0, j, graphics.White)
			pixel(t, outline, x, j, graphics.White)
		}
		want := canvas(t, 12, 12)
		for _, p := range []image.Point{{r, r}, {x - r, r}, {r, y - r}, {x - r, y - r}} {
			want.FillCircle(p.X, p.Y, r, graphics.White)
		}
		want.FillRectangle(r, 0, x-r, y, graphics.White)
		want.FillRectangle(0, r, x, y-r, graphics.White)
		samePixels(t, solid, want)
		outline.FloodFill(x/2, y/2, graphics.White)
		samePixels(t, outline, want)
	}
}

func TestShapeCrops(t *testing.T) {
	for _, offset := range []image.Point{{0, 5}, {10, 5}, {5, 0}, {5, 10}, {6, 7}} {
		for _, draw := range []func(*graphics.Canvas, int, int){
			func(c *graphics.Canvas, x, y int) { c.RoundRectangle(x, y, x+14, y+12, 5, graphics.White) },
			func(c *graphics.Canvas, x, y int) { c.FillRoundRectangle(x, y, x+14, y+12, 5, graphics.White) },
			func(c *graphics.Canvas, x, y int) { c.EllipticalArc(x+7, y+6, 7, 6, 215, 150, graphics.White) },
			func(c *graphics.Canvas, x, y int) { c.Sector(x+7, y+6, 7, 6, 215, 150, graphics.White) },
			func(c *graphics.Canvas, x, y int) {
				c.FillPolygon([]image.Point{{x, y}, {x + 14, y + 4}, {x + 3, y + 12}}, graphics.White)
			},
		} {
			large, small, want := canvas(t, 21, 21), canvas(t, 11, 11), canvas(t, 11, 11)
			draw(large, 3, 3)
			draw(small, 3-offset.X, 3-offset.Y)
			want.DrawCanvas(-offset.X, -offset.Y, large, 1)
			samePixels(t, small, want)
		}
	}
}

func TestPatternRounded(t *testing.T) {
	const m = graphics.MaxCoordinate
	for _, box := range [][5]int{
		{1, 1, 9, 7, 2}, {12, 6, 1, 1, 8}, {1, 12, 7, 0, 3}, {0, 1, 11, 7, 3}, {1, 1, 9, 9, 4},
		{1, 3, 7, 3, 5}, {4, 4, 4, 12, 8}, {8, 8, 8, 8, 2}, {-2, -1, 8, 10, 5}, {13, 14, 20, 22, 3},
		{math.MinInt, math.MaxInt, math.MaxInt, math.MinInt, m}, {-20, -20, -4, -2, 8}, {1, 1, 9, 9, -1}, {1, 1, 9, 9, m + 1},
	} {
		x, y, u, v, r := box[0], box[1], box[2], box[3], box[4]
		checkPatterns(t, fmt.Sprint(box), func(c *graphics.Canvas, k graphics.Color) { c.FillRoundRectangle(x, y, u, v, r, k) }, func(c *graphics.Canvas, s graphics.FillStyle, k graphics.Color) {
			c.FillRoundRectangleWithStyle(x, y, u, v, r, s, k)
		})
	}
	for _, tc := range fillCases {
		for _, r := range []int{0, 4, m} {
			got, want := canvas(t, 11, 11), canvas(t, 11, 11)
			got.FillRoundRectangleWithStyle(1, 1, 9, 9, r, tc.style, graphics.White)
			if r == 0 {
				want.FillRectangleWithStyle(1, 1, 9, 9, tc.style, graphics.White)
			} else {
				want.FillCircleWithStyle(5, 5, 4, tc.style, graphics.White)
			}
			samePixels(t, got, want)
		}
	}
	c := canvas(t, 11, 9)
	c.FillRoundRectangleWithStyle(1, 1, 9, 7, 2, graphics.FillStyle{Pattern: graphics.FillCheckerboard}, graphics.Yellow)
	pixel(t, c, 1, 1, graphics.Black)
	pixel(t, c, 3, 1, graphics.Yellow)
	pixel(t, c, 1, 3, graphics.Yellow)
	pixel(t, c, 5, 1, graphics.Black)
	c.RoundRectangle(1, 1, 9, 7, 2, graphics.White)
	pixel(t, c, 5, 1, graphics.White)
}

func BenchmarkPatternRoundRectangle(b *testing.B) {
	for _, tc := range []struct {
		name    string
		left, r int
	}{
		{"Patch", 16, 10}, {"Maximum", 16, graphics.MaxCoordinate}, {"Clipped", math.MinInt, 32},
	} {
		b.Run(tc.name, func(b *testing.B) {
			c := canvas(b, 320, 180)
			s := graphics.FillStyle{Pattern: graphics.FillCheckerboard}
			for b.Loop() {
				c.FillRoundRectangleWithStyle(tc.left, 24, 79, 87, tc.r, s, graphics.Yellow)
			}
		})
	}
}
