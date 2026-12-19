package animation

import (
	"image"
	"testing"
	"time"
)

type fixedTrial struct {
	loop  Loop
	ticks []Input
	draws int
}

func newFixedTrial(t *testing.T) *fixedTrial {
	t.Helper()
	f := new(fixedTrial)
	loop, err := NewFixed(60, func(in Input) bool { f.ticks = append(f.ticks, in); return true }, func() { f.draws++ })
	if err != nil {
		t.Fatal(err)
	}
	f.loop = loop
	return f
}

func (f *fixedTrial) frame(t *testing.T, at time.Duration, raw Sample) {
	t.Helper()
	if !f.loop.Frame(time.Unix(0, int64(at)), true, raw, image.Pt(480, 360)) {
		t.Fatal("stopped unexpectedly")
	}
}

func TestFixedGamepadReconnect(t *testing.T) {
	f := newFixedTrial(t)
	idle := Sample{Pad: PadSample{Connected: true}}
	held := Sample{Pad: PadSample{Connected: true, Down: ButtonBit(ButtonEast), Left: Stick{1, 0}}}
	f.frame(t, 0, idle)
	f.frame(t, time.Second/60, held)
	f.frame(t, 3*time.Second/120, Sample{})
	f.frame(t, 4*time.Second/120, held)
	f.frame(t, 100*time.Millisecond, held)
	if len(f.ticks) != 6 {
		t.Fatal(len(f.ticks))
	}
	for i, in := range f.ticks {
		p := in.Gamepad()
		if !p.Connected() || p.Disconnected() != (i == 1) || p.Released(ButtonEast) != (i == 1) || p.Down(ButtonEast) != (i == 0) ||
			p.Pressed(ButtonEast) != (i == 0) || (i > 0 && p.sample.Left != (Stick{})) || in.Interrupted() {
			t.Fatalf("tick %d: %+v", i, in)
		}
	}
}

func TestFixedInterruption(t *testing.T) {
	for _, focusLoss := range []bool{true, false} {
		f := newFixedTrial(t)
		idle := Sample{Pad: PadSample{Connected: true}}
		held := Sample{Down: KeyBit(KeyA) | MouseBit(MouseLeft), Pad: PadSample{Connected: true, Down: ButtonBit(ButtonSouth)}}
		stale := Sample{Down: KeyBit(KeyP) | MouseBit(MouseRight), Pad: PadSample{Connected: true, Down: ButtonBit(ButtonStart), Left: Stick{1, 0}}}
		f.frame(t, 0, idle)
		f.frame(t, 17*time.Millisecond, held)
		f.frame(t, 24*time.Millisecond, stale)
		at := time.Hour
		if focusLoss {
			if !f.loop.Frame(time.Time{}, false, Sample{}, image.Pt(480, 360)) {
				t.Fatal("stopped while unfocused")
			}
			at = 26 * time.Millisecond
		}
		f.frame(t, at, stale)
		f.frame(t, at+10*time.Millisecond, stale)
		if len(f.ticks) != 2 || f.draws != 2 {
			t.Fatal("burst or lost interruption", len(f.ticks), f.draws)
		}
		f.frame(t, at+50*time.Millisecond, stale)
		if len(f.ticks) != 5 {
			t.Fatal(len(f.ticks))
		}
		for i, in := range f.ticks[1:] {
			if in.Interrupted() != (i == 0) || in.down|in.pressed != 0 || in.pad.sample.Down|in.pad.pressed != 0 || in.pad.sample.Left != (Stick{}) ||
				(i == 0 && (in.released != held.Down || in.pad.released != held.Pad.Down)) || (i > 0 && (in.released != 0 || in.pad.released != 0)) {
				t.Fatalf("focus loss=%t, tick %d: %+v", focusLoss, i, in)
			}
		}
		f.frame(t, at+55*time.Millisecond, idle)
		f.frame(t, at+67*time.Millisecond, stale)
		if in := f.ticks[5]; in.pressed != stale.Down || in.pad.pressed != stale.Pad.Down {
			t.Fatal("lost fresh controls", in)
		}
	}
}
