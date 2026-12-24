package graphics_test

import (
	"image"
	"testing"

	graphics "github.com/cliffom/turbo-graphics"
)

const (
	ivory     = 0xfff3d4
	buttonInk = 0x8185b8
)

func ghostLines(c *graphics.Canvas) {
	s := graphics.LineStyle{Pattern: graphics.LineDashed}
	for _, e := range []int{0, 1, 20, 21} {
		c.LineWithStyle(1, e, 20, e, s, ivory)
		c.LineWithStyle(e, 1, e, 20, s, ivory)
	}
}

func buttonCircles(c *graphics.Canvas) {
	c.Circle(5, 5, 3, buttonInk)
	c.Circle(5, 5, 2, buttonInk)
}

func checkGhost(t *testing.T, draw func(*graphics.Canvas)) {
	got, want := canvas(t, 22, 22), canvas(t, 22, 22)
	got.ClearTransparent()
	want.ClearTransparent()
	draw(got)
	const dash = ".####....####....####."
	const band = "##..................##"
	count := 0
	for y := range 22 {
		for x := range 22 {
			if band[y] == '#' && dash[x] == '#' || band[x] == '#' && dash[y] == '#' {
				want.Pixel(x, y, ivory)
				count++
			}
		}
	}
	if count != 92 {
		t.Fatal(count)
	}
	samePixels(t, got, want)
}

func checkButton(t *testing.T, draw func(*graphics.Canvas)) {
	for _, transparent := range []bool{false, true} {
		got, want := canvas(t, 11, 11), canvas(t, 11, 11)
		for _, c := range []*graphics.Canvas{got, want} {
			if transparent {
				c.ClearTransparent()
			} else {
				c.Clear(graphics.Blue)
			}
			c.Rectangle(1, 1, 9, 9, graphics.Red)
		}
		draw(got)
		for y, row := range []string{"..###..", ".#####.", "##...##", "##...##", "##...##", ".#####.", "..###.."} {
			for x, v := range row {
				if v == '#' {
					want.Pixel(x+2, y+2, buttonInk)
				}
			}
		}
		samePixels(t, got, want)
	}
}

func TestStrokeBaseline(t *testing.T) {
	checkGhost(t, ghostLines)
	checkButton(t, buttonCircles)
	path := []image.Point{{14, 1}, {4, 1}, {4, 1}, {4, 9}, {-3, 2}}
	for _, pattern := range []graphics.LinePattern{graphics.LineSolid, graphics.LineDashed, graphics.LineDotted} {
		for _, w := range []int{1, 2, 3} {
			s := graphics.LineStyle{Width: w, Pattern: pattern}
			compareLines(t, 12, 8, styledPath(t, path, s), referenceStroke(path, s))
			compareLines(t, 12, 8, segment(path[0], path[1], s), referenceStroke(path[:2], s))
		}
	}
	compareLines(t, 12, 8, func(c *graphics.Canvas, ink graphics.Color) {
		p := c.Pen(ink)
		p.MoveTo(14, 1)
		for _, q := range path[1:] {
			p.LineTo(q.X, q.Y)
		}
	}, referenceStroke(path, graphics.LineStyle{}))
	compareLines(t, 5, 5, func(c *graphics.Canvas, ink graphics.Color) {
		c.Rectangle(0, 1, 0, 2, ink)
		c.Ellipse(3, 2, 1, 0, ink)
		c.RoundRectangle(1, 4, 1, 4, 2, ink)
	}, marks(image.Pt(0, 1), image.Pt(0, 2), image.Pt(2, 2), image.Pt(3, 2), image.Pt(4, 2), image.Pt(1, 4)))
}

func BenchmarkStrokeBaseline(b *testing.B) {
	c := canvas(b, 320, 180)
	s := graphics.LineStyle{Pattern: graphics.LineDashed}
	path := []image.Point{{4, 8}, {80, 8}, {80, 100}, {300, 100}}
	for _, tc := range []struct {
		name string
		draw func()
	}{
		{"Short", func() { c.LineWithStyle(4, 8, 20, 8, s, ivory) }},
		{"Long", func() { c.LineWithStyle(4, 8, 300, 100, s, ivory) }},
		{"Joined", func() { c.PolylineWithStyle(path, s, ivory) }},
		{"Pen", func() {
			p := c.Pen(ivory)
			p.MoveTo(4, 8)
			for _, q := range path[1:] {
				p.LineTo(q.X, q.Y)
			}
		}},
		{"Contours", func() {
			for i := range 9 {
				c.Circle(80, 90, 64-i, ivory)
				c.Ellipse(220, 90, 80-i, 50-i, ivory)
			}
		}},
	} {
		b.Run(tc.name, func(b *testing.B) {
			for b.Loop() {
				tc.draw()
			}
		})
	}
}

func benchmarkGhost(b *testing.B, draw func(*graphics.Canvas)) {
	create := func() *graphics.Sprite {
		c, err := graphics.New(22, 22)
		if err != nil {
			b.Fatal(err)
		}
		c.ClearTransparent()
		draw(c)
		return c.Sprite()
	}
	b.Run("Create", func(b *testing.B) {
		for b.Loop() {
			create()
		}
	})
	b.Run("Cached", func(b *testing.B) {
		tile := create()
		dst := canvas(b, 320, 180)
		for b.Loop() {
			dst.DrawSprite(20, 20, tile, 1)
		}
	})
}

func BenchmarkGhost(b *testing.B) {
	b.Run("Rectangle", func(b *testing.B) { benchmarkGhost(b, ghostRectangle) })
	b.Run("Lines", func(b *testing.B) { benchmarkGhost(b, ghostLines) })
}

func BenchmarkButton(b *testing.B) {
	b.Run("Styled", func(b *testing.B) {
		c := canvas(b, 11, 11)
		for b.Loop() {
			styledButton(c)
		}
	})
	c := canvas(b, 11, 11)
	b.Run("Circles", func(b *testing.B) {
		for b.Loop() {
			buttonCircles(c)
		}
	})
}
