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

func TestTextWithStyleAnchors(t *testing.T) {
	for _, tc := range []struct {
		face graphics.BitmapFace
		w, g int
		a, b []byte
		line string
	}{
		{graphics.BitmapFace{}, 7, 0, []byte{0, 0, 8, 8, 8, 8, 8, 8, 8, 0, 8, 0, 0}, []byte{0, 0, 28, 54, 42, 58, 54, 54, 62, 54, 28, 0, 0}, " !界 "},
		{graphics.Arcade5x7(), 5, 1, []byte{14, 25, 25, 31, 25, 25, 25}, []byte{30, 3, 3, 6, 4, 0, 4}, " A界 "},
		{bitmap(t, 3, 3, 0, map[rune][]byte{'A': {5, 4, 1}, 'B': {1, 0, 5}}), 3, 0, []byte{5, 4, 1}, []byte{1, 0, 5}, " AB "},
		{bitmap(t, 3, 3, 2, map[rune][]byte{'A': {5, 4, 1}, 'B': {1, 0, 5}}), 3, 2, []byte{5, 4, 1}, []byte{1, 0, 5}, " AB "},
	} {
		for _, s := range []int{1, 2} {
			for _, dir := range []graphics.TextDirection{graphics.TextHorizontal, graphics.TextVertical} {
				w, h := tc.w*s, len(tc.a)*s
				dx, dy := w+tc.g*s, 0
				if dir == graphics.TextVertical {
					dx, dy = 0, h+tc.g*s
				}
				w += 3 * dx
				h += 3 * dy
				for a, x := range []int{38, 38 - w/2, 38 - w} {
					for v, y := range []int{54, 54 - h/2, 54 - h} {
						style := graphics.TextStyle{Face: tc.face, Scale: s, Align: graphics.TextAlign(a), VAlign: graphics.TextVAlign(v), Direction: dir}
						if graphics.TextSizeWithStyle(tc.line, style) != image.Pt(w, h) {
							t.Fatal(style)
						}
						got, want := canvas(t, 80, 110), canvas(t, 80, 110)
						got.TextWithStyle(38, 54, tc.line, style, graphics.Red)
						paintRows(want, x+dx, y+dy, tc.w, s, tc.a, graphics.Red)
						paintRows(want, x+2*dx, y+2*dy, tc.w, s, tc.b, graphics.Red)
						samePixels(t, got, want)
					}
				}
			}
		}
	}
}

func TestTextWithStyleFallback(t *testing.T) {
	for _, fallback := range []bool{false, true} {
		rows := map[rune][]byte{'A': {4, 1}, 'B': {0, 0}}
		if fallback {
			rows['?'] = []byte{2, 4}
		}
		style := graphics.TextStyle{Face: bitmap(t, 3, 2, 1, rows)}
		rows['A'][0] = 7
		clear(rows)
		for _, ink := range []graphics.Color{graphics.Black, ivory} {
			got, want := textBackground(t, 36, 3, ink), textBackground(t, 36, 3, ink)
			got.TextWithStyle(0, 0, "A B界\xff\xfe\t\na", style, ink)
			paintRows(want, 0, 0, 3, 1, []byte{4, 1}, ink)
			if fallback {
				for i := 3; i < 9; i++ {
					paintRows(want, 4*i, 0, 3, 1, []byte{2, 4}, ink)
				}
			}
			samePixels(t, got, want)
		}
	}
}

func TestTextWithStyleLimits(t *testing.T) {
	c, want := canvas(t, 3, 3), canvas(t, 3, 3)
	for _, s := range invalidStyles {
		c.TextWithStyle(-3, -2, "!", s, graphics.White)
	}
	dot := bitmap(t, 1, 1, 3, map[rune][]byte{'X': {1}})
	style := graphics.TextStyle{Face: dot, Scale: math.MaxInt}
	c.TextWithStyle(0, 0, "XX", style, graphics.White)
	for _, n := range []int{math.MinInt, math.MaxInt} {
		c.TextWithStyle(n, 0, "X", style, graphics.White)
		c.TextWithStyle(0, n, "X", style, graphics.White)
	}
	samePixels(t, c, want)
	c.TextWithStyle(1, 1, "X", style, graphics.White)
	want.FillRectangle(1, 1, 2, 2, graphics.White)
	samePixels(t, c, want)
	style.Align, style.VAlign = graphics.TextRight, graphics.TextBottom
	c.TextWithStyle(math.MinInt, math.MinInt, "X", style, graphics.Red)
	samePixels(t, c, want)
	c.TextWithStyle(math.MaxInt, math.MaxInt, "X", style, graphics.Red)
	want.Clear(graphics.Red)
	samePixels(t, c, want)
	c.TextWithStyle(-7003, -2, strings.Repeat(" ", 1000)+"!", graphics.TextStyle{}, graphics.Black)
	want.Text(-3, -2, "!", graphics.Black)
	samePixels(t, c, want)
}

func TestTextWithStyleAllocations(t *testing.T) {
	c := canvas(t, 208, 208)
	for _, face := range []graphics.BitmapFace{{}, graphics.Arcade5x7(), bitmap(t, 5, 7, 1, gotrisRows)} {
		for _, dir := range []graphics.TextDirection{graphics.TextHorizontal, graphics.TextVertical} {
			for _, scale := range []int{0, 1, 2, 3, 4} {
				style := graphics.TextStyle{Face: face, Direction: dir, Scale: scale}
				if n := testing.AllocsPerRun(100, func() { c.TextWithStyle(0, 0, "AB 界", style, ivory) }); n != 0 {
					t.Fatal(style, n)
				}
			}
		}
	}
}
