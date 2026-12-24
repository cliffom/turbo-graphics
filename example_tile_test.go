package graphics_test

import (
	"fmt"
	"image"
	"image/color"
	"testing"

	graphics "github.com/cliffom/turbo-graphics"
)

func ExampleCanvas_Sprite_copyBetweenPanels() {
	screen, err := graphics.New(160, 48)
	if err != nil {
		panic(err)
	}
	src, err := screen.View(image.Rect(17, 11, 49, 35))
	if err != nil {
		panic(err)
	}
	dst, err := screen.View(image.Rect(67, 11, 147, 35))
	if err != nil {
		panic(err)
	}
	src.ClearTransparent()
	src.Line(0, 12, 31, 12, graphics.Yellow)
	dst.Clear(graphics.Green)
	dst.DrawCanvas(0, 0, src, 1) // Shared storage. Still green.
	fmt.Println(dst.GetPixel(0, 12) == graphics.Green)
	tile := src.Sprite()
	src.Clear(graphics.Blue)
	dst.DrawSprite(0, 0, tile, 1)
	dst.DrawSprite(48, 0, tile, 1)

	fmt.Println(tile.Width(), tile.Height(), src.GetPixel(0, 12) == graphics.Blue)
	for _, x := range []int{67, 99, 115} {
		fmt.Println(screen.GetPixel(x, 23) == graphics.Yellow)
	}
	// Output:
	// true
	// 32 24 true
	// true
	// false
	// true
}

func TestViewTileLesson(t *testing.T) {
	for _, nested := range []bool{false, true} {
		screen, err := graphics.New(160, 48)
		if err != nil {
			t.Fatal(err)
		}
		view := func(c *graphics.Canvas, r image.Rectangle) *graphics.Canvas {
			t.Helper()
			v, err := c.View(r)
			if err != nil {
				t.Fatal(err)
			}
			return v
		}
		parent := screen
		var offset image.Point
		if nested {
			offset = image.Pt(9, 7)
			parent = view(screen, image.Rect(9, 7, 151, 39))
		}
		src := view(parent, image.Rect(17, 11, 49, 35).Sub(offset))
		dst := view(parent, image.Rect(67, 11, 147, 35).Sub(offset))
		src.ClearTransparent()
		src.Line(0, 12, 31, 12, graphics.Yellow)
		dst.Clear(graphics.Green)
		dst.DrawCanvas(0, 0, src, 1)
		for y := range 24 {
			for x := range 80 {
				if dst.GetPixel(x, y) != graphics.Green {
					t.Fatalf("shared copy changed (%d,%d)", x, y)
				}
			}
		}
		tile := src.Sprite()
		if tile.Width() != 32 || tile.Height() != 24 {
			t.Fatal("snapshot includes pixels outside view")
		}
		before := make([]byte, 32*24*4)
		src.ReadPixels(before)
		src.Clear(graphics.Blue)
		if before[3] != 0 || before[12*32*4+3] != 255 {
			t.Fatal("unexpected captured alpha")
		}
		dst.DrawSprite(0, 0, tile, 1)
		dst.DrawSprite(48, 0, tile, 1)
		frame := image.NewRGBA(image.Rect(0, 0, 160, 48))
		screen.ReadPixels(frame.Pix)
		for y := range 48 {
			for x := range 160 {
				want := color.RGBA{0, 0, 0, 255}
				if y >= 11 && y < 35 {
					switch {
					case x >= 17 && x < 49:
						want.B = 170
					case y == 23 && ((x >= 67 && x <= 98) || (x >= 115 && x <= 146)):
						want = color.RGBA{255, 255, 85, 255}
					case x >= 67 && x < 147:
						want.G = 170
					}
				}
				if got := frame.RGBAAt(x, y); got != want {
					t.Fatalf("nested=%v at (%d,%d) got %v want %v", nested, x, y, got, want)
				}
			}
		}
	}
}
