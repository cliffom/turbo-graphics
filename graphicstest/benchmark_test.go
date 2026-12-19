package graphicstest_test

import (
	"fmt"
	"testing"
	"time"

	graphics "github.com/cliffom/turbo-graphics"
	"github.com/cliffom/turbo-graphics/graphicstest"
)

func canvas(t testing.TB) *graphics.Canvas {
	t.Helper()
	c, err := graphics.New(320, 180)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func fixed(t testing.TB, c *graphics.Canvas, update func(graphics.Input) bool, draw func()) *graphicstest.Fixed {
	t.Helper()
	d, err := graphicstest.NewFixed(c, 60, update, draw)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// Truncate each absolute timestamp independently to avoid accumulating error.
func schedule(hz int) []time.Time {
	times := make([]time.Time, 3*hz+1)
	for i := range times {
		times[i] = time.Unix(1, int64(i)*int64(time.Second)/int64(hz))
	}
	return times
}

func BenchmarkFixedFrame(b *testing.B) {
	start := time.Unix(1, 0)
	for _, tc := range []struct {
		name string
		dt   time.Duration
		tap  bool
	}{
		{"Early", time.Second / 120, false},
		{"OneTick", time.Second / 60, false},
		{"CatchUp", time.Second / 20, false},
		{"LongGap", time.Second, false},
		{"BufferedTap", time.Second / 60, true},
	} {
		b.Run(tc.name, func(b *testing.B) {
			d := fixed(b, canvas(b), func(graphics.Input) bool { return true }, func() {})
			early, now := start.Add(time.Second/120), start.Add(tc.dt)
			tap := graphicstest.Sample{Keys: []graphics.Key{graphics.KeySpace}}
			b.ReportAllocs()
			for b.Loop() {
				d.Reset(start)
				if tc.tap {
					d.Frame(early, tap)
				}
				d.Frame(now, graphicstest.Sample{})
			}
		})
	}
}

func BenchmarkFixedReplay(b *testing.B) {
	for _, hz := range []int{30, 60, 120} {
		times := schedule(hz)
		for _, mode := range []string{"Updates", "WithDraw"} {
			b.Run(fmt.Sprintf("%dHz/%s", hz, mode), func(b *testing.B) {
				c := canvas(b)
				var ticks, draws int
				d := fixed(b, c, func(graphics.Input) bool {
					ticks++
					return true
				}, func() {
					draws++
					if mode == "WithDraw" {
						c.Clear(graphics.Blue)
						c.FillCircle(ticks, 90, 8, graphics.Yellow)
					}
				})
				b.ReportAllocs()
				for b.Loop() {
					ticks, draws = 0, 0
					d.Reset(times[0])
					for _, now := range times[1:] {
						d.Frame(now, graphicstest.Sample{})
					}
				}
				b.ReportMetric(float64(ticks), "ticks/op")
				b.ReportMetric(float64(draws), "draws/op")
			})
		}
	}
}
