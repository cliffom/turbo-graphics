package graphics_test

import (
	"image"
	"slices"
	"testing"

	graphics "github.com/cliffom/turbo-graphics"
)

type lineDrawing func(*graphics.Canvas, graphics.Color)

// Exercise both preserved background colors and the alpha of black ink.
func compareLines(t *testing.T, w, h int, draw, reference lineDrawing) {
	t.Helper()
	for _, ink := range []graphics.Color{graphics.Black, graphics.Yellow} {
		got, want := canvas(t, w, h), canvas(t, w, h)
		if ink == graphics.Black {
			got.ClearTransparent()
			want.ClearTransparent()
		} else {
			got.Clear(graphics.Blue)
			want.Clear(graphics.Blue)
		}
		draw(got, ink)
		reference(want, ink)
		samePixels(t, got, want)
	}
}

func marks(points ...image.Point) lineDrawing {
	return func(c *graphics.Canvas, ink graphics.Color) {
		for _, p := range points {
			c.Pixel(p.X, p.Y, ink)
		}
	}
}

func TestLinePixels(t *testing.T) {
	const m = graphics.MaxCoordinate
	for _, tc := range []struct {
		name         string
		path, pixels []image.Point
	}{
		{"shallow", []image.Point{{1, 1}, {5, 3}}, []image.Point{{1, 1}, {2, 2}, {3, 2}, {4, 3}, {5, 3}}},
		{"steep", []image.Point{{3, 0}, {1, 4}}, []image.Point{{3, 0}, {3, 1}, {2, 2}, {2, 3}, {1, 4}}},
		{"point", []image.Point{{3, 2}, {3, 2}}, []image.Point{{3, 2}}},
		{"horizontal", []image.Point{{1, 1}, {3, 1}}, []image.Point{{1, 1}, {2, 1}, {3, 1}}},
		{"vertical", []image.Point{{0, 0}, {0, 2}}, []image.Point{{0, 0}, {0, 1}, {0, 2}}},
		{"diagonal", []image.Point{{-m, -m}, {m, m}}, []image.Point{{0, 0}, {1, 1}, {2, 2}, {3, 3}, {4, 4}}},
		{"clipped", []image.Point{{-3, -1}, {3, 2}}, []image.Point{{0, 1}, {1, 1}, {2, 2}, {3, 2}}},
		{"hidden", []image.Point{{-m, 2}, {-1, 4}}, nil},
		{"bend", []image.Point{{1, 1}, {3, 1}, {3, 1}, {3, 3}}, []image.Point{{1, 1}, {2, 1}, {3, 1}, {3, 2}, {3, 3}}},
		{"invalid", []image.Point{{1, 1}, {3, 1}, {m + 1, 3}}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for range 2 {
				compareLines(t, 7, 5, func(c *graphics.Canvas, ink graphics.Color) { c.Polyline(tc.path, ink) }, marks(tc.pixels...))
				if len(tc.path) == 2 {
					a, b := tc.path[0], tc.path[1]
					compareLines(t, 7, 5, func(c *graphics.Canvas, ink graphics.Color) { c.Line(a.X, a.Y, b.X, b.Y, ink) }, marks(tc.pixels...))
				}
				slices.Reverse(tc.path)
			}
		})
	}
}

func lineCrops(t *testing.T, draw func(*graphics.Canvas, []image.Point, graphics.Color)) {
	t.Helper()
	for _, x := range []int{-5, 4, 13} {
		for _, y := range []int{-5, 4, 13} {
			path := []image.Point{{x, y}, {4, 4}, {x, 8 - y}}
			for range 2 {
				compareLines(t, 9, 9, func(c *graphics.Canvas, ink graphics.Color) { draw(c, path, ink) }, func(c *graphics.Canvas, ink graphics.Color) {
					large := canvas(t, 33, 33)
					large.ClearTransparent()
					shifted := slices.Clone(path)
					for i := range shifted {
						shifted[i] = shifted[i].Add(image.Pt(12, 12))
					}
					draw(large, shifted, ink)
					c.DrawCanvas(-12, -12, large, 1)
				})
				slices.Reverse(path)
			}
		}
	}
}

func TestLineCrops(t *testing.T) {
	lineCrops(t, (*graphics.Canvas).Polyline)
	lineCrops(t, func(c *graphics.Canvas, p []image.Point, ink graphics.Color) {
		c.Line(p[0].X, p[0].Y, p[1].X, p[1].Y, ink)
	})
}

func skylineLines(c *graphics.Canvas, ink graphics.Color) {
	c.Line(1, 4, 1, 1, ink)
	c.Line(1, 1, 4, 1, ink)
	c.Line(4, 1, 4, 4, ink)
	c.Line(7, 4, 7, 2, ink)
	c.Line(7, 2, 9, 2, ink)
	c.Line(9, 2, 9, 4, ink)
}

func TestSkylineLines(t *testing.T) {
	compareLines(t, 11, 6, skylineLines, func(c *graphics.Canvas, ink graphics.Color) {
		for y, row := range []string{
			"...........",
			".####......",
			".#..#..###.",
			".#..#..#.#.",
			".#..#..#.#.",
			"...........",
		} {
			for x, mark := range row {
				if mark == '#' {
					c.Pixel(x, y, ink)
				}
			}
		}
	})
}
