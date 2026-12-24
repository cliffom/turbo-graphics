package graphics_test

import (
	"image"
	"math"
	"slices"
	"testing"

	graphics "github.com/cliffom/turbo-graphics"
)

func segment(a, b image.Point, s graphics.LineStyle) lineDrawing {
	return func(c *graphics.Canvas, ink graphics.Color) { c.LineWithStyle(a.X, a.Y, b.X, b.Y, s, ink) }
}

// Enumerate every center on short, unclipped test segments using floating
// point, then paint individual pixels. Ties go toward positive infinity.
func referenceStroke(path []image.Point, s graphics.LineStyle) lineDrawing {
	return func(c *graphics.Canvas, ink graphics.Color) {
		w := max(s.Width, 1)
		steps := 0
		for i, b := range path[1:] {
			a := path[i]
			d := b.Sub(a)
			n := max(d.X, -d.X, d.Y, -d.Y)
			for k := 0; k <= n; k++ {
				if s.Pattern == graphics.LineDashed && (k+steps)/(4*w)%2 == 1 {
					continue
				}
				if s.Pattern == graphics.LineDotted && (k+steps)%(4*w) != 0 {
					continue
				}
				if s.Pattern > graphics.LineDotted && byte(s.Pattern)<<((k+steps)%8)&128 == 0 {
					continue
				}
				offset := func(delta int) int { return int(math.Floor(float64(k*delta)/float64(max(n, 1)) + 0.5)) }
				x, y := a.X+offset(d.X), a.Y+offset(d.Y)
				for i := range w {
					for j := range w {
						c.Pixel(x+i-(w-1)/2, y+j-(w-1)/2, ink)
					}
				}
			}
			steps += n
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
						compareLines(t, 13, 13, segment(a, b, s), referenceStroke([]image.Point{a, b}, s))
						path := []image.Point{a, b}
						compareLines(t, 13, 13, styledPath(t, path, s), segment(a, b, s))
						if width <= 1 && pattern == graphics.LineSolid {
							compareLines(t, 13, 13, styledPath(t, path, s), func(c *graphics.Canvas, ink graphics.Color) { c.Polyline(path, ink) })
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

func TestLinePatterns(t *testing.T) {
	checkSegments(t, graphics.LineDashed)
	checkSegments(t, graphics.LineDotted)
	const m = graphics.MaxCoordinate
	for _, tc := range []struct {
		start, end int
		pattern    graphics.LinePattern
		row        string
	}{
		{0, 11, graphics.LineDashed, "####....####"},
		{0, 11, graphics.LineDotted, "#...#...#..."},
		{0, 5, graphics.LineDashed, "####.."},
		{5, 0, graphics.LineDashed, "..####"},
		{-3, 8, graphics.LineDashed, "#....####"},
		{-3, 8, graphics.LineDotted, ".#...#..."},
		{-m, 8, graphics.LineDashed, ".####...."},
		{-m, 8, graphics.LineDotted, ".#...#..."},
		{-m, m, graphics.LineDotted, ".#...#..."},
	} {
		draw := segment(image.Pt(tc.start, 0), image.Pt(tc.end, 0), graphics.LineStyle{Pattern: tc.pattern})
		compareLines(t, len(tc.row), 1, draw, func(c *graphics.Canvas, ink graphics.Color) {
			for x, v := range tc.row {
				if v == '#' {
					c.Pixel(x, 0, ink)
				}
			}
		})
	}
	dots := graphics.LineStyle{Width: 2, Pattern: graphics.LineDotted}
	compareLines(t, 18, 2, segment(image.Point{}, image.Pt(17, 0), dots), func(c *graphics.Canvas, ink graphics.Color) {
		for _, x := range []int{0, 8, 16} {
			c.FillRectangle(x, 0, x+1, 1, ink)
		}
	})
}

func styledPath(t *testing.T, p []image.Point, s graphics.LineStyle) lineDrawing {
	return func(c *graphics.Canvas, ink graphics.Color) {
		original := slices.Clone(p)
		c.PolylineWithStyle(p, s, ink)
		if !slices.Equal(original, p) {
			t.Fatal("modified path")
		}
	}
}

func TestPolylineWithStyle(t *testing.T) {
	const m = graphics.MaxCoordinate
	dash := graphics.LineStyle{Pattern: graphics.LineDashed}
	dot := graphics.LineStyle{Pattern: graphics.LineDotted}
	for _, path := range [][]image.Point{{{1, 1}, {4, 1}, {4, 6}}, {{1, 1}, {4, 1}, {4, 1}, {4, 6}}} {
		compareLines(t, 7, 7, styledPath(t, path, dash), marks(image.Pt(1, 1), image.Pt(2, 1), image.Pt(3, 1), image.Pt(4, 1), image.Pt(4, 6)))
		compareLines(t, 7, 7, styledPath(t, path, dot), marks(image.Pt(1, 1), image.Pt(4, 2), image.Pt(4, 6)))
	}
	compareLines(t, 9, 3, styledPath(t, []image.Point{{-m, -1}, {-m, 1}, {8, 1}}, dot), marks(image.Pt(3, 1), image.Pt(7, 1)))
	for _, s := range []graphics.LineStyle{{}, dash, dot, {Width: 2, Pattern: graphics.LineDotted}, {Width: 3, Pattern: graphics.LineDashed}, {Width: 3}} {
		lineCrops(t, func(c *graphics.Canvas, p []image.Point, ink graphics.Color) { c.PolylineWithStyle(p, s, ink) })
		for _, p := range [][]image.Point{
			{{3, 3}, {3, 3}, {3, 3}}, {{0, 0}, {4, 0}, {4, 0}, {10, 0}}, {{1, 1}, {9, 1}, {2, 1}},
			{{2, 2}, {10, 5}, {2, 6}, {2, 2}}, {{1, 1}, {-4, 2}, {-3, 9}, {9, 5}},
		} {
			compareLines(t, 11, 11, styledPath(t, p, s), referenceStroke(p, s))
		}
	}
	for _, p := range [][]image.Point{nil, {{1, 1}}, {{1, 1}, {5, 5}, {m + 1, 0}}, {{1, 1}, {5, 5}, {0, math.MinInt}}} {
		compareLines(t, 7, 7, styledPath(t, p, dot), marks())
	}
	for _, s := range []graphics.LineStyle{{Width: -1}, {Width: graphics.MaxDimension + 1}, {Pattern: 255}} {
		compareLines(t, 7, 7, styledPath(t, []image.Point{{1, 1}, {5, 5}}, s), marks())
	}
	compareLines(t, 6, 3, func(c *graphics.Canvas, ink graphics.Color) {
		for y := range 2 {
			c.PolylineWithStyle([]image.Point{{0, y}, {5, y}}, dot, ink)
		}
		c.Line(0, 2, 5, 2, ink)
	}, func(c *graphics.Canvas, ink graphics.Color) {
		for y := range 2 {
			c.Pixel(0, y, ink)
			c.Pixel(4, y, ink)
		}
		c.FillRectangle(0, 2, 5, 2, ink)
	})
}

func TestCustomLine(t *testing.T) {
	for _, tc := range []struct {
		mask  byte
		width int
		row   string
	}{
		{0xb0, 1, "#.##....#.##...."}, {0x80, 2, "##......##......"},
	} {
		s := graphics.LineStyle{Width: tc.width, Pattern: graphics.CustomLinePattern(tc.mask)}
		compareLines(t, 16, 2, segment(image.Point{}, image.Pt(15, 0), s), func(c *graphics.Canvas, ink graphics.Color) {
			for x, v := range tc.row {
				if v == '#' {
					for y := range tc.width {
						c.Pixel(x, y, ink)
					}
				}
			}
		})
	}
	checkSegments(t, graphics.CustomLinePattern(0xb0))
	path := []image.Point{{11, 3}, {2, -1}, {2, -1}, {0, 7}, {7, 2}}
	for i := range 256 {
		for _, w := range []int{0, 1, 2, 3, 9} {
			s := graphics.LineStyle{Width: w, Pattern: graphics.CustomLinePattern(byte(i))}
			compareLines(t, 8, 7, styledPath(t, path, s), referenceStroke(path, s))
		}
	}
	c := canvas(t, 8, 1)
	p := c.Pen(graphics.White)
	for i := 3; i <= 65535; i++ {
		if i >= 256 && i <= 511 {
			continue
		}
		invalid := graphics.LineStyle{Pattern: graphics.LinePattern(i)}
		c.LineWithStyle(0, 0, 7, 0, invalid, graphics.White)
		for x := range 8 {
			if c.GetPixel(x, 0) != graphics.Black {
				t.Fatalf("drew invalid pattern %d", i)
			}
		}
		p.SetStyle(invalid)
		p.LineTo(0, 0)
		if c.GetPixel(0, 0) != graphics.White {
			t.Fatalf("accepted invalid pen pattern %d", i)
		}
		c.Clear(graphics.Black)
	}
	const m = graphics.MaxCoordinate
	s := graphics.LineStyle{Pattern: graphics.CustomLinePattern(0x80)}
	// Travel m + 1 steps before entering the picture.
	compareLines(t, 9, 1, styledPath(t, []image.Point{{-m, -1}, {-m, 0}, {8, 0}}, s), marks(image.Pt(0, 0), image.Pt(8, 0)))
	for _, x := range []int{math.MinInt, math.MaxInt} {
		compareLines(t, 8, 7, styledPath(t, append(path, image.Pt(x, 0)), s), marks())
	}
	s.Width = graphics.MaxDimension
	compareLines(t, 8, 7, segment(image.Point{}, image.Point{}, s), func(c *graphics.Canvas, ink graphics.Color) { c.Clear(ink) })
}

func TestStrokeDottedClip(t *testing.T) {
	for _, w := range []int{1, 2, 3, 9} {
		s := graphics.LineStyle{Width: w, Pattern: graphics.LineDotted}
		for i := range 4 * w {
			path := []image.Point{{35 + i, 1}, {35, 1}, {-20, 8}, {7, -2}, {7, 18}}
			compareLines(t, 16, 12, styledPath(t, path, s), referenceStroke(path, s))
		}
	}
}

func TestCustomLineFull(t *testing.T) {
	const m = graphics.MaxCoordinate
	for _, path := range [][]image.Point{
		{{-m, 2}, {m, 2}}, {{4, m}, {4, -m}}, {{2, 3}, {2, 3}, {10, 3}, {10, 15}},
	} {
		for _, w := range []int{0, 1, 2, 9, graphics.MaxDimension} {
			full := graphics.LineStyle{Width: w, Pattern: graphics.CustomLinePattern(255)}
			compareLines(t, 17, 13, styledPath(t, path, full), styledPath(t, path, graphics.LineStyle{Width: w}))
		}
	}
}

func BenchmarkFullLine(b *testing.B) {
	c := canvas(b, 320, 180)
	for _, tc := range []struct {
		name    string
		pattern graphics.LinePattern
	}{
		{"Solid", graphics.LineSolid}, {"Full", graphics.CustomLinePattern(255)},
	} {
		b.Run(tc.name, func(b *testing.B) {
			s := graphics.LineStyle{Width: 64, Pattern: tc.pattern}
			for b.Loop() {
				c.LineWithStyle(0, 90, 319, 90, s, graphics.White)
			}
		})
	}
}
