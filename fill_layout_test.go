package graphics_test

import (
	"fmt"
	"image"
	"testing"

	graphics "github.com/cliffom/turbo-graphics"
)

func BenchmarkFillLayout(b *testing.B) {
	for _, tc := range []struct {
		w, h   int
		layout string
	}{
		{8, 8, "Packed"}, {31, 7, "Packed"}, {320, 180, "Packed"}, {320, 240, "Packed"}, {640, 480, "Packed"},
		{960, 1, "Packed"}, {960, 2, "Packed"}, {960, 4, "Packed"}, {960, 8, "Packed"}, {960, 16, "Packed"}, {960, 32, "Packed"}, {960, 64, "Packed"},
		{961, 64, "Offset"}, {961, 8, "Offset"}, {960, 64, "Padded"}, {960, 8, "Padded"}, {960, 64, "Partial"},
		{1280, 720, "Packed"}, {1920, 1080, "Packed"},
	} {
		for _, op := range []string{"Clear", "FillRectangle"} {
			if op == "Clear" && tc.layout == "Partial" {
				continue
			}
			b.Run(fmt.Sprintf("%s/%s/%dx%d", op, tc.layout, tc.w, tc.h), func(b *testing.B) {
				w, h := tc.w, tc.h
				var c *graphics.Canvas
				x, y := 0, 0
				switch tc.layout {
				case "Offset":
					c = view(b, canvas(b, w, h+2), image.Rect(0, 1, w, h+1))
				case "Padded":
					c = view(b, canvas(b, w+8, h+2), image.Rect(3, 1, w+3, h+1))
				case "Partial":
					c = canvas(b, w+8, h+2)
					x, y = 3, 1
				default:
					c = canvas(b, w, h)
				}
				b.SetBytes(int64(w * h * 4))
				if op == "Clear" {
					for b.Loop() {
						c.Clear(graphics.LightRed)
					}
				} else {
					for b.Loop() {
						c.FillRectangle(x, y, x+w-1, y+h-1, graphics.LightRed)
					}
				}
			})
		}
	}
}
