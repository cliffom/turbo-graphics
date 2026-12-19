package animation

import (
	"image"
	"testing"
	"time"
)

func TestGamepadFrames(t *testing.T) {
	for _, event := range []string{"disconnect", "focus"} {
		t.Run(event, func(t *testing.T) {
			var frames []Input
			loop := Loop{Update: func(in Input) bool { frames = append(frames, in); return true }}
			step := func(focus bool, raw Sample) {
				t.Helper()
				if !loop.Frame(time.Time{}, focus, raw, image.Pt(8, 8)) {
					t.Fatal("unexpected stop")
				}
			}
			idle := Sample{Pad: PadSample{Connected: true}}
			held := Sample{Down: KeyBit(KeySpace) | MouseBit(MouseLeft), Pad: PadSample{
				Connected: true, Down: ButtonBit(ButtonDPadRight) | ButtonBit(ButtonSouth) | ButtonBit(ButtonWest) | ButtonBit(ButtonRightTrigger),
				Left: Stick{1, -0.5}, Right: Stick{-1, 0.8}, LeftTrigger: 0.25, RightTrigger: 1,
			}}
			step(true, idle)
			step(true, held)
			step(true, held)
			press := frames[1]
			firstPad := press.Gamepad()
			if !press.KeyPressed(KeySpace) || !press.MousePressed(MouseLeft) || !firstPad.Pressed(ButtonSouth) || !firstPad.Down(ButtonWest) {
				t.Fatal("missing simultaneous inputs", press)
			}
			p := frames[2].Gamepad()
			x, y := p.LeftStick()
			rx, ry := p.RightStick()
			l, r := p.Triggers()
			if x != 1 || y != -.5 || rx != -1 || ry != .8 || l != .25 || r != 1 || p.pressed != 0 || p.sample.Down != held.Pad.Down {
				t.Fatal("held state", p)
			}
			if event == "focus" {
				step(false, held)
				step(false, idle)
				if len(frames) != 3 {
					t.Fatal("callback while unfocused")
				}
				step(true, held)
			} else {
				step(true, Sample{Down: held.Down})
				if !frames[3].KeyDown(KeySpace) || !frames[3].MouseDown(MouseLeft) {
					t.Fatal("disconnect interrupted keyboard or mouse")
				}
				step(true, Sample{})
				if frames[4].Gamepad() != (Gamepad{}) {
					t.Fatal("repeated release")
				}
			}
			want := Gamepad{released: held.Pad.Down}
			want.sample.Connected = event == "focus"
			want.disconnected = event == "disconnect"
			if got := frames[3].Gamepad(); got != want {
				t.Fatal("release", got, want)
			}
			for range 3 {
				step(true, held)
				if got := frames[len(frames)-1].Gamepad(); got != (Gamepad{sample: idle.Pad}) {
					t.Fatal("replayed held controls", got)
				}
			}
			step(true, idle)
			step(true, held)
			if frames[len(frames)-1].Gamepad() != firstPad || press.Gamepad() != firstPad || !firstPad.Pressed(ButtonSouth) {
				t.Fatal("lost fresh input or changed retained snapshot")
			}
		})
	}
}

func TestGamepadIndependentControls(t *testing.T) {
	var s gamepadState
	raw := PadSample{Connected: true, Left: Stick{.6, 0}, Right: Stick{0, -.9}, LeftTrigger: .3, RightTrigger: 1,
		Down: ButtonBit(ButtonRightTrigger) | ButtonBit(ButtonSouth)}
	s.filter(raw, false)
	raw.Down = 0
	raw.RightTrigger = .4
	raw.Left = Stick{.03, -.02}
	raw.LeftTrigger = 0
	s.filter(raw, false)
	raw.Down = ButtonBit(ButtonSouth) | ButtonBit(ButtonLeftTrigger) | ButtonBit(ButtonRightTrigger)
	raw.Left = Stick{.1, 0}
	raw.LeftTrigger = .8
	raw.RightTrigger = 1
	p := s.filter(raw, false)
	if p.sample.Left != raw.Left || p.sample.Right != (Stick{}) || p.sample.LeftTrigger != .8 || p.sample.RightTrigger != 0 ||
		!p.Pressed(ButtonSouth) || !p.Pressed(ButtonLeftTrigger) || p.Down(ButtonRightTrigger) {
		t.Fatal("blocked unrelated controls or rearmed a partial trigger", p)
	}
}
