package graphics_test

import (
	"image"
	"math"
	"slices"
	"testing"

	graphics "github.com/cliffom/turbo-graphics"
)

func ghostRectangle(c *graphics.Canvas) {
	c.RectangleWithStyle(0, 0, 21, 21, graphics.LineStyle{Width: 2, Pattern: graphics.CustomLinePattern(0x78)}, ivory)
}

func TestGhost(t *testing.T) {
	checkGhost(t, ghostRectangle)
	a, b := canvas(t, 22, 22), canvas(t, 22, 22)
	a.ClearTransparent()
	b.ClearTransparent()
	ghostLines(a)
	ghostRectangle(b)
	samePixels(t, a, b)
}

func TestPolygonWithStyle(t *testing.T) {
	s := graphics.LineStyle{Pattern: graphics.CustomLinePattern(0x02)}
	// Six steps back to the start. Only the returning sample paints.
	compareLines(t, 5, 5, func(c *graphics.Canvas, ink graphics.Color) {
		c.PolygonWithStyle([]image.Point{{1, 1}, {3, 1}, {3, 3}}, s, ink)
	}, marks(image.Pt(1, 1)))
	for _, path := range [][]image.Point{
		{{1, 1}, {1, 1}, {1, 1}}, {{1, 2}, {7, 5}, {7, 5}, {1, 6}, {6, -1}}, {{0, 0}, {4, 0}, {2, 7}, {0, 0}},
	} {
		for range 2 {
			slices.Reverse(path)
			closed := append(slices.Clone(path), path[0])
			storage := append(slices.Clone(path), image.Pt(99, 99))
			before := slices.Clone(storage)
			for _, style := range []graphics.LineStyle{s, {Width: 2, Pattern: graphics.LineDashed}, {Width: 3, Pattern: graphics.CustomLinePattern(0xb0)}} {
				compareLines(t, 8, 8, func(c *graphics.Canvas, ink graphics.Color) {
					c.PolygonWithStyle(storage[:len(path)], style, ink)
				}, referenceStroke(closed, style))
				if !slices.Equal(storage, before) {
					t.Fatal("changed path storage")
				}
			}
		}
	}
	for _, path := range [][]image.Point{nil, {{1, 1}, {2, 2}}, {{1, 1}, {2, 2}, {math.MaxInt, math.MinInt}}} {
		compareLines(t, 5, 5, func(c *graphics.Canvas, ink graphics.Color) { c.PolygonWithStyle(path, graphics.LineStyle{}, ink) }, marks())
	}
}

func TestRectangleWithStyle(t *testing.T) {
	for _, r := range []image.Rectangle{
		image.Rect(-4, 1, 9, 12), image.Rect(1, 1, 2, 3), image.Rect(3, 2, 3, 2), image.Rect(1, 1, 10, 1), image.Rect(1, 1, 1, 10), image.Rect(-8, -5, -1, -1), image.Rect(math.MinInt, 1, math.MaxInt, 6), image.Rect(1, math.MinInt, 5, math.MaxInt),
	} {
		a, b := r.Min, r.Max
		for _, w := range []int{1, 2, 3, graphics.MaxDimension} {
			for _, pattern := range []graphics.LinePattern{graphics.LineSolid, graphics.LineDotted, graphics.LineDashed, graphics.CustomLinePattern(0), graphics.CustomLinePattern(0x78), graphics.CustomLinePattern(255)} {
				s := graphics.LineStyle{Width: w, Pattern: pattern}
				selected := func(k uint) bool {
					switch pattern {
					case graphics.LineSolid, graphics.CustomLinePattern(255):
						return true
					case graphics.LineDashed:
						return k/uint(4*w)%2 == 0
					case graphics.LineDotted:
						return k%uint(4*w) == 0
					default:
						return pattern == graphics.CustomLinePattern(0x78) && k%8 >= 1 && k%8 <= 4
					}
				}
				compareLines(t, 10, 9, func(c *graphics.Canvas, ink graphics.Color) {
					c.RectangleWithStyle(b.X, b.Y, a.X, a.Y, s, ink)
				}, func(c *graphics.Canvas, ink graphics.Color) {
					for y := max(0, a.Y); y <= min(8, b.Y); y++ {
						for x := max(0, a.X); x <= min(9, b.X); x++ {
							dx, dy := uint(x)-uint(a.X), uint(y)-uint(a.Y)
							horizontal := (a.X != b.X || a == b) && min(dy, uint(b.Y)-uint(y)) < uint(w) && selected(dx)
							vertical := a.Y != b.Y && min(dx, uint(b.X)-uint(x)) < uint(w) && selected(dy)
							if horizontal || vertical {
								c.Pixel(x, y, ink)
							}
						}
					}
				})
			}
		}
	}
}

func styledButton(c *graphics.Canvas) {
	c.CircleWithStyle(5, 5, 3, graphics.LineStyle{Width: 2}, buttonInk)
}

func TestButton(t *testing.T) { checkButton(t, styledButton) }

func TestStrokeCurves(t *testing.T) {
	const m = graphics.MaxCoordinate
	for _, s := range []graphics.LineStyle{{}, {Width: 1}, {Width: 2}, {Width: 3}, {Width: 9}, {Width: graphics.MaxDimension, Pattern: graphics.CustomLinePattern(255)}, {Width: -1}, {Width: graphics.MaxDimension + 1}, {Pattern: graphics.LineDashed}, {Pattern: graphics.LineDotted}, {Pattern: graphics.CustomLinePattern(0x80)}, {Pattern: 255}} {
		n := max(1, s.Width)
		if s.Width < 0 || s.Width > graphics.MaxDimension || s.Pattern != graphics.LineSolid && s.Pattern != graphics.CustomLinePattern(255) {
			n = 0
		}
		for _, tc := range [][6]int{
			{4, 4, 4, 2, 300, 60}, {0, 0, 3, 0, 0, 360}, {6, 5, 0, 3, 90, 180}, {5, 4, 2, 1, math.MinInt, math.MaxInt}, {3, 3, 0, 0, 45, 45}, {3, 2, -1, 2, 0, 90}, {4, 4, math.MaxInt, 0, 0, 90}, {4, 4, m + 1, m, 0, 360}, {-m, 3, m, 2, 270, 90}, {m + 1, 0, 3, 3, 0, 90},
		} {
			x, y, rx, ry, a, b := tc[0], tc[1], tc[2], tc[3], tc[4], tc[5]
			for kind := range 4 {
				compareLines(t, 10, 9, func(c *graphics.Canvas, k graphics.Color) {
					switch kind {
					case 0:
						c.CircleWithStyle(x, y, rx, s, k)
					case 1:
						c.EllipseWithStyle(x, y, rx, ry, s, k)
					case 2:
						c.ArcWithStyle(x, y, rx, a, b, s, k)
					case 3:
						c.EllipticalArcWithStyle(x, y, rx, ry, a, b, s, k)
					}
				}, func(c *graphics.Canvas, k graphics.Color) {
					if rx > m {
						return
					}
					for i := range n {
						switch kind {
						case 0:
							c.Circle(x, y, rx-i, k)
						case 1:
							c.Ellipse(x, y, rx-i, ry-i, k)
						case 2:
							c.Arc(x, y, rx-i, a, b, k)
						case 3:
							c.EllipticalArc(x, y, rx-i, ry-i, a, b, k)
						}
					}
				})
			}
		}
		for _, r := range []int{0, 1, 3, 99, -1, math.MaxInt} {
			compareLines(t, 10, 9, func(c *graphics.Canvas, k graphics.Color) { c.RoundRectangleWithStyle(10, 7, -2, 1, r, s, k) }, func(c *graphics.Canvas, k graphics.Color) {
				if r < 0 || r > m {
					return
				}
				for i := range min(n, 4) {
					c.RoundRectangle(-2+i, 1+i, 10-i, 7-i, max(0, min(3, r)-i), k)
				}
			})
		}
		compareLines(t, 10, 9, func(c *graphics.Canvas, k graphics.Color) {
			c.RoundRectangleWithStyle(math.MaxInt, 3, math.MinInt, 3, 99, s, k)
		}, func(c *graphics.Canvas, k graphics.Color) {
			if n > 0 {
				c.Line(0, 3, 9, 3, k)
			}
		})
	}
}
