package main

import (
	"testing"
	"time"

	graphics "github.com/cliffom/turbo-graphics"
	"github.com/cliffom/turbo-graphics/graphicstest"
)

func TestBrush(t *testing.T) {
	screen, err := graphics.New(40, 20)
	if err != nil {
		t.Fatal(err)
	}
	// Use the test driver to supply one input snapshot per brush call.
	driver, err := graphicstest.NewFixed(screen, 10, newBrush(screen), func() {})
	if err != nil {
		t.Fatal(err)
	}
	now := time.Unix(1, 0)
	driver.Reset(now)
	frame := func(sample graphicstest.Sample) {
		now = now.Add(100 * time.Millisecond)
		driver.Frame(now, sample)
	}
	check := func(x int, want graphics.Color) {
		t.Helper()
		if got := screen.GetPixel(x, 10); got != want {
			t.Fatalf("pixel at x=%d is %06x, want %06x", x, got, want)
		}
	}
	check(20, graphics.Yellow)
	// Overwrite the center to detect a redundant write even with the same ink.
	screen.Pixel(20, 10, graphics.Red)
	frame(graphicstest.Sample{})
	check(20, graphics.Red)
	frame(graphicstest.Sample{Keys: []graphics.Key{graphics.KeyRight}})
	check(23, graphics.Yellow) // Newly covered by the right edge of the brush.
	frame(graphicstest.Sample{Keys: []graphics.Key{graphics.KeySpace}})
	check(21, graphics.LightCyan)

	drag := graphicstest.Sample{MouseX: 4, MouseY: 10, MouseButtons: []graphics.MouseButton{graphics.MouseLeft}}
	frame(drag)
	check(4, graphics.LightCyan)
	check(10, graphics.Black)
	drag.MouseX = 16
	frame(drag)
	check(10, graphics.LightCyan)
	screen.Pixel(16, 10, graphics.Red)
	frame(drag)
	check(16, graphics.Red)
	frame(graphicstest.Sample{Keys: []graphics.Key{graphics.KeyC}})
	check(10, graphics.Black)
	check(16, graphics.LightCyan)
	drag.MouseX = 32
	frame(drag)
	check(24, graphics.Black)
	check(32, graphics.LightCyan)
}
