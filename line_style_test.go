package graphics_test

import (
	"image"
	"math"
	"testing"

	graphics "github.com/cliffom/turbo-graphics"
)

func segment(a, b image.Point, s graphics.LineStyle) lineDrawing {
	return func(c *graphics.Canvas, ink graphics.Color) { c.LineWithStyle(a.X, a.Y, b.X, b.Y, s, ink) }
}

// Enumerate every center on short, unclipped test segments using floating
// point, then paint individual pixels. Ties go toward positive infinity.
func referenceStroke(a, b image.Point, s graphics.LineStyle) lineDrawing {
	return func(c *graphics.Canvas, ink graphics.Color) {
		w := max(s.Width, 1)
		d := b.Sub(a)
		n := max(d.X, -d.X, d.Y, -d.Y)
		for k := 0; k <= n; k++ {
			offset := func(delta int) int { return int(math.Floor(float64(k*delta)/float64(max(n, 1)) + 0.5)) }
			x, y := a.X+offset(d.X), a.Y+offset(d.Y)
			for i := range w {
				for j := range w {
					c.Pixel(x+i-(w-1)/2, y+j-(w-1)/2, ink)
				}
			}
		}
	}
}

func checkSegments(t *testing.T, pattern graphics.LinePattern) {
	t.Helper()
	for _, width := range []int{0, 1, 2, 3, 9} {
		s := graphics.LineStyle{Width: width, Pattern: pattern}
		for _, d := range []image.Point{{0, 0}, {12, 0}, {0, 12}, {12, 6}, {6, 12}, {12, 12}, {12, 5}, {5, 12}} {
			for _, sx := range []int{-1, 1} {
				for _, sy := range []int{-1, 1} {
					a := image.Pt(6, 6)
					b := a.Add(image.Pt(sx*d.X, sy*d.Y))
					for range 2 {
						compareLines(t, 13, 13, segment(a, b, s), referenceStroke(a, b, s))
						if width <= 1 && pattern == graphics.LineSolid {
							compareLines(t, 13, 13, segment(a, b, s), func(c *graphics.Canvas, ink graphics.Color) { c.Line(a.X, a.Y, b.X, b.Y, ink) })
						}
						a, b = b, a
					}
				}
			}
		}
		lineCrops(t, func(c *graphics.Canvas, p []image.Point, ink graphics.Color) { segment(p[0], p[1], s)(c, ink) })
	}
}

func TestLineWithStyle(t *testing.T) {
	checkSegments(t, graphics.LineSolid)
	const m = graphics.MaxCoordinate
	for _, tc := range []struct {
		a, b  image.Point
		width int
		want  image.Rectangle
	}{
		{image.Pt(2, 3), image.Pt(5, 3), 3, image.Rect(1, 2, 7, 5)},
		{image.Pt(2, 2), image.Pt(2, 2), 2, image.Rect(2, 2, 4, 4)},
		{image.Pt(2, -1), image.Pt(5, -1), 3, image.Rect(1, 0, 7, 1)},
		{image.Pt(-m, -m), image.Pt(m, m), graphics.MaxDimension, image.Rect(0, 0, 8, 7)},
		{image.Pt(-5, -5), image.Pt(-2, -2), 3, image.Rectangle{}},
	} {
		compareLines(t, 8, 7, segment(tc.a, tc.b, graphics.LineStyle{Width: tc.width}), func(c *graphics.Canvas, ink graphics.Color) {
			for y := range 7 {
				for x := range 8 {
					if image.Pt(x, y).In(tc.want) {
						c.Pixel(x, y, ink)
					}
				}
			}
		})
	}
}

func TestLineStyleInvalid(t *testing.T) {
	for _, w := range []int{-1, math.MinInt, graphics.MaxDimension + 1, math.MaxInt} {
		compareLines(t, 5, 5, segment(image.Point{}, image.Pt(3, 4), graphics.LineStyle{Width: w}), marks())
	}
	for _, v := range []int{math.MinInt, -graphics.MaxCoordinate - 1, graphics.MaxCoordinate + 1, math.MaxInt} {
		for _, p := range []image.Point{{v, 1}, {1, v}} {
			s := graphics.LineStyle{Width: 3}
			compareLines(t, 5, 5, segment(p, image.Point{}, s), marks())
			compareLines(t, 5, 5, segment(image.Point{}, p, s), marks())
		}
	}
	compareLines(t, 5, 5, segment(image.Point{}, image.Pt(2, 3), graphics.LineStyle{Pattern: 255}), marks())
}
