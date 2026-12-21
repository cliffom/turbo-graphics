package graphics

import (
	"bytes"
	"image"
	"testing"
)

func TestStride(t *testing.T) {
	for _, r := range []image.Rectangle{
		image.Rect(2, 1, 7, 5), image.Rect(8, 6, 9, 7), image.Rect(3, 6, 9, 7),
		image.Rect(4, 0, 5, 7), image.Rect(0, 2, 9, 6), image.Rect(0, 0, 9, 3),
	} {
		t.Run(r.String(), func(t *testing.T) {
			root := artCanvas(t, 9, 7)
			p := root.pixels
			for i := range len(p.Pix) / 4 {
				root.Pixel(i%9, i/9, RGB(byte(i), 33, 77))
			}
			c, err := root.View(r)
			if err != nil {
				t.Fatal(err)
			}
			if c.pixels.Stride != p.Stride || c.state != root.state || c.pixels.Rect != r.Sub(r.Min) || &c.pixels.Pix[0] != &p.Pix[p.PixOffset(r.Min.X, r.Min.Y)] {
				t.Fatal("view does not share the selected storage")
			}
			want := bytes.Clone(p.Pix)
			buf := make([]byte, 4*r.Dx()*r.Dy())
			for _, op := range []struct {
				clear func()
				alpha byte
			}{{func() { c.Clear(Black) }, 255}, {c.ClearTransparent, 0}} {
				for y := r.Min.Y; y < r.Max.Y; y++ {
					for x := r.Min.X; x < r.Max.X; x++ {
						copy(want[4*(9*y+x):], []byte{0, 0, 0, op.alpha})
					}
				}
				for range 2 {
					root.state.dirty = false
					op.clear()
					if !root.state.dirty || !bytes.Equal(want, p.Pix) {
						t.Fatal("clear missed write or changed neighbors")
					}
				}
			}
			c.Pixel(0, 0, Black)
			if len(buf) > 8 {
				c.Pixel(r.Dx()-1, r.Dy()-1, Yellow)
			}
			var rows []byte
			for y := r.Min.Y; y < r.Max.Y; y++ {
				rows = append(rows, p.Pix[4*(9*y+r.Min.X):4*(9*y+r.Max.X)]...)
			}
			before := bytes.Clone(p.Pix)
			var snap *Sprite
			for _, pending := range []bool{false, true} {
				root.state.dirty = pending
				c.ReadPixels(buf)
				if !bytes.Equal(buf, rows) || root.state.dirty != pending {
					t.Fatal("read changed state or returned wrong rows")
				}
				snap = c.Sprite()
				if snap.Width() != r.Dx() || snap.Height() != r.Dy() || !bytes.Equal(snap.pixels, rows) || root.state.dirty != pending || !bytes.Equal(before, p.Pix) {
					t.Fatal("snapshot changed state or captured wrong rows")
				}
			}
			for _, n := range []int{len(buf) - 1, len(buf) + 1} {
				dst := bytes.Repeat([]byte{123}, n)
				func() {
					defer func() {
						if recover() == nil || !bytes.Equal(dst, bytes.Repeat([]byte{123}, n)) {
							t.Fatal("invalid read did not panic before copying")
						}
					}()
					c.ReadPixels(dst)
				}()
			}
			for _, target := range []*Canvas{artCanvas(t, r.Dx(), r.Dy()), c} {
				if got := testing.AllocsPerRun(100, func() { target.Clear(Black); target.ClearTransparent(); target.ReadPixels(buf) }); got != 0 {
					t.Fatalf("clear/read allocated %g", got)
				}
			}
			root.Clear(Green)
			if !bytes.Equal(snap.pixels, rows) {
				t.Fatal("snapshot changed with parent")
			}
			c.DrawSprite(0, 0, snap, 1)
			for i := range len(rows) / 4 {
				wantInk := Green
				if rows[4*i+3] != 0 {
					wantInk = RGB(rows[4*i], rows[4*i+1], rows[4*i+2])
				}
				if c.GetPixel(i%r.Dx(), i/r.Dx()) != wantInk {
					t.Fatal("snapshot lost ink or filled a hole")
				}
			}
		})
	}
}
