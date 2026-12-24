package graphics

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"sync/atomic"
	"testing"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/cliffom/turbo-graphics/internal/animation"
	"github.com/cliffom/turbo-graphics/internal/viewport"
)

func TestWindowOptions(t *testing.T) {
	c := artCanvas(t, 384, 216)
	for _, next := range []func(Input) bool{nil, func(Input) bool { return true }} {
		for _, tc := range []struct {
			options WindowOptions
			title   string
		}{
			{WindowOptions{}, "Turbo Graphics"},
			{WindowOptions{Title: "Emberfall — Mosswood Pass", IntegerScale: true, InitialScale: 3}, "Emberfall — Mosswood Pass"},
			{WindowOptions{Title: ""}, "Turbo Graphics"},
			{WindowOptions{MaxFPS: animation.MinFPS}, "Turbo Graphics"},
			{WindowOptions{MaxFPS: animation.MaxFPS}, "Turbo Graphics"},
		} {
			var started atomic.Bool
			err := tc.options.show(c, animation.Loop{Update: wrapUpdate(next)}, &started, func(w *window) error {
				want := tc.options
				want.Title = tc.title
				if w.options != want || (w.loop.Update == nil) != (next == nil) {
					t.Fatalf("unexpected display options %+v", w.options)
				}
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
		}
	}
}

func TestInvalidInitialScale(t *testing.T) {
	c := artCanvas(t, 1, 1)
	options := WindowOptions{InitialScale: -1}
	if c.ShowWithOptions(options) == nil || c.AnimateWithOptions(func(Input) bool { return true }, options) == nil || displayStarted.Load() {
		t.Fatal("invalid scale should fail before starting a display")
	}
}

func TestLaunchPointer(t *testing.T) {
	for _, tc := range []struct{ width, height, scale, x, y int }{
		{480, 360, 2, 959, 719}, {384, 216, 3, 1151, 647},
	} {
		c := artCanvas(t, tc.width, tc.height)
		var in Input
		w := window{canvas: *c, options: WindowOptions{InitialScale: tc.scale, IntegerScale: true}}
		w.loop.Update = func(i animation.Input) bool { in = Input(i); return true }
		size := w.initialSize(1920, 1080)
		w.Layout(size.X, size.Y)
		if err := w.advance(time.Time{}, true, animation.Sample{X: float64(tc.x), Y: float64(tc.y)}); err != nil {
			t.Fatal(err)
		}
		if x, y, ok := in.MousePosition(); !ok || x != tc.width-1 || y != tc.height-1 {
			t.Fatalf("%+v mapped to (%d,%d,%t)", tc, x, y, ok)
		}
	}
}

func TestIntegerScale(t *testing.T) {
	c := artCanvas(t, 384, 216)
	var in Input
	w := window{canvas: *c, options: WindowOptions{IntegerScale: true, InitialScale: 2}}
	w.loop.Update = func(i animation.Input) bool { in = Input(i); return true }
	for _, tc := range []struct {
		width, height, scale, left, top int
	}{
		{1152, 648, 3, 0, 0},
		{1280, 720, 3, 64, 36},
		{1151, 647, 2, 191, 107},
		{768, 432, 2, 0, 0},
		{384, 300, 1, 0, 42},
		{192, 120, viewport.FitScale, 0, 0},
		{1280, 215, viewport.FitScale, 0, 0},
		{1280, 720, 3, 64, 36},
	} {
		width, height := w.Layout(tc.width, tc.height)
		if w.view.Scale != tc.scale || w.view.Offset != image.Pt(tc.left, tc.top) {
			t.Fatalf("%+v gave %+v", tc, w.view)
		}
		// CursorPositionF supplies canvas coordinates on the fractional
		// fallback and window points for whole-number presentation.
		if tc.scale == viewport.FitScale {
			if width != 384 || height != 216 {
				t.Fatal("fallback lost aspect fit")
			}
		} else if width != tc.width || height != tc.height {
			t.Fatal("window coordinates lost")
		}
		scale := float64(max(1, tc.scale))
		left, top := float64(tc.left), float64(tc.top)
		right, bottom := left+384*scale, top+216*scale
		for _, p := range []struct {
			x, y   float64
			px, py int
			inside bool
		}{
			{left, top, 0, 0, true}, {right - .5, bottom - .5, 383, 215, true},
			{left, bottom - .5, 0, 215, true}, {right - .5, top, 383, 0, true},
			{left + scale, top + 2*scale, 1, 2, true},
			{left - .5, top, 0, 0, false}, {left, top - .5, 0, 0, false},
			{right, bottom - .5, 0, 0, false}, {right - .5, bottom, 0, 0, false},
		} {
			if err := w.advance(time.Time{}, true, animation.Sample{X: p.x, Y: p.y}); err != nil {
				t.Fatal(err)
			}
			if x, y, inside := in.MousePosition(); x != p.px || y != p.py || inside != p.inside {
				t.Fatalf("%+v at %+v got (%d,%d,%t)", tc, p, x, y, inside)
			}
		}
	}
	if snap := c.Sprite(); snap.Width() != 384 || snap.Height() != 216 {
		t.Fatal("resize changed snapshot dimensions")
	}
}

// Run on the native graphics driver during checkWindow. Compare the actual
// scaled texture against the extra DrawCanvas pass it replaces.
func checkIntegerScale() error {
	defer ebiten.SetScreenClearedEveryFrame(ebiten.IsScreenClearedEveryFrame())
	ebiten.SetScreenClearedEveryFrame(false)
	c, err := New(384, 216)
	if err != nil {
		return err
	}
	for y := range 216 {
		for x := y % 2; x < 384; x += 2 {
			c.Pixel(x, y, White)
		}
	}
	panel, err := c.View(image.Rect(10, 10, 80, 80))
	if err != nil {
		return err
	}
	label, err := panel.View(image.Rect(5, 5, 65, 65))
	if err != nil {
		return err
	}
	label.TextWithStyle(30, 30, "PLAY", TextStyle{Face: Arcade5x7(), Scale: 2, Direction: TextVertical, Align: TextCenter, VAlign: TextMiddle}, Yellow)
	w := window{canvas: *c, options: WindowOptions{IntegerScale: true}}
	for _, tc := range []struct{ width, height, left, top, scale int }{
		{1152, 648, 0, 0, 3}, {1280, 720, 64, 36, 3}, {800, 480, 16, 24, 2},
	} {
		width, height := w.Layout(tc.width, tc.height)
		want, err := New(tc.width, tc.height)
		if err != nil {
			return err
		}
		want.ClearTransparent()
		want.DrawCanvas(tc.left, tc.top, c, tc.scale)
		dst := ebiten.NewImage(width, height)
		dst.Fill(White.rgba()) // A replacement target can have stale margins.
		w.Draw(dst)
		w.Draw(dst) // An unchanged draw must retain the scaled picture.
		got := make([]byte, width*height*pixelBytes)
		dst.ReadPixels(got)
		dst.Deallocate()
		if !bytes.Equal(got, want.pixels.Pix) {
			return fmt.Errorf("integer presentation differs from DrawCanvas at %dx%d", tc.width, tc.height)
		}
	}
	return nil
}

func TestHandleClose(t *testing.T) {
	for _, animated := range []bool{false, true} {
		var started atomic.Bool
		var loop animation.Loop
		var frames []Input
		if animated {
			loop.Update = wrapUpdate(func(in Input) bool {
				frames = append(frames, in)
				return !in.KeyPressed(KeyY)
			})
		}
		err := (WindowOptions{HandleClose: true}).show(artCanvas(t, 1, 1), loop, &started, func(w *window) error {
			if w.loop.HandleClose != animated {
				t.Fatalf("animated=%t, HandleClose=%t", animated, w.loop.HandleClose)
			}
			step := func(down animation.Controls, stop bool) {
				t.Helper()
				err := w.advance(time.Time{}, true, animation.Sample{Down: down})
				if stop && !errors.Is(err, ebiten.Termination) || !stop && err != nil {
					t.Fatalf("stop=%t, got %v", stop, err)
				}
			}
			step(keyBit(keyEscape), !animated)
			if animated {
				step(keyBit(keyEscape), false)
				step(keyBit(KeyN), false)
				step(keyBit(keyEscape), false)
				step(keyBit(KeyY), true)
				step(0, true)
				if len(frames) != 5 || !frames[0].CloseRequested() || frames[1].CloseRequested() || !frames[2].KeyPressed(KeyN) || !frames[3].CloseRequested() || frames[4].CloseRequested() {
					t.Fatalf("unexpected requests: %+v", frames)
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}
