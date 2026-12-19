package graphics_test

import (
	"math"
	"testing"

	graphics "github.com/cliffom/turbo-graphics"
)

func TestInvalidMaxFPS(t *testing.T) {
	c, err := graphics.New(1, 1)
	if err != nil {
		t.Fatal(err)
	}
	update := func(graphics.Input) bool { return true }
	for _, fps := range []int{math.MinInt, -1, 1, 4, 1001, math.MaxInt} {
		o := graphics.WindowOptions{MaxFPS: fps}
		if c.AnimateFixed(60, update, func() {}, o) == nil || c.ShowWithOptions(o) == nil || c.AnimateWithOptions(update, o) == nil {
			t.Fatalf("accepted %d FPS", fps)
		}
	}
}
