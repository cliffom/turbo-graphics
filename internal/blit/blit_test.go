package blit

import (
	"image"
	"image/color"
	"testing"
)

func TestDrawWrites(t *testing.T) {
	// Transparent data with a nonzero byte in the padding of each row.
	const width = MinWidth2x + 1
	src := image.NewRGBA(image.Rect(0, 0, width+1, 2))
	ink := color.RGBA{R: 42, A: 255}
	src.SetRGBA(width, 0, ink)
	src.SetRGBA(width, 1, ink)
	for _, scale := range []int{1, 2, 3, 4, 5} {
		dst := image.NewRGBA(image.Rect(0, 0, width*scale, 2*scale))
		draw := func(x int, flip Flip, pending bool) bool {
			Draw(dst, &pending, x, 0, width, 2, src.Pix, src.Stride, scale, flip)
			return pending
		}
		src.SetRGBA(width-1, 1, color.RGBA{})
		for _, pending := range []bool{false, true} {
			if draw(0, Flip{}, pending) != pending {
				t.Fatalf("%dx transparent draw changed pending state %t", scale, pending)
			}
		}
		src.SetRGBA(width-1, 1, ink)
		for pass := range 2 {
			if !draw(0, Flip{}, false) || dst.RGBAAt(width*scale-1, 2*scale-1) != ink {
				t.Fatalf("%dx missed the final pixel on pass %d", scale, pass)
			}
		}
		both := Flip{X: true, Y: true}
		for _, pending := range []bool{false, true} {
			if draw(-scale, both, pending) != pending {
				t.Fatalf("%dx clipped draw changed pending state %t", scale, pending)
			}
		}
		if !draw(1-scale, both, false) || dst.RGBAAt(0, 0) != ink {
			t.Fatalf("%dx clipped the reflected edge incorrectly", scale)
		}
		// The odd final pixel follows a run of transparent pairs.
		// With both flips its entire cell must land at the top left.
		clear(dst.Pix)
		if !draw(0, both, false) {
			t.Fatalf("%dx missed the reflected tail", scale)
		}
		for y := range 2 * scale {
			for x := range width * scale {
				var want color.RGBA
				if x < scale && y < scale {
					want = ink
				}
				if dst.RGBAAt(x, y) != want {
					t.Fatalf("%dx wrong reflected pixel at (%d,%d)", scale, x, y)
				}
			}
		}
	}
}
