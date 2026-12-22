package graphicstest_test

import (
	"testing"
	"time"

	graphics "github.com/cliffom/turbo-graphics"
	"github.com/cliffom/turbo-graphics/graphicstest"
)

func TestNewFixed(t *testing.T) {
	c := canvas(t)
	update, draw := func(graphics.Input) bool { return true }, func() {}
	for _, hz := range []int{-1, 0, 1, 240, 241} {
		_, err := graphicstest.NewFixed(c, hz, update, draw)
		if (err == nil) != (hz == 1 || hz == 240) {
			t.Errorf("rate %d: %v", hz, err)
		}
	}
	for _, invalid := range []*graphics.Canvas{nil, {}} {
		if _, err := graphicstest.NewFixed(invalid, 60, update, draw); err == nil {
			t.Error("accepted uninitialized canvas")
		}
	}
	if _, err := graphicstest.NewFixed(c, 60, nil, draw); err == nil {
		t.Error("accepted nil update")
	}
	if _, err := graphicstest.NewFixed(c, 60, update, nil); err == nil {
		t.Error("accepted nil draw")
	}
}

func TestCadence(t *testing.T) {
	for _, hz := range []int{30, 60, 75, 90, 120, 144, 165} {
		updates, draws := 0, 0
		d := fixed(t, canvas(t), func(graphics.Input) bool { updates++; return true }, func() { draws++ })
		for i, now := range schedule(hz) {
			if !d.Frame(now, graphicstest.Sample{}) || updates != i*60/hz || draws != min(i, i*60/hz) {
				t.Fatalf("%d Hz frame %d: %d updates, %d draws", hz, i, updates, draws)
			}
		}
	}
}

func TestBufferedInput(t *testing.T) {
	c := canvas(t)
	c.Pixel(0, 0, graphics.Red)
	var ticks []graphics.Input
	draws := 0
	d := fixed(t, c, func(in graphics.Input) bool {
		ticks = append(ticks, in)
		return true
	}, func() { draws++; c.Pixel(0, 0, graphics.Blue) })
	var start time.Time
	d.Frame(start, graphicstest.Sample{Connected: true})
	d.Frame(start.Add(5*time.Millisecond), graphicstest.Sample{
		Keys:      []graphics.Key{graphics.KeyShiftLeft, graphics.KeyLeft},
		Connected: true, Buttons: []graphics.GamepadButton{graphics.ButtonEast, graphics.ButtonDPadLeft},
	})
	d.Frame(start.Add(8*time.Millisecond), graphicstest.Sample{
		Keys: []graphics.Key{graphics.KeySpace, graphics.KeyM}, MouseButtons: []graphics.MouseButton{graphics.MouseLeft},
		Connected: true, Buttons: []graphics.GamepadButton{graphics.ButtonSouth, graphics.ButtonWest},
	})
	if len(ticks) != 0 || draws != 0 || c.GetPixel(0, 0) != graphics.Red {
		t.Fatal("early frame changed the initial picture or advanced the game")
	}
	d.Frame(start.Add(34*time.Millisecond), graphicstest.Sample{
		Keys: []graphics.Key{graphics.KeyRight}, MouseX: 319.5, MouseY: 179, MouseButtons: []graphics.MouseButton{graphics.MouseRight},
		Connected: true, Buttons: []graphics.GamepadButton{graphics.ButtonDPadRight},
		LeftX: .5, LeftY: -1, RightX: -.25, RightY: .75, LeftTrigger: .2, RightTrigger: .9,
	})
	if len(ticks) != 2 || draws != 1 || c.GetPixel(0, 0) != graphics.Blue {
		t.Fatalf("got %d ticks and %d draws", len(ticks), draws)
	}
	for i, in := range ticks {
		first := i == 0
		p := in.Gamepad()
		for _, k := range []graphics.Key{graphics.KeyShiftLeft, graphics.KeyLeft, graphics.KeySpace, graphics.KeyM} {
			if in.KeyDown(k) || in.KeyPressed(k) != first || in.KeyReleased(k) != first {
				t.Errorf("tick %d: key %d tap", i, k)
			}
		}
		for _, b := range []graphics.GamepadButton{graphics.ButtonEast, graphics.ButtonDPadLeft, graphics.ButtonSouth, graphics.ButtonWest} {
			if p.Down(b) || p.Pressed(b) != first || p.Released(b) != first {
				t.Errorf("tick %d: button %d tap", i, b)
			}
		}
		if in.MouseDown(graphics.MouseLeft) || in.MousePressed(graphics.MouseLeft) != first || in.MouseReleased(graphics.MouseLeft) != first {
			t.Errorf("tick %d: mouse tap", i)
		}
		x, y, inside := in.MousePosition()
		lx, ly := p.LeftStick()
		rx, ry := p.RightStick()
		l, r := p.Triggers()
		if !in.KeyDown(graphics.KeyRight) || in.KeyPressed(graphics.KeyRight) != first ||
			!in.MouseDown(graphics.MouseRight) || in.MousePressed(graphics.MouseRight) != first ||
			!p.Down(graphics.ButtonDPadRight) || p.Pressed(graphics.ButtonDPadRight) != first ||
			!inside || x != 319 || y != 179 || lx != .5 || ly != -1 || rx != -.25 || ry != .75 || l != .2 || r != .9 {
			t.Errorf("tick %d: wrong held state or position: %+v", i, in)
		}
	}
}

func TestReconnect(t *testing.T) {
	var ticks []graphics.Input
	d := fixed(t, canvas(t), func(in graphics.Input) bool { ticks = append(ticks, in); return true }, func() {})
	start := time.Unix(1, 0)
	pad := graphicstest.Sample{Connected: true}
	d.Frame(start, pad)
	d.Frame(start.Add(8*time.Millisecond), graphicstest.Sample{})
	pad.Buttons = []graphics.GamepadButton{graphics.ButtonSouth}
	pad.LeftX = 1
	d.Frame(start.Add(17*time.Millisecond), pad)
	pad.Keys = []graphics.Key{graphics.KeyEnter}
	d.Frame(start.Add(34*time.Millisecond), pad)
	if len(ticks) != 2 || !ticks[1].KeyPressed(graphics.KeyEnter) {
		t.Fatal("lost keyboard input after reconnect", ticks)
	}
	for i, in := range ticks {
		p := in.Gamepad()
		x, _ := p.LeftStick()
		if !p.Connected() || p.Disconnected() != (i == 0) || p.Down(graphics.ButtonSouth) || x != 0 || in.Interrupted() {
			t.Errorf("tick %d: %+v", i, in)
		}
	}
}

func TestInterruption(t *testing.T) {
	for _, event := range []string{"Focus", "Gap"} {
		t.Run(event, func(t *testing.T) {
			var ticks []graphics.Input
			draws := 0
			d := fixed(t, canvas(t), func(in graphics.Input) bool { ticks = append(ticks, in); return true }, func() { draws++ })
			start := time.Unix(1, 0)
			d.Frame(start, graphicstest.Sample{})
			now := start.Add(250 * time.Millisecond)
			held := graphicstest.Sample{Keys: []graphics.Key{graphics.KeySpace}}
			d.Frame(now, held)
			if len(ticks) != 15 || draws != 1 {
				t.Fatal("at cutoff", len(ticks), draws)
			}
			for i, in := range ticks {
				if in.Interrupted() || !in.KeyDown(graphics.KeySpace) || in.KeyPressed(graphics.KeySpace) != (i == 0) {
					t.Fatalf("at cutoff, tick %d: %+v", i, in)
				}
			}
			now = now.Add(8 * time.Millisecond)
			d.Frame(now, graphicstest.Sample{Keys: []graphics.Key{graphics.KeyH, graphics.KeyM}})
			if event == "Focus" {
				d.Frame(now.Add(time.Millisecond), graphicstest.Sample{Unfocused: true})
				now = now.Add(2 * time.Millisecond)
			} else {
				now = now.Add(250*time.Millisecond + time.Nanosecond)
			}
			held.Keys = append(held.Keys, graphics.KeyEnter)
			d.Frame(now, held)
			d.Frame(now.Add(10*time.Millisecond), held)
			if len(ticks) != 16 || draws != 2 || !ticks[15].Interrupted() || !ticks[15].KeyReleased(graphics.KeySpace) {
				t.Fatal("expected one interruption and no backlog", ticks[15:], draws)
			}
			d.Frame(now.Add(17*time.Millisecond), held)
			d.Frame(now.Add(34*time.Millisecond), graphicstest.Sample{Keys: held.Keys[:1]})
			d.Frame(now.Add(51*time.Millisecond), held)
			if len(ticks) != 19 || draws != 5 {
				t.Fatal(len(ticks), draws)
			}
			for i, in := range ticks[15:] {
				if in.Interrupted() != (i == 0) || in.KeyDown(graphics.KeySpace) || in.KeyPressed(graphics.KeyEnter) != (i == 3) ||
					in.KeyPressed(graphics.KeyM) || in.KeyReleased(graphics.KeyM) || in.KeyPressed(graphics.KeyH) {
					t.Errorf("tick %d: stale or blocked controls: %+v", i, in)
				}
			}
		})
	}
}

func TestResetAndStop(t *testing.T) {
	var ticks []graphics.Input
	draws := 0
	c := canvas(t)
	d := fixed(t, c, func(in graphics.Input) bool { ticks = append(ticks, in); return len(ticks) != 2 }, func() { draws++ })
	other := fixed(t, canvas(t), func(graphics.Input) bool { return true }, func() {})
	var start time.Time
	held := graphicstest.Sample{Keys: []graphics.Key{graphics.KeySpace}, Connected: true}
	d.Frame(start, held)
	other.Frame(start, graphicstest.Sample{})
	if d.Frame(start.Add(50*time.Millisecond), held) || d.Frame(start.Add(time.Second), held) || len(ticks) != 2 || draws != 0 {
		t.Fatal("failed to stop during batch", len(ticks), draws)
	}
	if !other.Frame(start.Add(time.Second), graphicstest.Sample{}) {
		t.Fatal("stopped another driver")
	}
	c.Pixel(0, 0, graphics.Red)
	d.Reset(start)
	if !d.Frame(start.Add(12*time.Millisecond), held) {
		t.Fatal("reset did not restart")
	}
	d.Frame(start.Add(13*time.Millisecond), graphicstest.Sample{Unfocused: true})
	d.Reset(start)
	d.Frame(start.Add(8*time.Millisecond), graphicstest.Sample{})
	if len(ticks) != 2 || draws != 0 || c.GetPixel(0, 0) != graphics.Red {
		t.Fatal("reset changed picture or retained clock credit")
	}
	d.Frame(start.Add(17*time.Millisecond), graphicstest.Sample{})
	if len(ticks) != 3 || draws != 1 || ticks[2].Interrupted() || ticks[2].KeyReleased(graphics.KeySpace) ||
		ticks[2].KeyPressed(graphics.KeySpace) || ticks[2].Gamepad() != (graphics.Gamepad{}) {
		t.Fatal("input carried across reset", ticks)
	}
}

func TestReuseAllocations(t *testing.T) {
	held := graphicstest.Sample{
		Keys: []graphics.Key{graphics.KeySpace}, MouseButtons: []graphics.MouseButton{graphics.MouseLeft},
		Connected: true, Buttons: []graphics.GamepadButton{graphics.ButtonSouth}, RightTrigger: 1,
	}
	for _, hz := range []int{30, 60, 120} {
		times := schedule(hz)
		var ticks, draws int
		d := fixed(t, canvas(t), func(graphics.Input) bool { ticks++; return true }, func() { draws++ })
		allocs := testing.AllocsPerRun(5, func() {
			ticks, draws = 0, 0
			d.Reset(times[0])
			for _, now := range times[1:] {
				d.Frame(now, held)
			}
		})
		if allocs != 0 || ticks != 180 || draws != 3*min(60, hz) {
			t.Fatalf("%d Hz: %d ticks, %d draws, %g allocations", hz, ticks, draws, allocs)
		}
	}
}

func TestInitialFocusAndDrag(t *testing.T) {
	var ticks []graphics.Input
	d := fixed(t, canvas(t), func(in graphics.Input) bool {
		ticks = append(ticks, in)
		return true
	}, func() {})
	start := time.Unix(1, 0)
	d.Frame(start.Add(-time.Second), graphicstest.Sample{Unfocused: true})
	click := graphicstest.Sample{MouseButtons: []graphics.MouseButton{graphics.MouseLeft}}
	d.Frame(start, click)
	d.Frame(start.Add(17*time.Millisecond), click)
	if len(ticks) != 1 || ticks[0].Interrupted() || ticks[0].MouseDown(graphics.MouseLeft) {
		t.Fatal("initial focus click reached the game", ticks)
	}
	d.Frame(start.Add(20*time.Millisecond), graphicstest.Sample{})
	click.MouseX = -.5
	d.Frame(start.Add(23*time.Millisecond), click)
	click.MouseX = 12
	d.Frame(start.Add(34*time.Millisecond), click)
	if len(ticks) != 2 || ticks[1].MouseDown(graphics.MouseLeft) || ticks[1].MousePressed(graphics.MouseLeft) {
		t.Fatal("press outside started a drag", ticks)
	}
	d.Frame(start.Add(40*time.Millisecond), graphicstest.Sample{})
	d.Frame(start.Add(50*time.Millisecond), click)
	click.MouseY = 180
	d.Frame(start.Add(67*time.Millisecond), click)
	if len(ticks) != 4 || !ticks[2].MousePressed(graphics.MouseLeft) || !ticks[3].MouseDown(graphics.MouseLeft) {
		t.Fatal("drag lost on exit", ticks)
	}
	if _, _, inside := ticks[3].MousePosition(); inside {
		t.Fatal("pointer at canvas height reported inside")
	}
}

func TestUnknownControls(t *testing.T) {
	var got graphics.Input
	d := fixed(t, canvas(t), func(in graphics.Input) bool { got = in; return true }, func() {})
	start := time.Unix(1, 0)
	d.Frame(start, graphicstest.Sample{Connected: true})
	if !d.Frame(start.Add(17*time.Millisecond), graphicstest.Sample{
		Keys: []graphics.Key{graphics.Key9 + 1, 255}, MouseButtons: []graphics.MouseButton{255},
		Connected: true, Buttons: []graphics.GamepadButton{255},
	}) || !got.Gamepad().Connected() || got.KeyDown(255) || got.MouseDown(255) || got.Gamepad().Down(255) {
		t.Fatal("invalid controls changed or stopped the frame", got)
	}
}

// A shallow copy must never split input history from the clock it drives.
func TestFixedCopy(t *testing.T) {
	var ticks []graphics.Input
	d := fixed(t, canvas(t), func(in graphics.Input) bool {
		ticks = append(ticks, in)
		return false
	}, func() { t.Fatal("draw after stop") })
	alias := *d
	start := time.Unix(1, 0)
	d.Reset(start)
	alias.Frame(start.Add(5*time.Millisecond), graphicstest.Sample{Keys: []graphics.Key{graphics.KeySpace}})
	if d.Frame(start.Add(17*time.Millisecond), graphicstest.Sample{}) || alias.Frame(start.Add(34*time.Millisecond), graphicstest.Sample{}) ||
		len(ticks) != 1 || !ticks[0].KeyPressed(graphics.KeySpace) || !ticks[0].KeyReleased(graphics.KeySpace) {
		t.Fatal("driver copy lost input or stop state", ticks)
	}
}

func TestCloseRequested(t *testing.T) {
	var ticks []graphics.Input
	draws := 0
	d := fixed(t, canvas(t), func(in graphics.Input) bool {
		ticks = append(ticks, in)
		return !in.KeyPressed(graphics.KeyY)
	}, func() { draws++ })
	var start time.Time
	frame := func(ms int, s graphicstest.Sample) bool {
		return d.Frame(start.Add(time.Duration(ms)*time.Millisecond), s)
	}
	closeEvent := graphicstest.Sample{CloseRequested: true}
	d.Reset(start)
	frame(5, closeEvent)
	frame(8, closeEvent)
	frame(50, graphicstest.Sample{})
	if len(ticks) != 3 || !ticks[0].CloseRequested() || ticks[1].CloseRequested() || ticks[2].CloseRequested() || draws != 1 {
		t.Fatalf("buffered request: %d draws, ticks %+v", draws, ticks)
	}
	frame(55, graphicstest.Sample{Unfocused: true, CloseRequested: true})
	frame(60, graphicstest.Sample{Unfocused: true})
	frame(90, graphicstest.Sample{})
	if len(ticks) != 4 || !ticks[3].Interrupted() || !ticks[3].CloseRequested() {
		t.Fatal("lost background request")
	}
	frame(95, closeEvent)
	d.Reset(start)
	frame(17, graphicstest.Sample{})
	if len(ticks) != 5 || ticks[4].CloseRequested() {
		t.Fatal("reset retained close request")
	}
	frame(20, closeEvent)
	if frame(100, graphicstest.Sample{Keys: []graphics.Key{graphics.KeyY}}) || len(ticks) != 6 || !ticks[5].CloseRequested() || draws != 3 {
		t.Fatal("confirmation should skip remaining updates and draw")
	}
}
