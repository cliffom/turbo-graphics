package animation

import (
	"image"
	"testing"
	"time"
)

func TestFixedCloseKeys(t *testing.T) {
	f := newFixedTrial(t)
	f.loop.HandleClose = true
	esc := Sample{Down: KeyBit(Escape)}
	idle := Sample{}
	// 120 Hz samples, 60 Hz updates. Tap, release, hold, release, re-press.
	for i, raw := range []Sample{idle, esc, idle, esc, esc, esc, esc, idle, esc} {
		f.frame(t, time.Duration(i)*time.Second/120, raw)
	}
	if len(f.ticks) != 4 {
		t.Fatal(len(f.ticks))
	}
	for i, want := range []bool{true, true, false, true} {
		if f.ticks[i].CloseRequested() != want {
			t.Errorf("tick %d: want request %t", i, want)
		}
	}
	if !f.loop.Frame(time.Time{}, false, idle, image.Point{}) {
		t.Fatal("stopped on focus loss")
	}
	f.frame(t, time.Second, esc)
	f.frame(t, 2*time.Second, esc)
	f.frame(t, 2*time.Second+time.Second/60, idle)
	f.frame(t, 3*time.Second, esc)
	if len(f.ticks) != 8 || !f.ticks[4].Interrupted() || f.ticks[4].CloseRequested() || f.ticks[5].CloseRequested() || !f.ticks[7].Interrupted() || !f.ticks[7].CloseRequested() {
		t.Fatalf("unexpected focus or stall recovery: %+v", f.ticks)
	}
}

func TestCloseShortcut(t *testing.T) {
	w := KeyBit(KeyW)
	chord := Sample{Down: w, Pressed: w, CloseKeys: w}
	held := Sample{Down: w}
	loop := Loop{HandleClose: true}
	var in Input
	loop.Update = func(i Input) bool { in = i; return true }
	for i, raw := range []Sample{chord, {Down: w, CloseKeys: w}, held, {}, chord, held, {Down: w, Pressed: w}} {
		if !loop.Frame(time.Time{}, true, raw, image.Point{}) {
			t.Fatal("unexpected exit")
		}
		if in.CloseRequested() != (i == 0 || i == 4) || in.KeyDown(KeyW) != (i == 6) || in.KeyPressed(KeyW) != (i == 6) || in.KeyReleased(KeyW) {
			t.Errorf("sample %d: %+v", i, in)
		}
	}
}
