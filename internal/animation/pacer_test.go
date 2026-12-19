package animation

import (
	"testing"
	"time"
)

func TestPacerCadence(t *testing.T) {
	for _, fps := range []int{MinFPS, 30, 59, 60, 120, 144, MaxFPS} {
		var p Pacer
		var now time.Time
		clock := func() time.Time { return now }
		sleep := func(d time.Duration) { now = now.Add(d) }
		for i := 0; i <= 4*fps; i++ {
			got := p.Wait(fps, false, clock, sleep)
			want := time.Time{}.Add((time.Duration(i)*time.Second + time.Duration(fps-1)) / time.Duration(fps))
			if !got.Equal(want) {
				t.Fatalf("%d FPS frame %d at %v, want %v", fps, i, got, want)
			}
			// Include the time spent in the backend before the next Update.
			now = now.Add(time.Second / time.Duration(2*fps))
		}
	}
}

func TestPacerDelays(t *testing.T) {
	var p Pacer
	for _, tc := range []struct {
		at, wait, oversleep int
		resume              bool
	}{
		{0, 0, 0, false},
		{3, 7, 2, false},
		{14, 6, 0, false}, // Oversleep doesn't shift subsequent deadlines.
		{30, 0, 0, false},
		{67, 0, 0, false}, // Missed slots don't cause a burst.
		{68, 2, 0, false},
		{71, 0, 0, true},
		{75, 6, 0, false},
		{404, 0, 0, false},
		{406, 8, 0, false},
	} {
		start := time.UnixMilli(int64(tc.at))
		now := start
		sleep := func(d time.Duration) {
			if d <= 0 || now != start || d != time.Duration(tc.wait)*time.Millisecond {
				t.Fatalf("at %d ms unexpected sleep %s", tc.at, d)
			}
			now = now.Add(d + time.Duration(tc.oversleep)*time.Millisecond)
		}
		got := p.Wait(100, tc.resume, func() time.Time { return now }, sleep)
		if got != now || got.Sub(start) != time.Duration(tc.wait+tc.oversleep)*time.Millisecond {
			t.Fatalf("at %d ms got %s elapsed", tc.at, got.Sub(start))
		}
	}
}
