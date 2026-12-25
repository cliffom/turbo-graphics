package graphics_test

import (
	"bytes"
	"fmt"
	"image"
	"testing"

	graphics "github.com/cliffom/turbo-graphics"
)

func TestRegionCapture(t *testing.T) {
	root := canvas(t, 128, 96)
	root.Clear(graphics.Red)
	outer := view(t, root, image.Rect(7, 5, 87, 69))
	if _, err := outer.View(image.Rect(10, 6, 81, 30)); err == nil {
		t.Fatal("selection outside immediate parent accepted")
	}
	tile := view(t, outer, image.Rect(10, 6, 42, 30))
	tile.ClearTransparent()
	tile.Pixel(2, 3, graphics.Black)
	tile.Pixel(28, 18, graphics.Yellow)
	if root.GetPixel(45, 29) != graphics.Yellow {
		t.Fatal("wrong nested origin")
	}
	stamp := tile.Sprite()
	if stamp.Width() != 32 || stamp.Height() != 24 {
		t.Fatal("captured parent dimensions")
	}
	tile.Clear(graphics.Blue)
	dst := view(t, root, image.Rect(52, 11, 120, 35))
	dst.Clear(graphics.Green)
	before := packed(root)
	dst.DrawCanvas(0, 0, tile, 1)
	if !bytes.Equal(packed(root), before) {
		t.Fatal("copied between siblings")
	}
	for _, x := range []int{0, 36} {
		dst.DrawSprite(x, 0, stamp, 1)
		for _, p := range []image.Point{{2, 3}, {28, 18}} {
			i := 4 * ((11+p.Y)*128 + 52 + x + p.X)
			if p.X == 2 {
				copy(before[i:], []byte{0, 0, 0, 255})
			} else {
				copy(before[i:], []byte{255, 255, 85, 255})
			}
		}
	}
	if !bytes.Equal(packed(root), before) {
		t.Fatal("stamp, transparent gap or neighbor changed")
	}
}

var capturedRegion *graphics.Sprite

func BenchmarkRegionCapture(b *testing.B) {
	for _, side := range []int{1024, 256} {
		sheet := canvas(b, side, side)
		b.Run(fmt.Sprintf("%d/Full", side), func(b *testing.B) {
			b.SetBytes(int64(4 * side * side))
			for b.Loop() {
				capturedRegion = sheet.Sprite()
			}
		})
		for _, size := range []image.Point{{1, 1}, {16, 16}, {32, 24}, {128, 128}} {
			if side == 256 && size != image.Pt(32, 24) {
				continue
			}
			for _, nested := range []bool{false, true} {
				parent := sheet
				kind := "Offset"
				if nested {
					parent = view(b, sheet, image.Rect(7, 5, side-1, side-1))
					kind = "Nested"
				}
				bounds := image.Rectangle{Max: size}.Add(image.Pt(10, 6))
				tile := view(b, parent, bounds)
				name := fmt.Sprintf("%d/%dx%d/%s/", side, size.X, size.Y, kind)
				b.Run(name+"Snapshot", func(b *testing.B) {
					b.SetBytes(int64(4 * size.X * size.Y))
					for b.Loop() {
						capturedRegion = tile.Sprite()
					}
				})
				b.Run(name+"SelectAndCopy", func(b *testing.B) {
					b.SetBytes(int64(4 * size.X * size.Y))
					for b.Loop() {
						v, err := parent.View(bounds)
						if err != nil {
							b.Fatal(err)
						}
						capturedRegion = v.Sprite()
					}
				})
			}
		}
	}
}
