package graphics_test

import (
	"math"
	"testing"

	graphics "github.com/cliffom/turbo-graphics"
)

func bitmap(t testing.TB, w, h, g int, rows map[rune][]byte) graphics.BitmapFace {
	t.Helper()
	f, err := graphics.NewBitmapFace(w, h, g, rows)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func TestBitmapFace(t *testing.T) {
	const m = graphics.MaxDimension
	bitmap(t, 1, m, m, map[rune][]byte{'!': make([]byte, m)})
	bitmap(t, 8, 1, 0, map[rune][]byte{'~': {255}})
	bitmap(t, 5, 7, 1, gotrisRows)
	valid := map[rune][]byte{'A': {1}}
	for _, tc := range []struct {
		w, h, g int
		rows    map[rune][]byte
	}{
		{1, 1, 0, nil}, {1, 1, 0, map[rune][]byte{}},
		{0, 1, 0, valid}, {9, 1, 0, valid}, {math.MinInt, 1, 0, valid}, {math.MaxInt, 1, 0, valid},
		{1, 0, 0, valid}, {1, m + 1, 0, valid}, {1, math.MaxInt, 0, valid}, {1, math.MinInt, 0, valid},
		{1, 1, -1, valid}, {1, 1, m + 1, valid}, {1, 1, math.MaxInt, valid}, {1, 1, math.MinInt, valid},
		{1, 1, 0, map[rune][]byte{'A': nil}}, {1, 1, 0, map[rune][]byte{'A': {1, 1}}},
		{5, 1, 0, map[rune][]byte{'A': {1}, 'B': {32}}},
	} {
		if f, err := graphics.NewBitmapFace(tc.w, tc.h, tc.g, tc.rows); err == nil || f != (graphics.BitmapFace{}) {
			t.Errorf("accepted %+v", tc)
		}
	}
	for _, r := range []rune{' ', '\t', 127, '界', -1} {
		if _, err := graphics.NewBitmapFace(1, 1, 0, map[rune][]byte{r: {0}}); err == nil {
			t.Errorf("accepted %q", r)
		}
	}
}

func BenchmarkBitmapFace(b *testing.B) {
	b.Run("Build", func(b *testing.B) {
		for b.Loop() {
			if _, err := graphics.NewBitmapFace(5, 7, 1, gotrisRows); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("Builtin", func(b *testing.B) {
		for b.Loop() {
			graphics.Arcade5x7()
		}
	})
}
