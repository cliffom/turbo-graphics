package graphics_test

import (
	"image"
	"math"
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
		p.SetStyle(graphics.LineStyle{Width: 2})
		p.SetInk(graphics.Red)
		checkPosition(t, p, 0, 0)
		p.MoveTo(1, 2)
		checkPosition(t, p, 0, 0)
		p.MoveBy(2, 1)
		checkPosition(t, p, 0, 0)
		p.LineBy(1, 2)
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

func TestPenRelativeSkyline(t *testing.T) {
	for _, mixed := range []bool{false, true} {
		penRoute(t, 11, 6, func(p *graphics.Pen, check func(int, int, bool)) {
			p.MoveBy(1, 4)
			check(1, 4, false)
			p.LineBy(0, -3)
			check(1, 1, true)
			if mixed {
				p.LineTo(4, 1)
			} else {
				p.LineBy(3, 0)
			}
			check(4, 1, true)
			p.LineBy(0, 3)
			check(4, 4, true)
			if mixed {
				p.MoveTo(7, 4)
			} else {
				p.MoveBy(3, 0)
			}
			check(7, 4, false)
			p.LineBy(0, -2)
			check(7, 2, true)
			p.LineBy(2, 0)
			check(9, 2, true)
			p.LineBy(0, 2)
			check(9, 4, true)
		})
	}
}

func TestPenSteps(t *testing.T) {
	const m = graphics.MaxCoordinate
	penRoute(t, 5, 5, func(p *graphics.Pen, check func(int, int, bool)) {
		p.MoveBy(0, 0)
		check(0, 0, false)
		p.LineBy(0, 0)
		check(0, 0, true)
		p.MoveBy(-3, -1)
		check(-3, -1, false)
		p.LineBy(-1, -1)
		check(-4, -2, true)
		p.LineBy(7, 5)
		check(3, 3, true)
	})
	penRoute(t, 5, 5, func(p *graphics.Pen, check func(int, int, bool)) {
		p.MoveBy(-m, 1)
		check(-m, 1, false)
		p.LineBy(2*m, 0)
		check(m, 1, true)
		p.MoveBy(-2*m, m-1)
		check(-m, m, false)
		p.LineBy(2*m, -2*m)
		check(m, -m, true)
		p.MoveBy(0, 2*m)
		check(m, m, false)
	})
}

func TestPenRejectedSteps(t *testing.T) {
	const m = graphics.MaxCoordinate
	for _, bad := range []int{math.MinInt, -m - 3, m - 1, math.MaxInt} {
		for _, delta := range []image.Point{{bad, 1}, {1, bad}} {
			for _, step := range []func(*graphics.Pen, int, int){(*graphics.Pen).MoveBy, (*graphics.Pen).LineBy} {
				penRoute(t, 5, 5, func(p *graphics.Pen, check func(int, int, bool)) {
					p.MoveTo(2, 2)
					check(2, 2, false)
					step(p, delta.X, delta.Y)
					check(2, 2, false)
					p.LineBy(2, 1)
					check(4, 3, true)
				})
			}
		}
	}
}

func TestPenInk(t *testing.T) {
	c, want := canvas(t, 6, 6), canvas(t, 6, 6)
	walls, lights := c.Pen(graphics.White), c.Pen(graphics.Yellow)
	check := func(wx, wy, lx, ly int) {
		t.Helper()
		checkPosition(t, walls, wx, wy)
		checkPosition(t, lights, lx, ly)
		samePixels(t, c, want)
	}
	check(0, 0, 0, 0)
	walls.MoveTo(1, 4)
	check(1, 4, 0, 0)
	walls.LineTo(1, 1)
	want.Line(1, 4, 1, 1, graphics.White)
	check(1, 1, 0, 0)
	lights.MoveTo(2, 3)
	check(1, 1, 2, 3)
	lights.LineTo(3, 3)
	want.Line(2, 3, 3, 3, graphics.Yellow)
	check(1, 1, 3, 3)
	lights.SetInk(graphics.LightCyan)
	check(1, 1, 3, 3)
	walls.LineTo(4, 1)
	want.Line(1, 1, 4, 1, graphics.White)
	check(4, 1, 3, 3)
	lights.LineTo(3, 2)
	want.Line(3, 3, 3, 2, graphics.LightCyan)
	check(4, 1, 3, 2)
	lights.LineTo(3, 1)
	want.Line(3, 2, 3, 1, graphics.LightCyan)
	check(4, 1, 3, 1)
	walls.LineTo(2, 1)
	want.Line(4, 1, 2, 1, graphics.White)
	check(2, 1, 3, 1)
}

func TestPenCanvasCopy(t *testing.T) {
	custom := graphics.RGB(9, 35, 96)
	for _, draw := range []func(*graphics.Canvas){
		func(c *graphics.Canvas) { c.Line(0, 0, 4, 4, graphics.Red) },
		func(c *graphics.Canvas) { c.LineWithStyle(0, 2, 4, 2, graphics.LineStyle{Width: 3}, graphics.Green) },
		func(c *graphics.Canvas) { c.Clear(graphics.Blue) },
		(*graphics.Canvas).ClearTransparent,
	} {
		c, want := canvas(t, 5, 5), canvas(t, 5, 5)
		copyCanvas := *c
		a, b := c.Pen(graphics.Black), copyCanvas.Pen(graphics.Black)
		alias := a
		alias.MoveTo(1, 1)
		checkPosition(t, a, 1, 1)
		checkPosition(t, b, 0, 0)
		b.MoveTo(3, 3)
		alias.SetInk(custom)
		draw(c)
		draw(want)
		checkPosition(t, a, 1, 1)
		checkPosition(t, b, 3, 3)
		a.LineBy(2, 0)
		want.Line(1, 1, 3, 1, custom)
		checkPosition(t, alias, 3, 1)
		samePixels(t, c, want)
		b.LineBy(-2, 0)
		want.Line(3, 3, 1, 3, graphics.Black)
		checkPosition(t, b, 1, 3)
		samePixels(t, c, want)
	}
}

func TestPenSeparateCanvases(t *testing.T) {
	a, b := canvas(t, 4, 4), canvas(t, 4, 4)
	p, q := a.Pen(graphics.White), b.Pen(graphics.White)
	p.SetInk(graphics.Yellow)
	p.LineTo(3, 0)
	q.LineTo(0, 3)
	checkPosition(t, p, 3, 0)
	checkPosition(t, q, 0, 3)
	want := canvas(t, 4, 4)
	want.Line(0, 0, 3, 0, graphics.Yellow)
	samePixels(t, a, want)
	want.Clear(graphics.Black)
	want.Line(0, 0, 0, 3, graphics.White)
	samePixels(t, b, want)
}

func TestPenStylePrefixes(t *testing.T) {
	const m = graphics.MaxCoordinate
	path := []image.Point{{1, 1}, {4, 1}, {4, 6}, {4, 6}, {4, 1}, {-m, 2}, {-m, -m}, {m, -m}, {7, 4}, {1, 1}}
	for _, pattern := range []graphics.LinePattern{graphics.LineSolid, graphics.LineDotted, graphics.LineDashed, graphics.CustomLinePattern(0), graphics.CustomLinePattern(255), graphics.CustomLinePattern(0xb0)} {
		for _, w := range []int{0, 1, 2, 3} {
			s := graphics.LineStyle{Width: w, Pattern: pattern}
			got, want := canvas(t, 10, 8), canvas(t, 10, 8)
			p := got.Pen(graphics.Red)
			p.SetStyle(s)
			p.MoveTo(1, 1)
			for i, q := range path[1:] {
				p.SetStyle(graphics.LineStyle{Pattern: 255})
				p.SetStyle(graphics.LineStyle{Width: -1})
				p.LineBy(1, math.MaxInt)
				p.MoveBy(math.MinInt, 1)
				p.LineTo(m+1, 1)
				p.MoveTo(1, -m-1)
				if i%2 == 0 {
					p.LineTo(q.X, q.Y)
				} else {
					d := q.Sub(path[i])
					p.LineBy(d.X, d.Y)
				}
				checkPosition(t, p, q.X, q.Y)
				want.Clear(graphics.Black)
				want.PolylineWithStyle(path[:i+2], s, graphics.Red)
				samePixels(t, got, want)
			}
		}
	}
}

func TestPenStyleRestart(t *testing.T) {
	for _, action := range []string{"continue", "ink", "move", "step", "reassign"} {
		c, want := canvas(t, 7, 7), canvas(t, 7, 7)
		s := graphics.LineStyle{Pattern: graphics.CustomLinePattern(0xb0)}
		p := c.Pen(graphics.Red)
		p.SetStyle(s)
		p.MoveTo(1, 1)
		p.LineBy(3, 0)
		marks(image.Pt(1, 1), image.Pt(3, 1), image.Pt(4, 1))(want, graphics.Red)
		ink := graphics.Red
		switch action {
		case "ink":
			ink = graphics.Yellow
			p.SetInk(ink)
		case "move":
			p.MoveTo(4, 1)
		case "step":
			p.MoveBy(0, 0)
		case "reassign":
			p.SetStyle(s)
		}
		p.LineTo(4, 6)
		want.Pixel(4, 1, ink)
		if action == "continue" || action == "ink" {
			want.Pixel(4, 6, ink)
		} else {
			want.Pixel(4, 3, ink)
			want.Pixel(4, 4, ink)
		}
		samePixels(t, c, want)
	}
}

func TestPenStyleCopies(t *testing.T) {
	c, want := canvas(t, 10, 10), canvas(t, 10, 10)
	alias := *c
	s := graphics.LineStyle{Pattern: graphics.CustomLinePattern(0xb0)}
	p := alias.Pen(graphics.Red)
	p.SetStyle(s)
	p.LineTo(3, 0)
	q := *p
	r := c.Pen(graphics.White)
	r.SetStyle(s)
	s.Pattern = graphics.LineSolid
	r.MoveTo(0, 9)
	r.LineBy(1, 0)
	q.SetInk(graphics.Green)
	c.ClearTransparent()
	want.ClearTransparent()
	q.LineBy(0, 5)
	r.LineBy(3, 0)
	p.LineTo(8, 0)
	marks(image.Pt(3, 5))(want, graphics.Green)
	marks(image.Pt(2, 9), image.Pt(3, 9))(want, graphics.White)
	marks(image.Pt(3, 0), image.Pt(8, 0))(want, graphics.Red)
	samePixels(t, c, want)
}
