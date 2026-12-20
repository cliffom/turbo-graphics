package graphics

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"slices"
	"strconv"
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

func newWindowBenchmark(mode string, idle, stock bool) (*windowBenchmark, error) {
	c, err := New(900, 612)
	if err != nil {
		return nil, err
	}
	c.Text(8, 8, "Window pacing", White)
	p := &windowBenchmark{idle: idle, stock: stock}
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
	case "show":
		p.perFrame = true
		p.idle = true
	case "animate":
		p.perFrame = true
		p.loop.Update = func(animation.Input) bool {
			p.paints++
			if !p.idle {
				p.canvas.Pixel(0, 32, [2]Color{Black, White}[p.ticks%2])
			}
			return true
		}
	case "fixed", "unlimited":
		p.loop, err = animation.NewFixed(benchHz, p.tick, p.paint)
		if err != nil {
			return nil, err
		}
		if mode == "fixed" {
			p.options.MaxFPS = benchHz
		}
	default:
		return nil, fmt.Errorf("unknown window benchmark %q", mode)
	}
	p.timeout = time.Now().Add(20 * time.Second)
	return p, nil
}

func (p *windowBenchmark) configureWindow(vsync bool) {
	ebiten.SetVsyncEnabled(vsync)
	size := p.canvas.Size()
	ebiten.SetWindowSize(size.X, size.Y)
	ebiten.SetRunnableOnUnfocused(true)
	ebiten.SetTPS(ebiten.SyncWithFPS)
}

// Run once per process on the main thread. See scripts/bench-window.sh
// and scripts/bench-redraw.sh.
func benchmarkWindow(mode string) error {
	p, err := newWindowBenchmark(mode, os.Getenv("TGO_BENCH_IDLE") == "1", os.Getenv("TGO_BENCH_STOCK") == "1")
	if err != nil {
		return err
	}
	if fps := os.Getenv("TGO_BENCH_FPS"); fps != "" {
		p.options.MaxFPS, err = strconv.Atoi(fps)
		if err != nil || (p.options.MaxFPS != 0 && (p.options.MaxFPS < animation.MinFPS || p.options.MaxFPS > animation.MaxFPS)) {
			return fmt.Errorf("invalid benchmark frame limit %q", fps)
		}
	}
	vsync := os.Getenv("TGO_BENCH_VSYNC") != "off"
	p.configureWindow(vsync)
	if err := ebiten.RunGame(p); err != nil {
		return err
	}
	if !p.done {
		return errors.New("window closed before benchmark completed")
	}
	fmt.Printf("mode=%s fps=%d stock=%t vsync=%t idle=%t seconds=%.4f ticks=%d ticks/s=%.2f p99_ms=%.3f catchup=%d game_draws=%d window_updates=%d window_draws=%d submits=%d uploads=%d bytes=%d allocs=%d GCs=%d\n",
		mode, p.options.MaxFPS, p.stock, vsync, p.idle, p.elapsed.Seconds(), len(p.intervals), float64(len(p.intervals))/p.elapsed.Seconds(),
		p99Millis(p.intervals), p.catchup, p.paints, p.updates, p.draws, p.submits, p.uploads,
		p.after.TotalAlloc-p.before.TotalAlloc, p.after.Mallocs-p.before.Mallocs, p.after.NumGC-p.before.NumGC)
	return nil
}

func p99Millis(intervals []time.Duration) float64 {
	slices.Sort(intervals)
	return float64(intervals[(99*len(intervals)-1)/100]) / float64(time.Millisecond)
}

type windowBenchmark struct {
	window
	idle, done, stock, perFrame            bool
	timeout, warmup, start, last           time.Time
	elapsed                                time.Duration
	intervals                              []time.Duration
	before, after                          runtime.MemStats
	lastWrite                              int
	ticks, paints, updates, draws, uploads int
	submits, catchup                       int
}

func (p *windowBenchmark) tick(in animation.Input) bool {
	p.recordTick()
	return !in.Interrupted()
}

func (p *windowBenchmark) recordTick() {
	now := time.Now()
	if p.warmup.IsZero() {
		p.warmup = now
	}
	if !p.start.IsZero() {
		p.intervals = append(p.intervals, now.Sub(p.last))
	}
	p.last = now
	p.ticks++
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
	return p.sample()
}

func (p *windowBenchmark) sample() error {
	p.updates++
	before := p.ticks
	update := p.window.Update
	if p.stock {
		update = p.poll
	}
	if err := update(); err != nil {
		return err
	}
	if p.perFrame && !p.loop.Paused() {
		// Show has no callback. Time window updates for both frame-paced modes.
		p.recordTick()
	}
	p.catchup += max(0, p.ticks-before-1)
	return nil
}

func (p *windowBenchmark) Draw(dst *ebiten.Image) {
	dirty := p.canvas.state.dirty
	if p.stock {
		// Original renderer with automatic clearing on every draw.
		p.submit(dst)
	} else {
		p.window.Draw(dst)
	}
	if p.skipped == 0 {
		p.submits++
	}
	p.draws++
	if dirty && !p.canvas.state.dirty {
		p.uploads++
	}
	warmed, measured := p.ticks >= warmupTicks, len(p.intervals) >= measuredTicks
	capacity := measuredTicks + animation.MaxUpdateRate
	if p.perFrame {
		warmed = p.last.Sub(p.warmup) >= warmupTicks*time.Second/benchHz
		measured = p.last.Sub(p.start) >= measuredTicks*time.Second/benchHz
		capacity = 65536 // Allow uncapped runs without growing the slice during measurement.
	}
	if p.start.IsZero() {
		if warmed {
			p.paints, p.updates, p.draws, p.uploads = 0, 0, 0, 0
			p.submits, p.catchup = 0, 0
			p.intervals = make([]time.Duration, 0, capacity)
			runtime.ReadMemStats(&p.before)
			p.start = time.Now()
		}
	} else if measured {
		p.elapsed = time.Since(p.start)
		runtime.ReadMemStats(&p.after)
		p.done = true
	}
}
