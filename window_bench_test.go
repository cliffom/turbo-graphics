package graphics

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"slices"
	"testing"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/cliffom/turbo-graphics/internal/animation"
)

const (
	benchHz       = 60
	warmupTicks   = 2 * benchHz
	measuredTicks = 4 * benchHz
)

// Run once per process on the main thread. See scripts/bench-window.sh.
func benchmarkWindow(mode string) error {
	c, err := New(900, 612)
	if err != nil {
		return err
	}
	c.Text(8, 8, "Window pacing", White)
	p := &windowBenchmark{idle: os.Getenv("TGO_BENCH_IDLE") == "1"}
	p.canvas = *c
	switch mode {
	case "baseline":
		// Like the application clock in issue #5, wait inside the callback.
		var start time.Time
		p.loop.Update = func(in animation.Input) bool {
			if start.IsZero() {
				start = time.Now()
			}
			time.Sleep(time.Until(start.Add(time.Duration(p.ticks) * time.Second / benchHz)))
			if !p.tick(in) {
				return false
			}
			p.paint()
			return true
		}
	case "fixed", "unlimited":
		p.loop, err = animation.NewFixed(benchHz, p.tick, p.paint)
		if err != nil {
			return err
		}
		if mode == "fixed" {
			p.options.MaxFPS = benchHz
		}
	default:
		return fmt.Errorf("unknown window benchmark %q", mode)
	}
	vsync := os.Getenv("TGO_BENCH_VSYNC") != "off"
	ebiten.SetVsyncEnabled(vsync)
	ebiten.SetWindowSize(c.Size().X, c.Size().Y)
	ebiten.SetRunnableOnUnfocused(true)
	ebiten.SetTPS(ebiten.SyncWithFPS)
	p.timeout = time.Now().Add(20 * time.Second)
	if err := ebiten.RunGame(p); err != nil {
		return err
	}
	if !p.done {
		return errors.New("window closed before benchmark completed")
	}
	slices.Sort(p.intervals)
	p99 := p.intervals[(99*len(p.intervals)-1)/100]
	fmt.Printf("mode=%s vsync=%t idle=%t seconds=%.4f ticks=%d ticks/s=%.2f p99_ms=%.3f game_draws=%d window_updates=%d window_draws=%d uploads=%d bytes=%d allocs=%d GCs=%d\n",
		mode, vsync, p.idle, p.elapsed.Seconds(), len(p.intervals), float64(len(p.intervals))/p.elapsed.Seconds(),
		float64(p99)/float64(time.Millisecond), p.paints, p.updates, p.draws, p.uploads,
		p.after.TotalAlloc-p.before.TotalAlloc, p.after.Mallocs-p.before.Mallocs, p.after.NumGC-p.before.NumGC)
	return nil
}

type windowBenchmark struct {
	window
	idle, done                             bool
	timeout, start, last                   time.Time
	elapsed                                time.Duration
	intervals                              []time.Duration
	before, after                          runtime.MemStats
	lastWrite                              int
	ticks, paints, updates, draws, uploads int
}

func (p *windowBenchmark) tick(in animation.Input) bool {
	now := time.Now()
	if !p.start.IsZero() {
		p.intervals = append(p.intervals, now.Sub(p.last))
	}
	p.last = now
	p.ticks++
	return !in.Interrupted()
}

func (p *windowBenchmark) paint() {
	p.paints++
	// A single draw can follow several ticks. Keep every scheduled change.
	const stride = 4
	for !p.idle && p.lastWrite+stride <= p.ticks {
		p.lastWrite += stride
		p.canvas.Pixel(p.lastWrite, 32, Yellow)
	}
}

func TestWindowBenchmarkCatchUp(t *testing.T) {
	for _, idle := range []bool{false, true} {
		p := windowBenchmark{idle: idle}
		p.canvas = *artCanvas(t, 16, 40)
		for _, n := range []int{3, 5, 13} {
			p.ticks = n
			p.paint()
			for x := 1; x < 16; x++ {
				want := !idle && x <= n && x%4 == 0
				if (p.canvas.GetPixel(x, 32) == Yellow) != want {
					t.Fatalf("idle=%t tick %d: unexpected pixel at %d", idle, n, x)
				}
			}
		}
	}
}

func (p *windowBenchmark) Update() error {
	if p.done {
		return ebiten.Termination
	}
	if time.Now().After(p.timeout) || (p.ticks > 0 && !ebiten.IsFocused()) {
		return errors.New("window benchmark timed out or lost focus")
	}
	p.updates++
	return p.window.Update()
}

func (p *windowBenchmark) Draw(dst *ebiten.Image) {
	dirty := p.canvas.state.dirty
	p.window.Draw(dst)
	p.draws++
	if dirty && !p.canvas.state.dirty {
		p.uploads++
	}
	if p.start.IsZero() {
		if p.ticks >= warmupTicks {
			p.paints, p.updates, p.draws, p.uploads = 0, 0, 0, 0
			p.intervals = make([]time.Duration, 0, measuredTicks+animation.MaxUpdateRate)
			runtime.ReadMemStats(&p.before)
			p.start = time.Now()
		}
	} else if len(p.intervals) >= measuredTicks {
		p.elapsed = time.Since(p.start)
		runtime.ReadMemStats(&p.after)
		p.done = true
	}
}
