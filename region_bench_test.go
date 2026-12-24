package graphics_test

import (
	"image"
	"testing"

	graphics "github.com/cliffom/turbo-graphics"
)

func snake(c *graphics.Canvas) {
	w, h := c.Size().X, c.Size().Y
	c.Clear(graphics.White)
	for y := 0; y < h; y += 2 {
		c.Line(0, y, w-1, y, graphics.Blue)
		x := 0
		if y%4 == 0 {
			x = w - 1
		}
		c.Pixel(x, y+1, graphics.Blue)
	}
}

func BenchmarkFloodFill(b *testing.B) {
	for _, tc := range []struct {
		name string
		w, h int
		seed image.Point
	}{
		{"uniform", 320, 180, image.Point{}}, {"split", 9, 7, image.Pt(2, 2)},
		{"large", 1024, 1024, image.Point{}}, {"snake", 1024, 1024, image.Point{}},
		{"outside", 320, 180, image.Pt(-1, 0)}, {"same", 320, 180, image.Point{}},
	} {
		b.Run(tc.name, func(b *testing.B) {
			c := canvas(b, tc.w, tc.h)
			c.Clear(graphics.Blue)
			switch tc.name {
			case "split":
				splitBox(c)
			case "snake":
				snake(c)
			}
			start := packed(c)
			ink, next := graphics.Yellow, graphics.Blue
			if tc.name == "same" {
				ink = graphics.Blue
			}
			for b.Loop() {
				c.FloodFill(tc.seed.X, tc.seed.Y, ink)
				if tc.name != "same" {
					ink, next = next, ink
				}
			}
			if tc.name != "outside" && tc.name != "same" {
				if b.N%2 == 0 {
					c.FloodFill(tc.seed.X, tc.seed.Y, graphics.Yellow)
				}
				for y := range tc.h {
					for x := range tc.w {
						i := 4 * (y*tc.w + x)
						if rgba(start[i:]) == regionColors['B'] && (tc.name != "split" || x < 4) {
							v := regionColors['Y']
							copy(start[i:], v[:])
						}
					}
				}
			}
			checkRegion(b, c, start)
		})
	}
}
