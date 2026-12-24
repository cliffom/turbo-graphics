package main

import (
	"bytes"
	"testing"
	"time"

	graphics "github.com/cliffom/turbo-graphics"
	"github.com/cliffom/turbo-graphics/graphicstest"
)

func book(t testing.TB, open bool, first byte) (*graphics.Canvas, func(graphicstest.Sample)) {
	t.Helper()
	screen, err := graphics.New(320, 180)
	if err != nil {
		t.Fatal(err)
	}
	update, err := newBook(screen, open, [8]byte{first, 64, 32, 16, 8, 4, 2, 1})
	if err != nil {
		t.Fatal(err)
	}
	driver, err := graphicstest.NewFixed(screen, 10, update, func() {})
	if err != nil {
		t.Fatal(err)
	}
	now := time.Unix(1, 0)
	driver.Reset(now)
	return screen, func(s graphicstest.Sample) {
		now = now.Add(100 * time.Millisecond)
		if !driver.Frame(now, s) {
			t.Fatal("unexpected exit")
		}
	}
}

func click(x, y float64, keys ...graphics.Key) graphicstest.Sample {
	return graphicstest.Sample{MouseX: x, MouseY: y, MouseButtons: []graphics.MouseButton{graphics.MouseLeft}, Keys: keys}
}

func pixels(c *graphics.Canvas) []byte {
	p := make([]byte, 320*180*4)
	c.ReadPixels(p)
	return p
}

func TestColoring(t *testing.T) {
	for _, tc := range []struct {
		name                          string
		boundary, pattern, open, wide bool
	}{
		{"flood", false, false, false, false}, {"boundary", true, false, false, false},
		{"pattern flood", false, true, false, false}, {"pattern boundary", true, true, false, false},
		{"opening", true, false, true, false}, {"wide", true, true, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			first := byte(0x80)
			if tc.wide {
				first = 0xc0
			}
			screen, frame := book(t, tc.open, first)
			var keys []graphics.Key
			if tc.boundary {
				keys = append(keys, graphics.KeyB)
			}
			if tc.pattern {
				keys = append(keys, graphics.KeyP)
			}
			frame(graphicstest.Sample{Keys: keys})
			before := pixels(screen)
			want := bytes.Clone(before)
			for y := range 112 {
				for x := range 256 {
					inside := x > 16 && x < 240 && y > 8 && y < 104
					opening := tc.open && x == 64 && y == 8
					wall := !inside && x >= 16 && x <= 240 && y >= 8 && y <= 104 && !opening
					color := graphics.DarkGray
					switch {
					case wall:
						color = graphics.White
					case inside && x == 128:
						color = graphics.Red
					case inside:
						color = graphics.Blue
					}
					if screen.GetPixel(32+x, 40+y) != color {
						t.Fatalf("bad initial art at %d,%d", x, y)
					}
					reachable := inside && (tc.boundary || x < 128) || tc.open && !wall
					if reachable && (!tc.pattern || x%8 == y%8 || tc.wide && y%8 == 0 && x%8 == 1) {
						copy(want[4*((y+40)*320+x+32):], []byte{255, 255, 85, 255})
					}
				}
			}
			for range 2 {
				frame(click(97, 88))
				if !bytes.Equal(pixels(screen), want) {
					t.Fatal("click differed from expected screen")
				}
				frame(graphicstest.Sample{})
				frame(click(97, 88, graphics.KeyR))
				if !bytes.Equal(pixels(screen), before) {
					t.Fatal("reset must win and retain mode")
				}
				frame(graphicstest.Sample{})
			}
		})
	}
}

func TestColoringInput(t *testing.T) {
	screen, frame := book(t, false, 0x80)
	screen.Pixel(32, 12, graphics.Green)
	before := pixels(screen)
	for _, s := range []graphicstest.Sample{click(97, 20), click(-1, 88), click(31, 88), click(288, 88), click(97, 152)} {
		frame(s)
		frame(click(97, 88))
		frame(graphicstest.Sample{})
	}
	if !bytes.Equal(pixels(screen), before) {
		t.Fatal("idle, drag or outside input changed screen")
	}
	frame(click(97, 88, graphics.KeyP, graphics.KeyB))
	if screen.GetPixel(160, 88) != graphics.Yellow || screen.GetPixel(97, 88) != graphics.Blue {
		t.Fatal("toggle before painting")
	}
	screen.Pixel(224, 88, graphics.Green)
	screen.Pixel(32, 12, graphics.Green)
	before = pixels(screen)
	frame(click(224, 88, graphics.KeyP, graphics.KeyB))
	frame(graphicstest.Sample{})
	if !bytes.Equal(pixels(screen), before) {
		t.Fatal("held input repainted screen")
	}
	frame(click(97, 88))
	if screen.GetPixel(224, 88) != graphics.Yellow {
		t.Fatal("fresh press did not paint")
	}
}

func BenchmarkColoringClick(b *testing.B) {
	for name, keys := range map[string][]graphics.Key{"flood": nil, "boundary": {graphics.KeyB}, "tile": {graphics.KeyB, graphics.KeyP}, "floodTile": {graphics.KeyP}} {
		b.Run(name, func(b *testing.B) {
			screen, frame := book(b, false, 0x80)
			frame(graphicstest.Sample{Keys: keys})
			reset := graphicstest.Sample{Keys: []graphics.Key{graphics.KeyR}}
			press := click(97, 88)
			for b.Loop() {
				b.StopTimer()
				frame(reset)
				b.StartTimer()
				frame(press)
			}
			if screen.GetPixel(96, 88) != graphics.Yellow {
				b.Fatal("missed click")
			}
		})
	}
}
