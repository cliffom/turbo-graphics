package graphics

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"log"
	"os"
	"sync/atomic"
	"testing"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/cliffom/turbo-graphics/internal/animation"
)

func TestShow(t *testing.T) {
	startupError := errors.New("no display")
	for _, result := range []error{nil, startupError} {
		var started atomic.Bool
		c, err := New(640, 480)
		if err != nil {
			t.Fatal(err)
		}
		calls := 0
		run := func(w *window) error {
			calls++
			for _, size := range [][2]int{{640, 480}, {1280, 960}, {800, 400}} {
				width, height := w.Layout(size[0], size[1])
				if width != 640 || height != 480 {
					t.Fatalf("layout = %d×%d", width, height)
				}
			}
			return result
		}
		for _, invalid := range []*Canvas{nil, {}, {pixels: c.pixels}, {state: c.state}} {
			if err := (WindowOptions{}).show(invalid, animation.Loop{}, &started, run); err == nil || started.Load() || calls != 0 {
				t.Fatal("invalid canvas started the display", invalid, err)
			}
		}
		if err := (WindowOptions{}).show(c, animation.Loop{}, &started, run); !errors.Is(err, result) {
			t.Fatalf("Show error = %v, want %v", err, result)
		}
		other, err := New(1, 1)
		if err != nil {
			t.Fatal(err)
		}
		if err := (WindowOptions{}).show(other, animation.Loop{}, &started, run); err == nil || calls != 1 {
			t.Fatalf("second Show error = %v, total runs = %d", err, calls)
		}
	}
}

func TestUninitializedDisplay(t *testing.T) {
	for _, c := range []*Canvas{nil, {}} {
		if c.Show() == nil || c.Animate(func(Input) bool { return true }) == nil {
			t.Fatal("accepted uninitialized canvas")
		}
	}
}

func TestAnimate(t *testing.T) {
	c, err := New(12, 8)
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Animate(nil); err == nil {
		t.Fatal("nil callback accepted")
	}
	var started atomic.Bool
	frames := 0
	next := func(in Input) bool {
		frames++
		if frames == 3 {
			c.Clear(Red)
			return false
		}
		if frames == 2 {
			if c.GetPixel(3, 4) != Yellow {
				t.Fatal("lost retained drawing")
			}
			c.Clear(Black)
		}
		c.FillCircle(3*frames, 4, 2, Yellow)
		return true
	}
	failure := errors.New("backend stopped")
	run := func(w *window) error {
		for range 2 {
			if err := w.advance(time.Time{}, true, animation.Sample{}); err != nil {
				t.Fatal(err)
			}
		}
		if c.GetPixel(3, 4) != Black || c.GetPixel(6, 4) != Yellow {
			t.Fatal("ball left a trail")
		}
		if err := w.advance(time.Time{}, true, animation.Sample{}); !errors.Is(err, ebiten.Termination) {
			t.Fatal("unexpected final frame", err)
		}
		if err := w.advance(time.Time{}, true, animation.Sample{}); !errors.Is(err, ebiten.Termination) || frames != 3 {
			t.Fatal("callback after termination", err, frames)
		}
		return failure
	}
	if err := (WindowOptions{}).show(c, animation.Loop{Update: wrapUpdate(next)}, &started, run); !errors.Is(err, failure) || frames != 3 {
		t.Fatal(err, frames)
	}
	if err := (WindowOptions{}).show(c, animation.Loop{}, &started, run); err == nil || frames != 3 {
		t.Fatal("second display attempt", err, frames)
	}
}

func TestPeriodicRedraw(t *testing.T) {
	c := artCanvas(t, 8, 6)
	w := window{canvas: *c, options: WindowOptions{IntegerScale: true}}
	w.Layout(16, 12)
	screen := new(ebiten.Image)
	// Model a synchronized texture and an already painted target.
	w.frame, w.target = new(ebiten.Image), screen
	c.state.dirty = false
	check := func(reason string, wantSkip bool) {
		t.Helper()
		if got := w.skipDraw(screen, false); got != wantSkip {
			t.Fatalf("%s: skip = %t, want %t", reason, got, wantSkip)
		}
	}
	if w.skipDraw(screen, true) {
		t.Fatal("skipped a cleared target")
	}
	for range 2 {
		for range 3 {
			w.Layout(16, 12)
			check("unchanged", true)
		}
		check("fourth draw", false)
	}
	check("idle before write", true)
	c.Pixel(0, 0, Yellow)
	check("write through canvas copy", false)
	if !c.state.dirty {
		t.Fatal("lost pending upload")
	}
	c.state.dirty = false
	for range 3 {
		check("fresh skip budget after write", true)
	}
	check("periodic repaint", false)
	w.frame = nil
	check("lost texture", false)
	w.frame = new(ebiten.Image)
	screen = new(ebiten.Image)
	check("new target", false)
	w.target = screen
	w.Layout(18, 14)
	check("moved viewport", false)
	w.target = screen
	for _, focused := range []bool{false, true} {
		if err := w.advance(time.Time{}, focused, animation.Sample{}); err != nil {
			t.Fatal(err)
		}
	}
	check("focus return", false)
	if c.state.dirty {
		t.Fatal("repainting a clean frame requested another upload")
	}
}

// TestMain keeps the optional native check on the process's main thread.
// Ordinary test runs do not require a desktop or open a window.
func TestMain(m *testing.M) {
	if mode := os.Getenv("TGO_TEST_GRAPHICS_POLLING"); mode != "" {
		os.Exit(checkPolling(mode, os.Getenv("TGO_BENCH_VSYNC") != "off"))
	}
	if mode := os.Getenv("TGO_BENCH_GRAPHICS_WINDOW"); mode != "" {
		if err := benchmarkWindow(mode); err != nil {
			log.Fatal(err)
		}
		return
	}
	if os.Getenv("TGO_TEST_GRAPHICS_WINDOW") == "1" {
		if err := checkWindow(); err != nil {
			log.Fatal(err)
		}
	}
	os.Exit(m.Run())
}

func checkWindow() error {
	c, err := New(640, 480)
	if err != nil {
		return err
	}
	for r := 20; r <= 200; r += 20 {
		c.Circle(320, 240, r, Yellow)
	}
	c.Pixel(0, 0, LightGreen)
	c.Text(10, 10, "Turbo Graphics", White)
	s, err := NewSprite([]string{" *", "* "}, map[rune]Color{'*': LightMagenta})
	if err != nil {
		return err
	}
	art, err := New(2, 2)
	if err != nil {
		return err
	}
	art.ClearTransparent()
	art.Pixel(1, 0, Yellow)
	probe := &renderCheck{window: window{canvas: *c}}
	alias := *c
	panel, err := alias.View(image.Rect(2, 1, 9, 6))
	if err != nil {
		return err
	}
	child, err := panel.View(image.Rect(1, 1, 6, 4))
	if err != nil {
		return err
	}
	local := *child
	pen := alias.Pen(Yellow)
	pen.MoveTo(30, 180)
	steps := []func(){
		func() {}, // Keep presenting the static picture during an idle callback.
		func() {
			want := bytes.Clone(c.pixels.Pix)
			for x := 3; x < 8; x++ {
				copy(want[c.pixels.PixOffset(x, 3):], []byte{0, 170, 170, 255})
			}
			local.Line(-2, 1, 8, 1, Cyan)
			if !bytes.Equal(c.pixels.Pix, want) {
				probe.err = errors.New("clipped child write differs from expected root")
			}
		},
		func() {},
		func() {
			want := bytes.Clone(c.pixels.Pix)
			copy(want[c.pixels.PixOffset(3, 2):], []byte{255, 255, 85, 255})
			local.BoundaryFillWithStyle(2, 1, White, FillStyle{Pattern: FillCustom, Rows: [8]byte{0x80}}, Yellow)
			if !bytes.Equal(c.pixels.Pix, want) {
				probe.err = errors.New("patterned child fill differs from expected root")
			}
		},
		func() {},
		func() {
			want := bytes.Clone(c.pixels.Pix)
			for _, x := range []int{3, 5, 6} {
				copy(want[c.pixels.PixOffset(x, 4):], []byte{255, 255, 255, 255})
			}
			local.LineWithStyle(0, 2, 9, 2, LineStyle{Pattern: CustomLinePattern(0xb0)}, White)
			if !bytes.Equal(c.pixels.Pix, want) {
				probe.err = errors.New("nested stroke differs from expected root")
			}
		},
		func() {},
		func() { c.Pixel(1, 1, Red) },
		func() {},
		func() { alias.TextScaled(20, 40, "Score 100", 3, Yellow) },
		func() {},
		func() {
			alias.PolylineWithStyle([]image.Point{{20, 100}, {70, 100}, {70, 140}}, LineStyle{Width: 3, Pattern: LineDashed}, LightCyan)
		},
		func() {},
		func() { alias.SectorWithStyle(180, 120, 67, 44, 300, 60, FillStyle{Pattern: FillCrossHatch}, Yellow) },
		func() {},
		func() { pen.LineTo(130, 200) },
		func() { pen.SetInk(LightCyan) },
		func() { alias.DrawSprite(1, 10, s, 2) },
		func() { alias.DrawSprite(-1, 10, s, 4) },
		func() { alias.FillRectangle(15, 15, 20, 20, Cyan) },
		func() {
			alias.ClearTransparent()
			c.DrawSprite(1, 1, s, 4)
		},
		func() { c.DrawSprite(20, 0, alias.Sprite(), 1) },
		func() { alias.DrawCanvas(0, 1, art, 3) },
		func() {
			want := bytes.Clone(c.pixels.Pix)
			for y := 2; y < 5; y++ {
				for x := 3; x < 5; x++ {
					copy(want[c.pixels.PixOffset(x, y):], []byte{85, 255, 85, 255})
				}
			}
			local.TextWithStyle(-6, -4, "!", TextStyle{Scale: 2, Direction: TextVertical}, LightGreen)
			if !bytes.Equal(c.pixels.Pix, want) {
				probe.err = errors.New("nested text differs from expected root")
			}
		},
		func() {},
		func() { probe.frame = nil }, // Recreate a clean texture.
		func() {
			c.Clear(Blue)
			c.FillCircle(100, 240, 20, Yellow)
		},
		func() {
			c.Clear(Blue)
			c.FillCircle(200, 240, 20, Yellow)
		},
	}
	probe.loop.Update = func(animation.Input) bool {
		if probe.updates == len(steps) {
			return false
		}
		steps[probe.updates]()
		probe.updates++
		return true
	}
	ebiten.SetTPS(ebiten.SyncWithFPS)
	if err := ebiten.RunGame(probe); err != nil {
		return err
	}
	if probe.draws < staticDraws+len(steps) || probe.updates != len(steps) {
		return errors.New("window closed before all frames were checked")
	}
	return nil
}

const staticDraws = 2 * (maxSkippedDraws + 1)

type renderCheck struct {
	window
	draws, updates int
	err            error
}

func (p *renderCheck) Draw(dst *ebiten.Image) {
	if p.draws == 0 {
		if err := checkIntegerScale(); err != nil {
			p.err = err
			return
		}
	}
	p.window.Draw(dst)
	if p.draws < staticDraws && p.skipped != p.draws%(maxSkippedDraws+1) {
		p.err = fmt.Errorf("static draw %d skipped %d consecutive draws", p.draws, p.skipped)
		return
	}
	got := make([]byte, len(p.canvas.pixels.Pix))
	dst.ReadPixels(got)
	if !bytes.Equal(got, p.canvas.pixels.Pix) {
		p.err = fmt.Errorf("draw %d differs from canvas at %v", p.draws, dst.Bounds())
	}
	p.draws++
}

func (p *renderCheck) Update() error {
	if p.err != nil {
		return p.err
	}
	// Wait for readback before advancing to another picture.
	if p.draws >= staticDraws+p.updates {
		if err := p.advance(time.Time{}, true, animation.Sample{}); err != nil {
			return err
		}
	}
	ebiten.SetScreenClearedEveryFrame(p.canvas.state.dirty)
	return nil
}

func TestViewDisplay(t *testing.T) {
	root := artCanvas(t, 9, 7)
	options := WindowOptions{}
	next := func(Input) bool { return false }
	for _, r := range []image.Rectangle{image.Rect(2, 1, 7, 5), root.pixels.Rect} {
		v, err := root.View(r)
		if err != nil {
			t.Fatal(err)
		}
		alias := *v
		for _, c := range []*Canvas{v, &alias} {
			if c.Show() == nil || c.ShowWithOptions(options) == nil || c.Animate(next) == nil || c.AnimateWithOptions(next, options) == nil || c.AnimateFixed(60, next, func() {}, options) == nil || displayStarted.Load() {
				t.Fatal("view accepted or claimed display")
			}
			var started atomic.Bool
			calls := 0
			run := func(*window) error { calls++; return nil }
			if err := options.show(c, animation.Loop{}, &started, run); err == nil || started.Load() || calls != 0 {
				t.Fatal("view started display")
			}
			copyRoot := *root
			if err := options.show(&copyRoot, animation.Loop{}, &started, run); err != nil || calls != 1 {
				t.Fatal("root copy could not start", err)
			}
		}
	}
}
