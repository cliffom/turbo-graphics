package graphics_test

import (
	"fmt"
	"math"
	"testing"

	graphics "github.com/cliffom/turbo-graphics"
)

// Each diagram repeats in both directions. Keep the expected rows
// independent of how the renderer represents or indexes its tiles.
var fillCases = []struct {
	name  string
	style graphics.FillStyle
	rows  []string
}{
	{"zero", graphics.FillStyle{}, []string{"#"}},
	{"solid", graphics.FillStyle{Pattern: graphics.FillSolid, Rows: [8]byte{1}}, []string{"#"}},
	{"horizontal", graphics.FillStyle{Pattern: graphics.FillHorizontal}, []string{"#", ".", ".", "."}},
	{"vertical", graphics.FillStyle{Pattern: graphics.FillVertical}, []string{"#..."}},
	{"hatch", graphics.FillStyle{Pattern: graphics.FillHatch}, []string{"#...", "...#", "..#.", ".#.."}},
	{"cross", graphics.FillStyle{Pattern: graphics.FillCrossHatch}, []string{"#...", ".#.#", "..#.", ".#.#"}},
	{"checker", graphics.FillStyle{Pattern: graphics.FillCheckerboard, Rows: [8]byte{1}}, []string{"####....", "####....", "####....", "####....", "....####", "....####", "....####", "....####"}},
	{"custom", graphics.FillStyle{Pattern: graphics.FillCustom, Rows: [8]byte{0x80, 0x01}}, []string{"#.......", ".......#", ".", ".", ".", ".", ".", "."}},
	{"blank", graphics.FillStyle{Pattern: graphics.FillCustom}, []string{"."}},
	{"full", graphics.FillStyle{Pattern: graphics.FillCustom, Rows: [8]byte{255, 255, 255, 255, 255, 255, 255, 255}}, []string{"#"}},
	{"unknown", graphics.FillStyle{Pattern: 255, Rows: [8]byte{255}}, []string{"."}},
}

type styledDraw func(*graphics.Canvas, graphics.FillStyle, graphics.Color)

func checkPatterns(t *testing.T, name string, solid solidDraw, styled styledDraw) {
	t.Helper()
	const size = 16
	coverage := fillCoverage(t, size, size, solid)
	for _, tc := range fillCases {
		t.Run(name+"/"+tc.name, func(t *testing.T) {
			for _, ink := range []graphics.Color{graphics.Black, graphics.Yellow} {
				got, want := canvas(t, size, size), canvas(t, size, size)
				if ink == graphics.Black {
					got.ClearTransparent()
					want.ClearTransparent()
				} else {
					got.Clear(graphics.Blue)
					want.Clear(graphics.Blue)
				}
				styled(got, tc.style, ink)
				for y := range size {
					row := tc.rows[y%len(tc.rows)]
					for x := range size {
						if coverage[4*(y*size+x)+3] != 0 && row[x%len(row)] == '#' {
							want.Pixel(x, y, ink)
						}
					}
				}
				samePixels(t, got, want)
			}
		})
	}
}

func TestPatternRectangle(t *testing.T) {
	for _, box := range [][4]int{{0, 0, 15, 15}, {13, 11, -2, -1}, {math.MaxInt, math.MinInt, math.MinInt, math.MaxInt}, {4, 1, 4, 10}, {0, 5, 11, 5}, {8, 8, 8, 8}, {-9, 0, -1, 9}, {math.MaxInt, 0, math.MaxInt, 15}} {
		x, y, u, v := box[0], box[1], box[2], box[3]
		checkPatterns(t, fmt.Sprint(box), func(c *graphics.Canvas, k graphics.Color) { c.FillRectangle(x, y, u, v, k) }, func(c *graphics.Canvas, s graphics.FillStyle, k graphics.Color) {
			c.FillRectangleWithStyle(x, y, u, v, s, k)
		})
	}
	s := graphics.FillStyle{Pattern: graphics.FillCheckerboard}
	split, clipped, want := canvas(t, 12, 8), canvas(t, 12, 8), canvas(t, 12, 8)
	split.FillRectangleWithStyle(0, 0, 4, 7, s, graphics.White)
	split.FillRectangleWithStyle(5, 0, 11, 7, s, graphics.White)
	clipped.FillRectangleWithStyle(-3, 0, 11, 7, s, graphics.White)
	want.FillRectangleWithStyle(0, 0, 11, 7, s, graphics.White)
	samePixels(t, split, want)
	samePixels(t, clipped, want)

	c := canvas(t, 16, 1)
	s = graphics.FillStyle{Pattern: graphics.FillCustom, Rows: [8]byte{0x80}}
	c.FillRectangleWithStyle(0, 0, 7, 0, s, graphics.Yellow)
	s.Rows[0] = 1
	c.FillRectangleWithStyle(8, 0, 15, 0, s, graphics.Yellow)
	expected := canvas(t, 16, 1)
	expected.Pixel(0, 0, graphics.Yellow)
	expected.Pixel(15, 0, graphics.Yellow)
	samePixels(t, c, expected)
}

func BenchmarkPatternRectangle(b *testing.B) {
	for _, tc := range []struct {
		name  string
		style graphics.FillStyle
		left  int
	}{
		{"Solid", graphics.FillStyle{}, 16},
		{"Stripes", graphics.FillStyle{Pattern: graphics.FillHorizontal}, 16},
		{"Checker", graphics.FillStyle{Pattern: graphics.FillCheckerboard}, 16},
		{"Sparse", graphics.FillStyle{Pattern: graphics.FillCustom, Rows: [8]byte{128, 1}}, 16},
		{"Blank", graphics.FillStyle{Pattern: graphics.FillCustom}, 16},
		{"Far", graphics.FillStyle{Pattern: graphics.FillHatch}, math.MinInt},
	} {
		b.Run(tc.name, func(b *testing.B) {
			c := canvas(b, 320, 180)
			for b.Loop() {
				c.FillRectangleWithStyle(tc.left, 24, 79, 87, tc.style, graphics.Yellow)
			}
		})
	}
}
