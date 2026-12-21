package graphics_test

import (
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
