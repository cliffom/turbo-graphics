package graphicstest_test

import (
	"runtime"
	"testing"
	"time"

	graphics "github.com/cliffom/turbo-graphics"
	"github.com/cliffom/turbo-graphics/graphicstest"
)

// Capture a real update after connecting the controller at rest. Keep setup,
// sample conversion and scheduling outside the accessor measurements.
func activeInput(t testing.TB) graphics.Input {
	t.Helper()
	var latest graphics.Input
	d := fixed(t, canvas(t), func(in graphics.Input) bool { latest = in; return true }, func() {})
	start := time.Unix(1, 0)
	d.Frame(start, graphicstest.Sample{Connected: true})
	d.Frame(start.Add(17*time.Millisecond), graphicstest.Sample{
		Keys:   []graphics.Key{graphics.KeyD, graphics.KeySpace},
		MouseX: 45, MouseY: 23, MouseButtons: []graphics.MouseButton{graphics.MouseLeft},
		Connected: true, Buttons: []graphics.GamepadButton{graphics.ButtonEast, graphics.ButtonRightShoulder},
		LeftX: .75, LeftY: -.5, RightX: -.25, RightY: .5, LeftTrigger: .25, RightTrigger: .8,
	})
	active := latest
	d.Frame(start.Add(34*time.Millisecond), graphicstest.Sample{})
	d.Reset(start)
	return active
}

// Map alternatives from several devices as a game would once per tick.
type actions struct {
	aimX, aimY               int
	left, right              bool
	jump, dash, use          bool
	pause, menu, interrupted bool
}

func mapActions(in graphics.Input) actions {
	pad := in.Gamepad()
	x, _ := pad.LeftStick()
	mx, my, inside := in.MousePosition()
	return actions{
		aimX: mx, aimY: my,
		left:        in.KeyDown(graphics.KeyA) || in.KeyDown(graphics.KeyLeft) || pad.Down(graphics.ButtonDPadLeft) || x < -.4,
		right:       in.KeyDown(graphics.KeyD) || in.KeyDown(graphics.KeyRight) || pad.Down(graphics.ButtonDPadRight) || x > .4,
		jump:        in.KeyPressed(graphics.KeySpace) || pad.Pressed(graphics.ButtonSouth),
		dash:        in.KeyPressed(graphics.KeyShiftLeft) || pad.Pressed(graphics.ButtonEast) || inside && in.MousePressed(graphics.MouseRight),
		use:         in.KeyDown(graphics.KeyE) || inside && in.MouseDown(graphics.MouseLeft) || pad.Down(graphics.ButtonRightShoulder),
		pause:       in.KeyPressed(graphics.KeyP) || pad.Pressed(graphics.ButtonStart),
		menu:        in.KeyPressed(graphics.KeyTab) || pad.Pressed(graphics.ButtonBack),
		interrupted: in.Interrupted() || pad.Disconnected(),
	}
}

func TestRetainedInput(t *testing.T) {
	// Query a temporary value after release, disconnect and reset.
	if !activeInput(t).Gamepad().Down(graphics.ButtonRightShoulder) {
		t.Fatal("lost held button on retained snapshot")
	}
	in := activeInput(t)
	want := actions{aimX: 45, aimY: 23, right: true, jump: true, dash: true, use: true}
	if got := mapActions(in); got != want {
		t.Fatalf("retained actions = %+v, want %+v", got, want)
	}
	if n := testing.AllocsPerRun(100, func() {
		if mapActions(in) != want {
			t.Fatal("input changed between reads")
		}
	}); n != 0 {
		t.Fatalf("mapping allocated %g times per tick", n)
	}
}

func BenchmarkInput(b *testing.B) {
	for _, tc := range []struct {
		name string
		in   graphics.Input
	}{
		{"Neutral", graphics.Input{}},
		{"Active", activeInput(b)},
	} {
		in := tc.in
		b.Run(tc.name+"/Keyboard", func(b *testing.B) {
			var keys [4]bool
			b.ReportAllocs()
			for b.Loop() {
				keys = [4]bool{in.KeyDown(graphics.KeyA), in.KeyDown(graphics.KeyD),
					in.KeyPressed(graphics.KeySpace), in.KeyPressed(graphics.KeyP)}
			}
			runtime.KeepAlive(keys)
		})
		b.Run(tc.name+"/Mouse", func(b *testing.B) {
			var x, y int
			var inside, down, pressed bool
			b.ReportAllocs()
			for b.Loop() {
				x, y, inside = in.MousePosition()
				down, pressed = in.MouseDown(graphics.MouseLeft), in.MousePressed(graphics.MouseRight)
			}
			runtime.KeepAlive([2]int{x, y})
			runtime.KeepAlive([3]bool{inside, down, pressed})
		})
		b.Run(tc.name+"/Buttons", func(b *testing.B) {
			var buttons [4]bool
			b.ReportAllocs()
			for b.Loop() {
				pad := in.Gamepad()
				buttons = [4]bool{pad.Down(graphics.ButtonRightShoulder), pad.Pressed(graphics.ButtonEast),
					pad.Released(graphics.ButtonSouth), pad.Connected()}
			}
			runtime.KeepAlive(buttons)
		})
		b.Run(tc.name+"/Analog", func(b *testing.B) {
			var axes [6]float64
			b.ReportAllocs()
			for b.Loop() {
				pad := in.Gamepad()
				axes[0], axes[1] = pad.LeftStick()
				axes[2], axes[3] = pad.RightStick()
				axes[4], axes[5] = pad.Triggers()
			}
			runtime.KeepAlive(axes)
		})
		b.Run(tc.name+"/Combined", func(b *testing.B) {
			var got actions
			b.ReportAllocs()
			for b.Loop() {
				got = mapActions(in)
			}
			runtime.KeepAlive(got)
		})
	}
}
