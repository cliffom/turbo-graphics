package graphics_test

import (
	"image"
	"math"
	"strings"
	"testing"

	graphics "github.com/cliffom/turbo-graphics"
)

var invalidStyles = []graphics.TextStyle{{Scale: -1}, {Scale: math.MinInt}, {Align: 3}, {VAlign: 255}, {Direction: 2}, {Scale: math.MaxInt}}

func TestTextSizeWithStyle(t *testing.T) {
	custom := bitmap(t, 5, 7, 3, gotrisRows)
	for _, tc := range []struct {
		face            graphics.BitmapFace
		line            string
		s, w, h, vw, vh int
	}{
		{graphics.BitmapFace{}, "Go", 2, 28, 26, 14, 52},
		{graphics.BitmapFace{}, " \xff\xfe界\n ", 0, 42, 13, 7, 78},
		{graphics.Arcade5x7(), "AB", 2, 22, 14, 10, 30},
		{graphics.Arcade5x7(), " A ", 1, 17, 7, 5, 23},
		{custom, "AB", 1, 13, 7, 5, 17},
		{custom, "?", 0, 5, 7, 5, 7},
		{custom, "", 1, 0, 0, 0, 0},
		{custom, strings.Repeat("A", 1000), 1, 7997, 7, 5, 9997},
	} {
		for a := graphics.TextLeft; a <= graphics.TextRight; a++ {
			for v := graphics.TextTop; v <= graphics.TextBottom; v++ {
				for dir, want := range []image.Point{{tc.w, tc.h}, {tc.vw, tc.vh}} {
					style := graphics.TextStyle{Face: tc.face, Scale: tc.s, Align: a, VAlign: v, Direction: graphics.TextDirection(dir)}
					if got := graphics.TextSizeWithStyle(tc.line, style); got != want {
						t.Fatalf("%+v got %v want %v", style, got, want)
					}
				}
			}
		}
		if n := testing.AllocsPerRun(100, func() { graphics.TextSizeWithStyle(tc.line, graphics.TextStyle{Face: tc.face}) }); n != 0 {
			t.Fatal(n)
		}
	}
	for s := 1; s <= 4; s++ {
		const line = "A界\t\xff "
		if graphics.TextSizeWithStyle(line, graphics.TextStyle{Scale: s}) != graphics.TextSize(line, s) {
			t.Fatal(s)
		}
	}
	for _, style := range invalidStyles {
		if graphics.TextSizeWithStyle("A", style) != (image.Point{}) {
			t.Fatal(style)
		}
	}
}

func TestTextStyleLimits(t *testing.T) {
	dot := bitmap(t, 1, 1, 1, map[rune][]byte{'X': {1}})
	for _, dir := range []graphics.TextDirection{graphics.TextHorizontal, graphics.TextVertical} {
		for _, line := range []string{"X", "XX"} {
			extent := 2*len(line) - 1
			scale := math.MaxInt / extent
			style := graphics.TextStyle{Face: dot, Scale: scale, Direction: dir}
			want := image.Pt(scale*extent, scale)
			if dir == graphics.TextVertical {
				want.X, want.Y = want.Y, want.X
			}
			if got := graphics.TextSizeWithStyle(line, style); got != want {
				t.Fatalf("got %v want %v", got, want)
			}
			if extent > 1 {
				style.Scale++
				if graphics.TextSizeWithStyle(line, style) != (image.Point{}) {
					t.Fatal("overflow")
				}
			}
		}
	}
}
