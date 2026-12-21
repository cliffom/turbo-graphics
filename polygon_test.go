package graphics_test

import (
	"fmt"
	"image"
	"slices"
	"testing"

	graphics "github.com/cliffom/turbo-graphics"
)

func samePixels(t *testing.T, got, want *graphics.Canvas) {
	t.Helper()
	size := want.Size()
	a, b := make([]byte, 4*size.X*size.Y), make([]byte, 4*size.X*size.Y)
	got.ReadPixels(a)
	want.ReadPixels(b)
	for i, v := range a {
		if v != b[i] {
			j := i / 4 * 4
			t.Fatalf("pixel (%d,%d) = %v, want %v", i/4%size.X, i/4/size.X, a[j:j+4], b[j:j+4])
		}
	}
}

func TestPaths(t *testing.T) {
	const m = graphics.MaxCoordinate
	roof := []image.Point{{1, 5}, {5, 1}, {9, 5}}
	for _, closed := range []bool{false, true} {
		draw := (*graphics.Canvas).Polyline
		base := graphics.Black
		if closed {
			draw = (*graphics.Canvas).Polygon
			base = graphics.Yellow
		}
		c := canvas(t, 11, 7)
		draw(c, roof, graphics.Yellow)
		pixel(t, c, 5, 1, graphics.Yellow)
		pixel(t, c, 5, 5, base)
		pixel(t, c, 5, 3, graphics.Black)
		for _, points := range [][]image.Point{nil, roof[:1], roof[:2], roof, {{1, 1}, {1, 1}, {6, 4}, {1, 1}}, {{-m, 3}, {m, 3}, {4, -m}, {4, m}}, {{1, 1}, {6, 3}, {2, 5}, {0, -m - 1}}, {{-4, -4}, {-1, -1}, {-2, -3}}} {
			original := slices.Clone(points)
			got, want := canvas(t, 11, 7), canvas(t, 11, 7)
			got.ClearTransparent()
			want.ClearTransparent()
			draw(got, points, graphics.Black)
			if !slices.Equal(original, points) {
				t.Fatal("path modified points")
			}
			if len(points) >= 2 && (!closed || len(points) >= 3) && points[len(points)-1].Y >= -m {
				for i, p := range points {
					if i == 0 && !closed {
						continue
					}
					q := points[(i+len(points)-1)%len(points)]
					want.Line(q.X, q.Y, p.X, p.Y, graphics.Black)
				}
			}
			samePixels(t, got, want)
		}
	}
}

func TestFillPolygon(t *testing.T) {
	const m = graphics.MaxCoordinate
	corner := []image.Point{{1, 1}, {7, 1}, {7, 3}, {3, 3}, {3, 7}, {1, 7}}
	c := canvas(t, 9, 9)
	c.FillPolygon(corner, graphics.Green)
	pixel(t, c, 5, 2, graphics.Green)
	pixel(t, c, 2, 5, graphics.Green)
	pixel(t, c, 3, 3, graphics.Green)
	pixel(t, c, 5, 5, graphics.Black)
	c.Polygon(corner, graphics.White)
	pixel(t, c, 3, 3, graphics.White)
	pixel(t, c, 2, 5, graphics.Green)
	for _, points := range [][]image.Point{corner, {{1, 1}, {7, 1}, {7, 1}, {7, 3}, {3, 3}, {3, 7}, {1, 7}, {1, 1}}} {
		original := slices.Clone(points)
		for range 2 {
			got, want := canvas(t, 9, 9), canvas(t, 9, 9)
			got.FillPolygon(points, graphics.Green)
			want.FillRectangle(1, 1, 7, 3, graphics.Green)
			want.FillRectangle(1, 1, 3, 7, graphics.Green)
			samePixels(t, got, want)
			slices.Reverse(points)
		}
		if !slices.Equal(original, points) {
			t.Fatal("modified vertices")
		}
	}
	for _, r := range []image.Rectangle{image.Rect(1, 2, 7, 6), image.Rect(-m, -m, m, m), image.Rect(-3, 1, 5, 12), image.Rect(-9, -8, -3, -1)} {
		a, b := r.Min, r.Max
		pts := []image.Point{a, {b.X, a.Y}, b, {a.X, b.Y}}
		for range 2 {
			got, want := canvas(t, 9, 9), canvas(t, 9, 9)
			got.ClearTransparent()
			want.ClearTransparent()
			got.FillPolygon(pts, graphics.Black)
			want.FillRectangle(a.X, a.Y, b.X, b.Y, graphics.Black)
			samePixels(t, got, want)
			slices.Reverse(pts)
		}
	}
	for _, pts := range [][]image.Point{nil, corner[:2], {{1, 1}, {3, 1}, {2, 4}, {m + 1, 0}}, {{1, 1}, {4, 3}, {7, 5}}} {
		got, want := canvas(t, 9, 9), canvas(t, 9, 9)
		got.FillPolygon(pts, graphics.White)
		want.Polygon(pts, graphics.White)
		samePixels(t, got, want)
	}
}

func TestPolygonCrossings(t *testing.T) {
	for _, p := range [][]image.Point{
		{{1, 1}, {7, 1}, {4, 4}},
		{{1, 1}, {7, 1}, {1, 7}, {7, 7}},
	} {
		c := canvas(t, 9, 9)
		c.FillPolygon(p, graphics.White)
		pixel(t, c, 4, 2, graphics.White)
		pixel(t, c, 4, 4, graphics.White)
		pixel(t, c, 2, 4, graphics.Black)
		if len(p) == 4 {
			pixel(t, c, 4, 6, graphics.White)
		}
	}
	// Traversing the same loop twice cancels the interior.
	c := canvas(t, 9, 9)
	triangle := []image.Point{{1, 1}, {7, 1}, {4, 7}}
	c.FillPolygon(slices.Concat(triangle, triangle), graphics.White)
	pixel(t, c, 4, 2, graphics.Black)
	pixel(t, c, 4, 1, graphics.White)
}

func TestPatternPolygon(t *testing.T) {
	const m = graphics.MaxCoordinate
	corner := []image.Point{{1, 1}, {7, 1}, {7, 3}, {3, 3}, {3, 7}, {1, 7}}
	for _, points := range [][]image.Point{
		corner, corner[:2], {{1, 1}, {7, 1}, {4, 8}}, {{1, 1}, {7, 1}, {1, 7}, {7, 7}},
		{{0, 0}, {1, 1}, {2, 2}}, {{1, 1}, {7, 1}, {7, 1}, {4, 6}, {1, 1}},
		{{-3, 4}, {6, -2}, {18, 13}}, {{-m, -m}, {m, -m}, {m, m}, {-m, m}}, {{1, 1}, {7, 1}, {4, 8}, {0, m + 1}},
	} {
		original := slices.Clone(points)
		for range 2 {
			checkPatterns(t, fmt.Sprint(points), func(c *graphics.Canvas, k graphics.Color) { c.FillPolygon(points, k) }, func(c *graphics.Canvas, s graphics.FillStyle, k graphics.Color) { c.FillPolygonWithStyle(points, s, k) })
			slices.Reverse(points)
		}
		if !slices.Equal(points, original) {
			t.Fatal("changed vertices")
		}
	}
	for _, tc := range fillCases {
		got, want := canvas(t, 12, 9), canvas(t, 12, 9)
		for _, span := range [][2]int{{0, 4}, {5, 11}} {
			a, b := span[0], span[1]
			got.FillPolygonWithStyle([]image.Point{{a, 0}, {b, 0}, {b, 8}, {a, 8}}, tc.style, graphics.Yellow)
		}
		want.FillRectangleWithStyle(0, 0, 11, 8, tc.style, graphics.Yellow)
		samePixels(t, got, want)
	}
	got, want := canvas(t, 9, 9), canvas(t, 9, 9)
	got.FillPolygonWithStyle(corner, graphics.FillStyle{Pattern: graphics.FillVertical}, graphics.Yellow)
	want.Line(4, 1, 4, 3, graphics.Yellow)
	samePixels(t, got, want)
}

func BenchmarkPatternPolygon(b *testing.B) {
	const m = graphics.MaxCoordinate
	var many []image.Point
	for x := range 128 {
		many = append(many, image.Pt(x, 24+32*(x%2)))
	}
	for _, tc := range []struct {
		name   string
		points []image.Point
	}{
		{"Patch", []image.Point{{16, 24}, {79, 24}, {47, 87}}},
		{"Concave", []image.Point{{16, 24}, {79, 24}, {79, 48}, {48, 48}, {48, 87}, {16, 87}}},
		{"Many", many},
		{"Far", []image.Point{{-m, -m}, {m, -m}, {m, m}, {-m, m}}},
	} {
		b.Run(tc.name, func(b *testing.B) {
			c := canvas(b, 320, 180)
			s := graphics.FillStyle{Pattern: graphics.FillHatch}
			for b.Loop() {
				c.FillPolygonWithStyle(tc.points, s, graphics.Yellow)
			}
		})
	}
}
