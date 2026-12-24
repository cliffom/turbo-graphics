package main

import (
	"bytes"
	"image"
	"testing"

	graphics "github.com/cliffom/turbo-graphics"
)

func picture(t testing.TB) *graphics.Canvas {
	t.Helper()
	c, err := graphics.New(320, 180)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func pixels(c *graphics.Canvas) []byte {
	buf := make([]byte, 320*180*4)
	c.ReadPixels(buf)
	return buf
}

func directAxes(c *graphics.Canvas, s graphics.LineStyle) {
	c.LineWithStyle(48, 90, 272, 90, s, graphics.Yellow)
	c.PolylineWithStyle([]image.Point{{88, 56}, {88, 75}, {88, 124}}, s, graphics.LightCyan)
	c.PolylineWithStyle([]image.Point{{232, 56}, {232, 75}, {232, 124}}, s, graphics.LightGreen)
}

func TestPlate(t *testing.T) {
	for _, tc := range []struct {
		width int
		mask  byte
	}{{2, 0xf0}, {4, 0xf0}, {2, 0xc0}} {
		got, want := picture(t), picture(t)
		center := graphics.LineStyle{Pattern: graphics.CustomLinePattern(tc.mask)}
		drawPlate(got, graphics.LineStyle{Width: tc.width}, center)
		// Rebuild the whole drawing using individual axis marks and ordinary rims.
		want.Clear(navy)
		drawDimensions(want)
		for x := 48; x <= 272; x++ {
			if tc.mask&(0x80>>((x-48)%8)) != 0 {
				want.Pixel(x, 90, graphics.Yellow)
			}
		}
		for y := 56; y <= 124; y++ {
			if tc.mask&(0x80>>((y-56)%8)) != 0 {
				want.Pixel(88, y, graphics.LightCyan)
				want.Pixel(232, y, graphics.LightGreen)
			}
		}
		for i := range tc.width {
			want.RoundRectangle(32+i, 40+i, 287-i, 139-i, 16-i, graphics.White)
			want.Circle(88, 90, 24-i, graphics.White)
			want.Circle(232, 90, 24-i, graphics.White)
		}
		if !bytes.Equal(pixels(got), pixels(want)) {
			t.Errorf("plate differs for %+v", tc)
		}
		check := func(x, y int, k graphics.Color) {
			t.Helper()
			if v := got.GetPixel(x, y); v != k {
				t.Errorf("%+v (%d,%d) got %06x want %06x", tc, x, y, v, k)
			}
		}
		check(160, 39, navy)
		for y := 40; y < 40+tc.width; y++ {
			check(160, y, graphics.White)
		}
		check(160, 40+tc.width, navy)
		check(48, 90, graphics.Yellow)
		if tc.mask == 0xf0 {
			check(50, 90, graphics.Yellow)
		} else {
			check(50, 90, navy)
		}
		for x, ink := range map[int]graphics.Color{88: graphics.LightCyan, 232: graphics.LightGreen} {
			check(x, 56, ink)
			check(x+25, 91, navy)
			for i := range tc.width {
				check(x+24-i, 91, graphics.White)
			}
			check(x+24-tc.width, 91, navy)
			check(x, 76, navy)
			check(x, 80, ink)
			if tc.mask == 0xf0 {
				check(x, 58, ink)
				check(x, 75, ink)
			} else {
				check(x, 58, navy)
				check(x, 75, navy)
			}
		}
		got.ClearTransparent()
		want.ClearTransparent()
		drawAxes(got, center)
		directAxes(want, center)
		if !bytes.Equal(pixels(got), pixels(want)) {
			t.Fatal("axes differ")
		}
	}
}

func BenchmarkTechnicalDrawing(b *testing.B) {
	c := picture(b)
	center := graphics.LineStyle{Pattern: graphics.CustomLinePattern(0xf0)}
	outline := graphics.LineStyle{Width: 2}
	b.Run("Redraw", func(b *testing.B) {
		for b.Loop() {
			drawPlate(c, outline, center)
		}
	})
	b.Run("Pens", func(b *testing.B) {
		for b.Loop() {
			drawAxes(c, center)
		}
	})
	b.Run("Paths", func(b *testing.B) {
		for b.Loop() {
			directAxes(c, center)
		}
	})
}
