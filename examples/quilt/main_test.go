package main

import (
	"image"
	"testing"

	graphics "github.com/cliffom/turbo-graphics"
)

func TestQuilt(t *testing.T) {
	draw := func(diamond, stripes graphics.FillStyle) *graphics.Canvas {
		t.Helper()
		c, err := graphics.New(320, 180)
		if err != nil {
			t.Fatal(err)
		}
		drawQuilt(c, diamond, stripes)
		return c
	}
	check := func(c *graphics.Canvas, x, y int, want graphics.Color) {
		t.Helper()
		if got := c.GetPixel(x, y); got != want {
			t.Errorf("(%d,%d) = %06x, want %06x", x, y, got, want)
		}
	}
	diamond, stripes := patterns()
	original := draw(diamond, stripes)
	check(original, 27, 32, graphics.Yellow)
	check(original, 28, 32, graphics.Yellow)
	check(original, 26, 32, graphics.Blue)
	check(original, 34, 40, graphics.Blue)
	check(original, 16, 32, graphics.White)
	check(original, 48, 132, graphics.RGB(255, 185, 133))
	check(original, 49, 132, graphics.RGB(154, 39, 85))
	teal := graphics.RGB(10, 99, 112)
	check(original, 105, 32, graphics.LightCyan)
	check(original, 104, 33, teal)

	unchangedOutside := func(edited *graphics.Canvas, inside image.Rectangle) {
		t.Helper()
		for y := range original.Size().Y {
			for x := range original.Size().X {
				if !image.Pt(x, y).In(inside) && edited.GetPixel(x, y) != original.GetPixel(x, y) {
					t.Fatalf("unexpected edit at (%d,%d)", x, y)
				}
			}
		}
	}
	wider := diamond
	wider.Rows[0] = 0b00111100
	edited := draw(wider, stripes)
	check(edited, 26, 32, graphics.Yellow)
	check(edited, 34, 40, graphics.Yellow)
	unchangedOutside(edited, image.Rect(17, 25, 79, 87))

	stripes.Pattern = graphics.FillVertical
	edited = draw(diamond, stripes)
	check(edited, 105, 32, teal)
	check(edited, 104, 33, graphics.LightCyan)
	unchangedOutside(edited, image.Rect(93, 25, 155, 87))
}
