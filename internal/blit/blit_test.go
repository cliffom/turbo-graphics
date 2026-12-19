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
		draw := func(x int, flip Flip) bool {
			return Draw(dst, x, 0, width, 2, src.Pix, src.Stride, scale, flip)
		}
		src.SetRGBA(width-1, 1, color.RGBA{})
		if draw(0, Flip{}) {
			t.Fatalf("%dx wrote a transparent region", scale)
		}
		src.SetRGBA(width-1, 1, ink)
		for pass := range 2 {
			if !draw(0, Flip{}) || dst.RGBAAt(width*scale-1, 2*scale-1) != ink {
				t.Fatalf("%dx missed the final pixel on pass %d", scale, pass)
			}
		}
		both := Flip{X: true, Y: true}
		if draw(-scale, both) || !draw(1-scale, both) || dst.RGBAAt(0, 0) != ink {
			t.Fatalf("%dx clipped the reflected edge incorrectly", scale)
		}
	}
}
