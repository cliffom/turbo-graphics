package graphics_test

import (
	"strings"
	"testing"

	graphics "github.com/cliffom/turbo-graphics"
)

var textCases = []struct {
	name, text string
	x          int
}{
	{"Score", "100", 20},
	{"Label", "PLAYER ONE   HIGH SCORE", 20},
	{"Replacement", "A界\n\xff!", 20},
	{"Partial", "SCORES", -17},
	{"Outside", "SCORES", -100},
}

func BenchmarkText(b *testing.B) {
	for _, tc := range textCases {
		b.Run(tc.name, func(b *testing.B) {
			c := canvas(b, 320, 180)
			for b.Loop() {
				c.Text(tc.x, 10, tc.text, graphics.White)
			}
		})
	}
}

func BenchmarkTextSize(b *testing.B) {
	for _, tc := range []struct{ name, text string }{
		{"Score", "100"}, {"Mixed", "A界\n\xff!"}, {"Long", strings.Repeat("a", 1000)},
	} {
		b.Run(tc.name, func(b *testing.B) {
			for b.Loop() {
				graphics.TextSize(tc.text, 2)
			}
		})
	}
}
