package graphics

import (
	"errors"
	"image"
	"testing"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/cliffom/turbo-graphics/internal/animation"
)

func TestControls(t *testing.T) {
	var seen animation.Controls
	for key := range keyCodes {
		bit := keyBit(Key(key))
		if bit == 0 || seen&bit != 0 {
			t.Fatal("missing or overlapping key", key)
		}
		seen |= bit
	}
	for button := range mouseCodes {
		bit := mouseBit(MouseButton(button))
		if bit == 0 || seen&bit != 0 {
			t.Fatal("missing or overlapping button", button)
		}
		seen |= bit
	}
	var in Input
	loop := animation.Loop{Update: func(i animation.Input) bool { in = Input(i); return true }}
	loop.Frame(time.Time{}, true, animation.Sample{Down: seen &^ keyBit(keyEscape)}, image.Pt(1, 1))
	if !in.KeyDown(KeySpace) || !in.MouseDown(MouseRight) || in.KeyDown(255) || in.MouseDown(255) {
		t.Fatal("unknown input accepted")
	}
}

func TestFocusedFrames(t *testing.T) {
	var frames []Input
	c, err := New(10, 10)
	if err != nil {
		t.Fatal(err)
	}
	w := window{canvas: *c, loop: animation.Loop{Update: wrapUpdate(func(in Input) bool {
		frames = append(frames, in)
		return true
	})}}
	step := func(focus bool, raw animation.Controls) {
		t.Helper()
		if err := w.advance(time.Time{}, focus, animation.Sample{Down: raw, X: 2, Y: 3}); err != nil {
			t.Fatal(err)
		}
	}
	held := keyBit(KeyRight) | mouseBit(MouseLeft)
	step(true, held)
	step(true, held)
	if !frames[0].KeyPressed(KeyRight) || !frames[1].KeyDown(KeyRight) || frames[1].KeyPressed(KeyRight) {
		t.Fatal(frames)
	}
	background := held | keyBit(keyEscape) | keyBit(KeySpace) | mouseBit(MouseRight)
	for range 100 {
		step(false, background)
	}
	step(true, background)
	step(true, background)
	if len(frames) != 4 || !frames[2].KeyReleased(KeyRight) || !frames[2].MouseReleased(MouseLeft) ||
		frames[2].KeyDown(KeyRight) || frames[2].MouseDown(MouseLeft) || frames[2].KeyDown(KeySpace) || frames[2].MouseDown(MouseRight) ||
		frames[3].KeyDown(KeySpace) || frames[3].MouseDown(MouseRight) || frames[3].KeyDown(KeyRight) || frames[3].MouseDown(MouseLeft) ||
		frames[3].KeyReleased(KeyRight) || frames[3].MouseReleased(MouseLeft) {
		t.Fatal("input replayed on resume", frames)
	}
	step(true, 0)
	step(true, held)
	if !frames[5].KeyPressed(KeyRight) || !frames[5].MousePressed(MouseLeft) {
		t.Fatal("new press suppressed", frames)
	}
	if err := w.advance(time.Time{}, true, animation.Sample{Down: keyBit(keyEscape)}); !errors.Is(err, ebiten.Termination) || len(frames) != 6 {
		t.Fatal("Escape did not stop before callback", err, frames)
	}
	if err := w.advance(time.Time{}, true, animation.Sample{}); !errors.Is(err, ebiten.Termination) || len(frames) != 6 {
		t.Fatal("callback after Escape", err, frames)
	}
	w = window{canvas: *c}
	step(false, keyBit(keyEscape))
	step(true, 0)
	if err := w.advance(time.Time{}, true, animation.Sample{Down: keyBit(keyEscape)}); !errors.Is(err, ebiten.Termination) {
		t.Fatal("static Escape", err)
	}
}

func TestInitialFocus(t *testing.T) {
	var frames []Input
	w := window{canvas: *artCanvas(t, 2, 2)}
	w.loop.Update = wrapUpdate(func(in Input) bool { frames = append(frames, in); return true })
	for _, focused := range []bool{false, true, false, true, true} {
		if err := w.advance(time.Time{}, focused, animation.Sample{Down: mouseBit(MouseLeft)}); err != nil {
			t.Fatal(err)
		}
	}
	if len(frames) != 3 || frames[0].Interrupted() || !frames[1].Interrupted() || frames[2].Interrupted() {
		t.Fatal("expected an interruption only on return", frames)
	}
	for _, in := range frames {
		if in.MouseDown(MouseLeft) || in.MousePressed(MouseLeft) {
			t.Fatal("accepted focus click", in)
		}
	}
}
