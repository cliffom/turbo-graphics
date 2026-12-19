package graphics

import (
	"image"
	"testing"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/cliffom/turbo-graphics/internal/animation"
)

func padFrame(loop *animation.Loop, raw animation.PadSample) Gamepad {
	var pad Gamepad
	loop.Update = func(in animation.Input) bool { pad = Input(in).Gamepad(); return true }
	loop.Frame(time.Time{}, true, animation.Sample{Pad: raw}, image.Pt(1, 1))
	return pad
}

func TestGamepadButtons(t *testing.T) {
	var seen animation.Buttons
	for _, b := range standardButtons {
		bit := buttonBit(b)
		if bit == 0 || bit&seen != 0 {
			t.Fatalf("missing or duplicate button %d", b)
		}
		seen |= bit
	}
	if len(standardButtons) != int(ebiten.StandardGamepadButtonMax)+1 ||
		standardButtons[ebiten.StandardGamepadButtonRightBottom] != ButtonSouth ||
		standardButtons[ebiten.StandardGamepadButtonLeftTop] != ButtonDPadUp {
		t.Fatal("incomplete or incorrect standard layout")
	}
	var loop animation.Loop
	idle := animation.PadSample{Connected: true}
	padFrame(&loop, idle)
	held := animation.PadSample{Connected: true, Down: seen}
	press := padFrame(&loop, held)
	repeat := padFrame(&loop, held)
	release := padFrame(&loop, idle)
	for _, b := range standardButtons {
		if !press.Pressed(b) || !press.Down(b) || press.Released(b) ||
			repeat.Pressed(b) || !repeat.Down(b) || repeat.Released(b) ||
			!release.Released(b) || release.Down(b) || release.Pressed(b) {
			t.Errorf("bad transitions for button %d", b)
		}
	}
	if press.Down(255) || press.Pressed(255) || release.Released(255) {
		t.Fatal("accepted unknown button")
	}
}

func TestGamepadSelection(t *testing.T) {
	var s gamepadReader
	var loop animation.Loop
	const (
		unmapped ebiten.GamepadID = iota
		second
		first
	)
	mapped := func(id ebiten.GamepadID) bool { return id != unmapped }
	step := func(ids ...ebiten.GamepadID) Gamepad {
		connected := s.selectPad(loop.Connected(), ids, mapped)
		return padFrame(&loop, animation.PadSample{Connected: connected, Down: buttonBit(ButtonStart)})
	}
	if step(unmapped) != (Gamepad{}) || !step(unmapped, first).Connected() || s.id != first {
		t.Fatal("failed to find first mapped controller")
	}
	if p := step(second, first); !p.Connected() || p.Down(ButtonStart) || s.id != first {
		t.Fatal("new controller stole input or held Start leaked", p)
	}
	padFrame(&loop, animation.PadSample{Connected: true})
	if !step(second, first).Pressed(ButtonStart) {
		t.Fatal("missed Start after release")
	}
	if p := step(second); p.Connected() || !p.Released(ButtonStart) {
		t.Fatal("replacement hid disconnect", p)
	}
	if p := step(second); !p.Connected() || p.Down(ButtonStart) || p.Released(ButtonStart) || s.id != second {
		t.Fatal("replacement did not start neutral", p)
	}
	mapped = func(ebiten.GamepadID) bool { return false }
	if p := step(second); !p.Disconnected() || p.Connected() {
		t.Fatal("kept a controller after losing its mapping")
	}
}

// Compare the same keyboard and mouse scan with discovery disabled, with
// no devices, and with a supplied standard pad. The last case excludes
// device I/O and measures selection and filtering of an already sampled pad.
func BenchmarkGamepad(b *testing.B) {
	for _, mode := range []string{"Skip", "NoDevice", "MappedSample"} {
		b.Run(mode, func(b *testing.B) {
			var loop animation.Loop
			var s gamepadReader
			size := image.Pt(640, 480)
			ids := []ebiten.GamepadID{0}
			mapped := func(ebiten.GamepadID) bool { return true }
			b.ReportAllocs()
			for b.Loop() {
				raw := readControls(false)
				switch mode {
				case "NoDevice":
					raw.Pad = s.read(loop.Connected())
				case "MappedSample":
					raw.Pad = animation.PadSample{
						Connected: s.selectPad(loop.Connected(), ids, mapped),
						Down:      buttonBit(ButtonSouth), Left: animation.Stick{X: .8},
					}
				}
				loop.Frame(time.Time{}, true, raw, size)
			}
		})
	}
}
