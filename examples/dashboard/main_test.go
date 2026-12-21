package main

import (
	"image"
	"image/color"
	"testing"

	graphics "github.com/cliffom/turbo-graphics"
)

func TestDashboard(t *testing.T) {
	render := func(peak, top int) *image.RGBA {
		t.Helper()
		c, err := graphics.New(320, 180)
		if err != nil {
			t.Fatal(err)
		}
		if err := drawDashboard(c, peak, top); err != nil {
			t.Fatal(err)
		}
		im := image.NewRGBA(image.Rect(0, 0, 320, 180))
		c.ReadPixels(im.Pix)
		return im
	}
	original, lower, moved := render(24, 44), render(48, 44), render(24, 56)
	background := color.RGBA{8, 15, 30, 255}
	yellow, cyan := color.RGBA{255, 255, 85, 255}, color.RGBA{85, 255, 255, 255}
	left, right := image.Rect(12, 44, 148, 148), image.Rect(172, 44, 308, 148)
	shift := image.Pt(0, 12)
	for y := range 180 {
		for x := range 320 {
			p := image.Pt(x, y)
			base := original.RGBAAt(x, y)
			if !p.In(left) && lower.RGBAAt(x, y) != base {
				t.Fatalf("peak edit escaped at %v", p)
			}
			want := base
			switch {
			case p.In(right.Add(shift)):
				want = original.RGBAAt(x, y-12)
			case p.In(right):
				want = background
			}
			if moved.RGBAAt(x, y) != want {
				t.Fatalf("translation mismatch at %v", p)
			}
			if y >= 41 && !p.In(left) && !p.In(right) {
				margin := background
				if x == 160 && y <= 159 {
					margin = color.RGBA{170, 170, 170, 255}
				}
				if base != margin {
					t.Fatalf("damaged divider or margin at %v", p)
				}
			}
		}
	}
	if original.RGBAAt(12, 116) != yellow || original.RGBAAt(147, 116) != yellow || original.RGBAAt(172, 116) != cyan || original.RGBAAt(307, 116) != cyan {
		t.Fatal("trace missed a panel edge")
	}
	if original.RGBAAt(68, 68) != yellow || lower.RGBAAt(68, 68) == yellow || lower.RGBAAt(68, 92) != yellow {
		t.Fatal("left peak did not move")
	}
	if original.RGBAAt(188, 116) != cyan || moved.RGBAAt(188, 116) == cyan || moved.RGBAAt(188, 128) != cyan {
		t.Fatal("right trace did not move")
	}
}
