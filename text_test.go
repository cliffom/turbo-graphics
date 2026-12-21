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

func TestTextScaled(t *testing.T) {
	var ascii strings.Builder
	for r := ' '; r <= '~'; r++ {
		ascii.WriteRune(r)
	}
	for _, ink := range []graphics.Color{graphics.Yellow, graphics.Black} {
		got, want := textBackground(t, 735, 13, ink), textBackground(t, 735, 13, ink)
		line := ascii.String() + "\t\n界\xff\uFFFD!"
		got.TextScaled(0, 0, line, 1, ink)
		want.Text(0, 0, line, ink)
		samePixels(t, got, want)

		const label = "! Ag界\n\xff!"
		src := canvas(t, 56, 13)
		src.ClearTransparent()
		src.Text(0, 0, label, ink)
		for _, scale := range []int{1, 2, 3, 4} {
			w, h := 56*scale, 13*scale
			for _, p := range []image.Point{
				{0, 0}, {-3*scale - 1, 0}, {0, -2*scale - 1}, {4, 0}, {0, 5},
				{-5, -5}, {5, -5}, {-5, 5}, {5, 5}, {-21 * scale, 0}, {-w, 0},
			} {
				got, want := textBackground(t, w, h, ink), textBackground(t, w, h, ink)
				got.TextScaled(p.X, p.Y, label, scale, ink)
				want.DrawCanvas(p.X, p.Y, src, scale)
				samePixels(t, got, want)
			}
		}
	}
}

func TestTextScaledBlack(t *testing.T) {
	got, want := textBackground(t, 14, 26, graphics.Black), textBackground(t, 14, 26, graphics.Black)
	got.TextScaled(0, 0, "!", 2, graphics.Black)
	want.FillRectangle(6, 4, 7, 17, graphics.Black)
	want.FillRectangle(6, 20, 7, 21, graphics.Black)
	samePixels(t, got, want)
}

func TestTextScaledLimits(t *testing.T) {
	const s = math.MaxInt / 13
	got, want := canvas(t, 2, 2), canvas(t, 2, 2)
	for _, p := range []image.Point{{math.MinInt, -2 * s}, {math.MaxInt, -2 * s}, {-3 * s, math.MinInt}, {-3 * s, math.MaxInt}} {
		got.TextScaled(p.X, p.Y, "!", s, graphics.White)
	}
	for _, scale := range []int{0, -1, math.MinInt, math.MaxInt, s + 1} {
		got.TextScaled(-3, -2, "!", scale, graphics.White)
	}
	got.TextScaled(-3*s, -2*s, "!!", s, graphics.White)
	got.TextScaled(0, 0, "", 1, graphics.White)
	samePixels(t, got, want)
	got.TextScaled(-3*s, -2*s, "!", s, graphics.White)
	want.Clear(graphics.White)
	samePixels(t, got, want)
	got.TextScaled(-7003, -2, strings.Repeat(" ", 1000)+"!", 1, graphics.Red)
	want.Text(-3, -2, "!", graphics.Red)
	samePixels(t, got, want)
}
