package main

import (
	"slices"
	"testing"

	graphics "github.com/cliffom/turbo-graphics"
)

func TestSkyline(t *testing.T) {
	taller := slices.Clone(heights)
	taller[0] = 72
	for _, tc := range []struct {
		name       string
		heights    []int
		gap        int
		left, roof []int
	}{
		{"default", heights, gap, []int{24, 68, 112, 156, 200, 244}, []int{96, 64, 88, 40, 80, 56}},
		{"taller", taller, gap, []int{24, 68, 112, 156, 200, 244}, []int{72, 64, 88, 40, 80, 56}},
		{"wider gaps", heights, 16, []int{24, 72, 120, 168, 216, 264}, []int{96, 64, 88, 40, 80, 56}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := graphics.New(320, 180)
			if err != nil {
				t.Fatal(err)
			}
			drawSkyline(got, tc.heights, tc.gap)
			want, err := graphics.New(320, 180)
			if err != nil {
				t.Fatal(err)
			}
			want.Clear(graphics.RGB(15, 22, 52))
			for i, x := range tc.left {
				top := tc.roof[i]
				want.Line(x, 144, x, top, graphics.White)
				want.Line(x, top, x+32, top, graphics.White)
				want.Line(x+32, top, x+32, 144, graphics.White)
				for y := 132; y > top+4; y -= 12 {
					want.Line(x+6, y, x+11, y, graphics.Yellow)
					want.Line(x+21, y-3, x+26, y-3, graphics.LightCyan)
				}
			}
			a, b := make([]byte, 320*180*4), make([]byte, 320*180*4)
			got.ReadPixels(a)
			want.ReadPixels(b)
			for i, v := range a {
				if v != b[i] {
					j := i / 4 * 4
					t.Fatalf("pixel (%d,%d) = %v, want %v", i/4%320, i/4/320, a[j:j+4], b[j:j+4])
				}
			}
		})
	}
}
