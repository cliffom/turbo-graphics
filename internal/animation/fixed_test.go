package animation

import (
	"testing"
	"time"
)

func TestFixedCadence(t *testing.T) {
	for _, hz := range []int{30, 60, 120} {
		updates, draws := 0, 0
		a := fixedAnimation{hz: 60, draw: func() { draws++ }}
		update := func(Input) bool { updates++; return true }
		for i := 0; i <= 3*hz; i++ {
			now := time.Unix(0, int64(i)*int64(time.Second)/int64(hz))
			n, interrupted := a.steps(now, false)
			before := updates
			if interrupted || !a.advance(n, Input{}, update) || updates != i*60/hz || draws != min(i, i*60/hz) {
				t.Fatalf("%d Hz frame %d: %d updates (+%d), %d draws", hz, i, updates, updates-before, draws)
			}
		}
	}
}

func TestFixedClock(t *testing.T) {
	// Tolerate one nanosecond, but never add the allowance to the clock.
	a := fixedAnimation{hz: 100}
	for _, tc := range []struct {
		at   time.Duration
		want int
	}{
		{0, 0}, {10*time.Millisecond - 2, 0}, {10*time.Millisecond - 1, 1},
		{20*time.Millisecond - 2, 0}, {20 * time.Millisecond, 1},
	} {
		now := time.Unix(0, int64(tc.at))
		if n, interrupted := a.steps(now, false); interrupted || n != tc.want {
			t.Fatalf("at %s got %d ticks, interrupted=%t", tc.at, n, interrupted)
		}
	}

	// A truncated tick period eventually awards an extra tick. Check
	// every sample at an unrelated display rate over an hour.
	for _, hz := range []int64{1, 59, 60, MaxUpdateRate} {
		a = fixedAnimation{hz: hz}
		var ticks int64
		for i := int64(0); i <= 3600*73; i++ {
			now := time.Unix(0, i*int64(time.Second)/73)
			n, interrupted := a.steps(now, false)
			ticks += int64(n)
			if interrupted || ticks != i*hz/73 {
				t.Fatalf("%d Hz frame %d: %d ticks", hz, i, ticks)
			}
		}
	}
}

func TestFixedGapLimit(t *testing.T) {
	now := time.Unix(0, 0)
	a := fixedAnimation{hz: MaxUpdateRate}
	a.steps(now, false)
	now = now.Add(250 * time.Millisecond)
	if n, interrupted := a.steps(now, false); n != 60 || interrupted {
		t.Fatal(n, interrupted)
	}
	now = now.Add(250*time.Millisecond + 1)
	if n, interrupted := a.steps(now, false); n != 1 || !interrupted {
		t.Fatal(n, interrupted)
	}
	now = now.Add(time.Nanosecond)
	if n, interrupted := a.steps(now, false); n != 0 || interrupted {
		t.Fatal(n, interrupted)
	}
}

func BenchmarkFixedAnimation(b *testing.B) {
	now := time.Unix(0, 0)
	a := fixedAnimation{hz: 60, draw: func() {}}
	in := Input{down: KeyBit(KeyRight), pressed: KeyBit(KeySpace)}
	update := func(Input) bool { return true }
	for b.Loop() {
		now = now.Add(time.Second / 120)
		n, _ := a.steps(now, false)
		a.advance(n, in, update)
	}
}
