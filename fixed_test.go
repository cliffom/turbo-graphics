package graphics

import (
	"errors"
	"image"
	"math"
	"testing"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/cliffom/turbo-graphics/internal/animation"
)

func TestAnimateFixedValidation(t *testing.T) {
	c := artCanvas(t, 2, 2)
	update, draw := func(Input) bool { return true }, func() {}
	for _, hz := range []int{math.MinInt, -1, 0, animation.MaxUpdateRate + 1, math.MaxInt} {
		if c.AnimateFixed(hz, update, draw, WindowOptions{}) == nil {
			t.Errorf("accepted %d Hz", hz)
		}
	}
	if c.AnimateFixed(60, nil, draw, WindowOptions{}) == nil ||
		c.AnimateFixed(60, update, nil, WindowOptions{}) == nil ||
		c.AnimateFixed(60, update, draw, WindowOptions{InitialScale: -1}) == nil ||
		(&Canvas{}).AnimateFixed(60, update, draw, WindowOptions{}) == nil || displayStarted.Load() {
		t.Fatal("invalid animation started the display")
	}
}

type fixedTrial struct {
	window
	ticks []Input
	draws int
	draw  func()
}

func newFixedTrial(t *testing.T) *fixedTrial {
	t.Helper()
	f := new(fixedTrial)
	f.canvas = *artCanvas(t, 480, 360)
	f.options = WindowOptions{IntegerScale: true, InitialScale: 2}
	f.Layout(960, 720)
	update := func(in Input) bool { f.ticks = append(f.ticks, in); return true }
	loop, err := animation.NewFixed(60, wrapUpdate(update), func() {
		f.draws++
		if f.draw != nil {
			f.draw()
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	f.loop = loop
	return f
}

func (f *fixedTrial) frame(t *testing.T, at time.Duration, raw animation.Sample) {
	t.Helper()
	now := time.Unix(0, int64(at))
	if err := f.advance(now, true, raw); err != nil {
		t.Fatal(err)
	}
}

func TestFixedTransitions(t *testing.T) {
	f := newFixedTrial(t)
	idle := animation.Sample{Pad: animation.PadSample{Connected: true}}
	tap := animation.Sample{Down: keyBit(KeySpace) | mouseBit(MouseLeft), Pad: animation.PadSample{Connected: true, Down: buttonBit(ButtonSouth)}}
	held := animation.Sample{Down: keyBit(KeyRight) | mouseBit(MouseRight), X: 959, Y: 719,
		Pad: animation.PadSample{Connected: true, Down: buttonBit(ButtonWest), Left: animation.Stick{X: .7}, RightTrigger: .8}}
	f.frame(t, 0, idle)
	f.frame(t, 4*time.Millisecond, tap)
	f.frame(t, 8*time.Millisecond, idle)
	f.frame(t, 50*time.Millisecond, held)
	if len(f.ticks) != 3 || f.draws != 1 {
		t.Fatal(len(f.ticks), f.draws)
	}
	for i, in := range f.ticks {
		first := i == 0
		p := in.Gamepad()
		lx, ly := p.LeftStick()
		_, pressure := p.Triggers()
		if in.KeyPressed(KeySpace) != first || in.KeyReleased(KeySpace) != first || in.KeyDown(KeySpace) ||
			in.MousePressed(MouseLeft) != first || in.MouseReleased(MouseLeft) != first || in.MouseDown(MouseLeft) ||
			p.Pressed(ButtonSouth) != first || p.Released(ButtonSouth) != first || p.Down(ButtonSouth) {
			t.Fatalf("tap on tick %d: %+v", i, in)
		}
		x, y, ok := in.MousePosition()
		if !ok || x != 479 || y != 359 || !in.KeyDown(KeyRight) || !in.MouseDown(MouseRight) || !p.Down(ButtonWest) ||
			in.KeyPressed(KeyRight) != first || in.MousePressed(MouseRight) != first || p.Pressed(ButtonWest) != first ||
			lx != held.Pad.Left.X || ly != held.Pad.Left.Y || pressure != held.Pad.RightTrigger {
			t.Fatalf("held input on tick %d: %+v", i, in)
		}
	}
	f.frame(t, 58*time.Millisecond, idle)
	f.frame(t, 67*time.Millisecond, held)
	in := f.ticks[3]
	if !in.KeyPressed(KeyRight) || !in.KeyReleased(KeyRight) ||
		!in.MousePressed(MouseRight) || !in.MouseReleased(MouseRight) ||
		!in.Gamepad().Pressed(ButtonWest) || !in.Gamepad().Released(ButtonWest) {
		t.Fatal("lost re-press", in)
	}
}

func TestFixedWindowPacing(t *testing.T) {
	for _, fps := range []int{0, 30, 60, 120} {
		f := newFixedTrial(t)
		f.options.MaxFPS = fps
		var now time.Time
		clock := func() time.Time { return now }
		sleep := func(d time.Duration) { now = now.Add(d) }
		frame := func(focused bool, raw animation.Sample) {
			t.Helper()
			if err := f.advance(f.frameTime(focused, clock, sleep), focused, raw); err != nil {
				t.Fatal(err)
			}
		}
		idle := animation.Sample{Pad: animation.PadSample{Connected: true}}
		frame(true, idle)
		// The uncapped backend supplies 120 samples per second.
		rate := fps
		if rate == 0 {
			rate = 120
		}
		for i := 1; i <= 4*rate; i++ {
			now = now.Add((time.Second + 119) / 120)
			raw := idle
			if i == 1 {
				raw.Down = keyBit(KeySpace)
				raw.Pad.Down = buttonBit(ButtonSouth)
			}
			frame(true, raw)
		}
		if len(f.ticks) != 240 || f.draws != min(240, 4*rate) {
			t.Fatalf("%d FPS: %d ticks and %d draws", fps, len(f.ticks), f.draws)
		}
		first := f.ticks[0]
		if !first.KeyPressed(KeySpace) || !first.Gamepad().Pressed(ButtonSouth) ||
			first.KeyReleased(KeySpace) != (rate == 120) || first.Gamepad().Released(ButtonSouth) != (rate == 120) {
			t.Fatalf("%d FPS: unexpected tap %+v", fps, first)
		}
		frame(false, idle)
		before := now
		frame(true, idle)
		if now != before || len(f.ticks) != 241 || !f.ticks[240].Interrupted() {
			t.Fatalf("%d FPS: focus return was not immediate", fps)
		}
	}
}

func TestFixedExit(t *testing.T) {
	for _, tc := range []struct {
		at        time.Duration
		escape    bool
		wantCalls int
	}{
		{time.Millisecond, true, 0},
		{100 * time.Millisecond, false, 1},
		{time.Second, true, 0},
	} {
		f := newFixedTrial(t)
		f.frame(t, 0, animation.Sample{})
		calls := 0
		f.loop.Update = func(animation.Input) bool { calls++; return false }
		var raw animation.Sample
		if tc.escape {
			raw.Down = keyBit(keyEscape)
		}
		now := time.Unix(0, int64(tc.at))
		for range 2 {
			if err := f.advance(now, true, raw); !errors.Is(err, ebiten.Termination) || f.draws != 0 || calls != tc.wantCalls {
				t.Fatal(tc, err, calls, f.draws)
			}
		}
	}
}

func TestFixedUploads(t *testing.T) {
	f := newFixedTrial(t)
	creates, uploads, submits := 0, 0, 0
	screen := new(ebiten.Image)
	present := func() {
		if f.skipDraw(screen, f.canvas.state.dirty) {
			return
		}
		f.target = screen
		submits++
		f.syncFrame(func(image.Image) *ebiten.Image { creates++; return new(ebiten.Image) }, func(*ebiten.Image, []byte) { uploads++ })
	}
	f.canvas.Pixel(0, 0, White)
	f.draw = func() {
		if len(f.ticks) == 3 {
			f.canvas.Pixel(1, 1, Yellow)
		}
	}
	// Submit at launch, on the change at 50 ms and on the fourth clean draw.
	for _, ms := range []time.Duration{0, 8, 50, 58, 67, 100, 108} {
		f.frame(t, ms*time.Millisecond, animation.Sample{})
		present()
	}
	if creates != 1 || uploads != 1 || submits != 3 || f.draws != 3 || f.canvas.GetPixel(0, 0) != White || f.canvas.GetPixel(1, 1) != Yellow {
		t.Fatal(creates, uploads, submits, f.draws)
	}
}

func TestFixedInitialFocus(t *testing.T) {
	// A native window can start in the background. Wait for the first
	// focused timestamp without reporting a pause or accepting the click.
	f := newFixedTrial(t)
	if err := f.advance(time.Time{}, false, animation.Sample{}); err != nil {
		t.Fatal(err)
	}
	click := animation.Sample{Down: mouseBit(MouseLeft)}
	f.frame(t, time.Second, click)
	f.frame(t, time.Second+8*time.Millisecond, click)
	if len(f.ticks) != 0 || f.draws != 0 {
		t.Fatal("initial focus advanced simulation")
	}
	f.frame(t, time.Second+17*time.Millisecond, click)
	if len(f.ticks) != 1 || f.ticks[0].Interrupted() || f.ticks[0].MouseDown(MouseLeft) {
		t.Fatal(f.ticks)
	}
}

// Include the native adapter, typed callback conversion and input queries.
// Polling and presentation are intentionally outside the measured frame.
func TestFixedWindowAllocations(t *testing.T) {
	w := window{canvas: *artCanvas(t, 8, 8)}
	updates, draws := 0, 0
	update := func(in Input) bool {
		if in.KeyDown(KeySpace) && in.Gamepad().Connected() {
			updates++
		}
		return true
	}
	loop, err := animation.NewFixed(60, wrapUpdate(update), func() { draws++ })
	if err != nil {
		t.Fatal(err)
	}
	w.loop = loop
	raw := animation.Sample{Down: keyBit(KeySpace), Pad: animation.PadSample{Connected: true}}
	var now time.Time
	if err := w.advance(now, true, raw); err != nil {
		t.Fatal(err)
	}
	allocs := testing.AllocsPerRun(100, func() {
		now = now.Add(50 * time.Millisecond)
		if err := w.advance(now, true, raw); err != nil {
			t.Fatal(err)
		}
	})
	if allocs != 0 || draws == 0 || updates != 3*draws {
		t.Fatalf("%g allocations, %d updates and %d draws", allocs, updates, draws)
	}
}
