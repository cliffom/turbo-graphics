package graphics_test

import (
	"image"
	"math"
	"strings"
	"testing"

	graphics "github.com/cliffom/turbo-graphics"
)

func textBackground(t *testing.T, w, h int, ink graphics.Color) *graphics.Canvas {
	c := canvas(t, w, h)
	if ink == graphics.Black {
		c.ClearTransparent()
	} else {
		c.Clear(graphics.Blue)
	}
	return c
}

func TestBitmapTextCells(t *testing.T) {
	for _, ink := range []graphics.Color{graphics.Yellow, graphics.Black} {
		for _, line := range []string{"", "   ", "! !", " ! "} {
			got, want := textBackground(t, 21, 13, ink), textBackground(t, 21, 13, ink)
			got.Text(0, 0, line, ink)
			for i, r := range line {
				if r == '!' {
					for _, y := range []int{2, 3, 4, 5, 6, 7, 8, 10} {
						want.Pixel(3+7*i, y, ink)
					}
				}
			}
			samePixels(t, got, want)
		}
		for _, missing := range []string{"界", "\n", "\t", "\xff"} {
			got, want := textBackground(t, 28, 13, ink), textBackground(t, 28, 13, ink)
			got.Text(0, 0, "Ag"+missing+"!", ink)
			want.Text(0, 0, "Ag", ink)
			want.Text(14, 0, "\uFFFD", ink)
			want.Text(21, 0, "!", ink)
			samePixels(t, got, want)
		}
	}
}

func TestBitmapTextClip(t *testing.T) {
	const label = "Ag!界"
	for _, ink := range []graphics.Color{graphics.Yellow, graphics.Black} {
		src := canvas(t, 28, 13)
		src.ClearTransparent()
		src.Text(0, 0, label, ink)
		for _, p := range []image.Point{{-4, 0}, {4, 0}, {0, -5}, {0, 5}, {-28, 0}, {math.MinInt, 0}, {math.MaxInt, 0}, {0, math.MinInt}, {0, math.MaxInt}} {
			got, want := textBackground(t, 28, 13, ink), textBackground(t, 28, 13, ink)
			got.Text(p.X, p.Y, label, ink)
			want.DrawCanvas(p.X, p.Y, src, 1)
			samePixels(t, got, want)
		}
	}
}

func TestTextSize(t *testing.T) {
	const s = math.MaxInt / 13
	for _, tc := range []struct {
		line        string
		scale, w, h int
	}{
		{"", 1, 0, 0}, {" ", 1, 7, 13}, {" Go ", 1, 28, 13}, {"Go", 2, 28, 26},
		{"A界!", 1, 21, 13}, {"A界!", 2, 42, 26}, {"A\nB", 3, 63, 39},
		{"\xff\xfe\t", 2, 42, 26}, {strings.Repeat("a", 1000), 1, 7000, 13},
		{"!", 0, 0, 0}, {"!", -1, 0, 0}, {"!", math.MinInt, 0, 0}, {"!", math.MaxInt, 0, 0},
		{"!", s, 7 * s, 13 * s}, {"!", s + 1, 0, 0}, {"!!", s, 0, 0},
	} {
		if got, want := graphics.TextSize(tc.line, tc.scale), image.Pt(tc.w, tc.h); got != want {
			t.Errorf("TextSize(%q, %d) = %v, want %v", tc.line, tc.scale, got, want)
		}
	}
}
