package graphics

import (
	"fmt"
	"testing"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/cliffom/turbo-graphics/internal/animation"
)

const (
	pollingFPS    = 120
	controlMinHz  = pollingFPS * 0.95
	periodicMinHz = pollingFPS * 0.90
	pollingGap    = 250 * time.Millisecond
)

// Only a slow first comparison gets a second pair, in reverse order.
type pollingPair struct {
	stock, periodic float64
}

func pollingVerdict(first pollingPair, retry *pollingPair) string {
	switch {
	case first.stock < controlMinHz:
		return "INCONCLUSIVE"
	case first.periodic >= periodicMinHz:
		return "PASS"
	case retry == nil:
		return "REPEAT"
	case retry.stock < controlMinHz || retry.periodic >= periodicMinHz:
		return "INCONCLUSIVE"
	default:
		return "FAIL"
	}
}

// Keep both renderers in the same window. A fresh benchmark per phase
// gives each its own warm-up, clock, input history, texture and counters.
type pollingCheck struct {
	*windowBenchmark
	mode          string
	vsync         bool
	monitor       *ebiten.MonitorType
	previous      time.Time
	pollIntervals []time.Duration
	first         pollingPair
	retry         *pollingPair
	result        string
}

func checkPolling(mode string, vsync bool) int {
	c := &pollingCheck{mode: mode, vsync: vsync}
	if err := c.begin(true); err != nil {
		fmt.Println(err)
		return 1
	}
	c.configureWindow(vsync)
	ebiten.SetWindowTitle(fmt.Sprintf("Polling check / %s / VSync %t — keep focused", mode, vsync))
	if err := ebiten.RunGame(c); err != nil {
		fmt.Printf("ERROR mode=%s vsync=%t %v\n", mode, vsync, err)
		return 1
	}
	if c.result == "" {
		fmt.Println("Discarding interrupted or incomplete comparison")
		c.result = "INCONCLUSIVE"
	}
	fmt.Printf("%s mode=%s vsync=%t\n", c.result, mode, vsync)
	switch c.result {
	case "PASS":
		return 0
	case "INCONCLUSIVE":
		return 3 // The script reserves exit 2 for incomplete coverage. Go panics also exit 2.
	default:
		return 1
	}
}

func (c *pollingCheck) begin(stock bool) error {
	p, err := newWindowBenchmark(c.mode, true, stock)
	if err != nil {
		return err
	}
	p.options.MaxFPS = pollingFPS
	if c.windowBenchmark != nil {
		p.view = c.view // Layout already ran for this Update.
	}
	c.windowBenchmark = p
	c.pollIntervals = make([]time.Duration, 0, pollingFPS*measuredTicks/benchHz+1)
	// The stock path bypasses window.Update, including its clearing policy.
	ebiten.SetScreenClearedEveryFrame(true)
	return nil
}

// Check wall time too, since the monotonic clock can stop during sleep.
func pollingInterrupted(prev, now time.Time) bool {
	wall := now.Round(0).Sub(prev.Round(0))
	return wall < 0 || wall > pollingGap || now.Sub(prev) > pollingGap
}

func (c *pollingCheck) Update() error {
	now := time.Now()
	focused := ebiten.IsFocused()
	monitor := ebiten.Monitor()
	if c.monitor == nil && focused {
		c.monitor = monitor
		if c.monitor != nil {
			fmt.Printf("mode=%s vsync=%t display=%q scale=%.2f max_fps=%d stock_min_hz=%.0f periodic_min_hz=%.0f\n",
				c.mode, c.vsync, c.monitor.Name(), c.monitor.DeviceScaleFactor(), pollingFPS, controlMinHz, periodicMinHz)
		}
	}
	switch {
	case now.After(c.timeout):
		fmt.Println("Window timed out")
	case !focused && c.monitor == nil:
		return nil // Wait for initial focus before starting warm-up.
	case !focused:
		fmt.Println("Window lost focus")
	case c.monitor == nil || monitor != c.monitor:
		fmt.Println("Display unavailable or changed")
	case !c.previous.IsZero() && pollingInterrupted(c.previous, now):
		fmt.Println("Window polling interrupted")
	default:
		if c.done {
			if err := c.finish(); err != nil {
				return err
			}
		}
		if !c.start.IsZero() {
			c.pollIntervals = append(c.pollIntervals, now.Sub(c.previous))
		}
		c.previous = now
		if err := c.sample(); err != nil {
			return err
		}
		if !c.loop.Paused() {
			return nil
		}
		fmt.Println("Window lost focus during input sampling")
	}
	return ebiten.Termination
}

func (c *pollingCheck) finish() error {
	p := c.windowBenchmark
	hz := float64(p.updates) / p.elapsed.Seconds()
	ticks, tickP99 := 0, 0.0
	if p.loop.Fixed() {
		ticks, tickP99 = len(p.intervals), p99Millis(p.intervals)
	}
	fmt.Printf("mode=%s vsync=%t stock=%t seconds=%.4f polls=%d polls/s=%.2f poll_p99_ms=%.3f ticks=%d ticks/s=%.2f tick_p99_ms=%.3f catchup=%d draws=%d submits=%d uploads=%d\n",
		c.mode, c.vsync, p.stock, p.elapsed.Seconds(), p.updates, hz, p99Millis(c.pollIntervals),
		ticks, float64(ticks)/p.elapsed.Seconds(), tickP99, p.catchup, p.draws, p.submits, p.uploads)
	if p.uploads != 0 {
		return fmt.Errorf("idle canvas had %d uploads", p.uploads)
	}
	if c.retry == nil {
		if p.stock {
			c.first.stock = hz
			return c.begin(false)
		}
		c.first.periodic = hz
	} else {
		if !p.stock {
			c.retry.periodic = hz
			return c.begin(true)
		}
		c.retry.stock = hz
	}
	verdict := pollingVerdict(c.first, c.retry)
	if verdict == "REPEAT" {
		fmt.Println("REPEAT slow polling, reversing renderer order")
		c.retry = &pollingPair{}
		return c.begin(false)
	}
	c.result = verdict
	return ebiten.Termination
}

func TestPollingVerdict(t *testing.T) {
	for _, tc := range []struct {
		first pollingPair
		retry *pollingPair
		want  string
	}{
		{pollingPair{120, 119.85}, nil, "PASS"},
		{pollingPair{114, 108}, nil, "PASS"},
		{pollingPair{60, 60}, nil, "INCONCLUSIVE"},
		{pollingPair{113.9, 120}, nil, "INCONCLUSIVE"},
		{pollingPair{120, 84.5}, nil, "REPEAT"},
		{pollingPair{120, 60}, nil, "REPEAT"},
		{pollingPair{120, 84.5}, &pollingPair{119.8, 84.5}, "FAIL"},
		{pollingPair{120, 60}, &pollingPair{120, 60}, "FAIL"},
		{pollingPair{120, 60}, &pollingPair{113, 60}, "INCONCLUSIVE"},
		{pollingPair{120, 84.5}, &pollingPair{120, 119}, "INCONCLUSIVE"},
	} {
		if got := pollingVerdict(tc.first, tc.retry); got != tc.want {
			t.Errorf("first=%+v retry=%+v: got %s, want %s", tc.first, tc.retry, got, tc.want)
		}
	}
}

func TestPollingInterrupted(t *testing.T) {
	start := time.Unix(100, 0)
	for _, tc := range []struct {
		gap  time.Duration
		want bool
	}{
		{8 * time.Millisecond, false},
		{17 * time.Millisecond, false},
		{250 * time.Millisecond, false},
		{251 * time.Millisecond, true},
		{time.Minute, true},
		{-time.Second, true},
	} {
		if got := pollingInterrupted(start, start.Add(tc.gap)); got != tc.want {
			t.Errorf("gap %v: got interrupted=%t, want %t", tc.gap, got, tc.want)
		}
	}
}

func TestIdlePollingModes(t *testing.T) {
	for _, mode := range []string{"show", "animate", "fixed"} {
		p, err := newWindowBenchmark(mode, true, false)
		if err != nil {
			t.Fatal(err)
		}
		p.canvas.state.dirty = false
		if p.loop.Fixed() != (mode == "fixed") || (p.loop.Update == nil) != (mode == "show") {
			t.Fatalf("%s: wrong loop configuration", mode)
		}
		start := time.Unix(1, 0)
		for i := range 12 {
			now := start.Add(time.Duration(i) * time.Second / pollingFPS)
			if err := p.advance(now, true, animation.Sample{}); err != nil {
				t.Fatal(err)
			}
		}
		// The first fixed sample primes the clock. Eleven intervals yield five ticks.
		if p.canvas.state.dirty || (mode == "animate" && p.paints != 12) || (mode == "fixed" && p.ticks != 5) {
			t.Errorf("%s: dirty=%t callbacks=%d ticks=%d", mode, p.canvas.state.dirty, p.paints, p.ticks)
		}
	}
}
