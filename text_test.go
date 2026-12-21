package graphics_test

import (
	"image"
	"math"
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
