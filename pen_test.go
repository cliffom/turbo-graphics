package graphics_test

import (
	"image"
	"testing"

	graphics "github.com/cliffom/turbo-graphics"
)

func checkPosition(t *testing.T, p *graphics.Pen, x, y int) {
	t.Helper()
	if got := p.Position(); got != image.Pt(x, y) {
		t.Fatalf("position = %v, want (%d,%d)", got, x, y)
	}
}

func TestPenInert(t *testing.T) {
	var missing *graphics.Canvas
	for _, p := range []*graphics.Pen{{}, missing.Pen(graphics.White), new(graphics.Canvas).Pen(graphics.White)} {
		p.MoveTo(1, 2)
		checkPosition(t, p, 0, 0)
		p.LineTo(3, 4)
		checkPosition(t, p, 0, 0)
	}
}

func TestPenSkyline(t *testing.T) {
	compareLines(t, 11, 6, func(c *graphics.Canvas, ink graphics.Color) {
		p := c.Pen(ink)
		checkPosition(t, p, 0, 0)
		p.MoveTo(1, 4)
		checkPosition(t, p, 1, 4)
		p.LineTo(1, 1)
		checkPosition(t, p, 1, 1)
		p.LineTo(4, 1)
		checkPosition(t, p, 4, 1)
		p.LineTo(4, 4)
		checkPosition(t, p, 4, 4)
		p.MoveTo(7, 4)
		checkPosition(t, p, 7, 4)
		p.LineTo(7, 2)
		checkPosition(t, p, 7, 2)
		p.LineTo(9, 2)
		checkPosition(t, p, 9, 2)
		p.LineTo(9, 4)
		checkPosition(t, p, 9, 4)
	}, skylineLines)
}

// Compare the complete image after each operation, including moves.
func penRoute(t *testing.T, w, h int, run func(p *graphics.Pen, check func(x, y int, draw bool))) {
	t.Helper()
	for _, ink := range []graphics.Color{graphics.Black, graphics.Yellow} {
		c, want := canvas(t, w, h), canvas(t, w, h)
		if ink == graphics.Black {
			c.ClearTransparent()
			want.ClearTransparent()
		} else {
			c.Clear(graphics.Blue)
			want.Clear(graphics.Blue)
		}
		p := c.Pen(ink)
		checkPosition(t, p, 0, 0)
		samePixels(t, c, want)
		from := image.Point{}
		run(p, func(x, y int, draw bool) {
			t.Helper()
			checkPosition(t, p, x, y)
			if draw {
				want.Line(from.X, from.Y, x, y, ink)
			}
			samePixels(t, c, want)
			from = image.Pt(x, y)
		})
	}
}

func TestPenAbsolute(t *testing.T) {
	const m = graphics.MaxCoordinate
	penRoute(t, 5, 5, func(p *graphics.Pen, check func(int, int, bool)) {
		p.MoveTo(2, 2)
		check(2, 2, false)
		p.LineTo(7, 2)
		check(7, 2, true)
		p.LineTo(7, 4)
		check(7, 4, true)
		p.LineTo(2, 4)
		check(2, 4, true)
	})
	penRoute(t, 5, 5, func(p *graphics.Pen, check func(int, int, bool)) {
		p.LineTo(3, 0)
		check(3, 0, true)
		p.LineTo(1, 4)
		check(1, 4, true)
		p.MoveTo(3, 2)
		check(3, 2, false)
		p.LineTo(3, 2)
		check(3, 2, true)
		p.LineTo(-3, -1)
		check(-3, -1, true)
		p.MoveTo(-m, -m)
		check(-m, -m, false)
		p.LineTo(m, m)
		check(m, m, true)
	})
	for _, bad := range []image.Point{{m + 1, 0}, {-m - 1, 0}, {0, m + 1}, {0, -m - 1}} {
		penRoute(t, 5, 5, func(p *graphics.Pen, check func(int, int, bool)) {
			p.MoveTo(1, 2)
			check(1, 2, false)
			p.MoveTo(bad.X, bad.Y)
			check(1, 2, false)
			p.LineTo(bad.X, bad.Y)
			check(1, 2, false)
			p.LineTo(4, 3)
			check(4, 3, true)
		})
	}
}
