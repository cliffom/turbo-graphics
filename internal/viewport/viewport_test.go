package viewport

import (
	"image"
	"math"
	"testing"
)

func TestInitialSize(t *testing.T) {
	for _, tt := range []struct{ canvas, want image.Point }{
		{image.Pt(640, 480), image.Pt(640, 480)},
		{image.Pt(4096, 4096), image.Pt(640, 640)},
		{image.Pt(2048, 512), image.Pt(1024, 256)},
		{image.Pt(512, 2048), image.Pt(160, 640)},
		{image.Pt(1, 4096), image.Pt(1, 640)},
	} {
		if got := InitialSize(tt.canvas, image.Pt(1280, 800), 0, false); got != tt.want {
			t.Errorf("initial size for %v = %v, want %v", tt.canvas, got, tt.want)
		}
	}
}

func TestInitialScale(t *testing.T) {
	for _, tc := range []struct {
		width, height, scale, displayW, displayH int
		smooth, integer                          image.Point
	}{
		{900, 612, 0, 1920, 1080, image.Pt(900, 612), image.Pt(900, 612)},
		{384, 216, 1, 1920, 1080, image.Pt(384, 216), image.Pt(384, 216)},
		{480, 360, 2, 1920, 1080, image.Pt(960, 720), image.Pt(960, 720)},
		{384, 216, 3, 1920, 1080, image.Pt(1152, 648), image.Pt(1152, 648)},
		{384, 216, 3, 1280, 800, image.Pt(1024, 576), image.Pt(768, 432)},
		{384, 216, 3, 1920, 675, image.Pt(960, 540), image.Pt(768, 432)},
		{384, 216, 3, 240, 135, image.Pt(192, 108), image.Pt(192, 108)},
		{384, 216, math.MaxInt, 1920, 1080, image.Pt(1536, 864), image.Pt(1536, 864)},
	} {
		for integer, want := range map[bool]image.Point{false: tc.smooth, true: tc.integer} {
			display := image.Pt(tc.displayW, tc.displayH)
			if got := InitialSize(image.Pt(tc.width, tc.height), display, tc.scale, integer); got != want {
				t.Errorf("%+v integer=%t: got %v, want %v", tc, integer, got, want)
			}
		}
	}
}

func TestLayout(t *testing.T) {
	canvas := image.Pt(4, 3)
	for _, tc := range []struct {
		window  image.Point
		integer bool
		want    View
	}{
		{image.Pt(15, 10), true, View{Size: image.Pt(15, 10), Scale: 3, Offset: image.Pt(1, 0)}},
		{image.Pt(15, 10), false, View{Size: canvas, Scale: FitScale}},
		{image.Pt(3, 10), true, View{Size: canvas, Scale: FitScale}},
		{image.Pt(4, 9), true, View{Size: image.Pt(4, 9), Scale: 1, Offset: image.Pt(0, 3)}},
	} {
		v := Layout(canvas, tc.window, tc.integer)
		if v != tc.want {
			t.Fatalf("%+v got %+v", tc, v)
		}
		scale := float64(max(1, tc.want.Scale))
		x, y := v.CanvasPoint(float64(tc.want.Offset.X)-scale/2, float64(tc.want.Offset.Y)+2.5*scale)
		if x != -0.5 || y != 2.5 {
			t.Fatalf("%+v converted to (%g, %g)", tc, x, y)
		}
	}
}
