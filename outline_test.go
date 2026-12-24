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
