package graphics_test

import (
	"math"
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

func BenchmarkTextScaled(b *testing.B) {
	for _, tc := range textCases {
		b.Run("1x/"+tc.name, func(b *testing.B) {
			c := canvas(b, 320, 180)
			for b.Loop() {
				c.TextScaled(tc.x, 10, tc.text, 1, graphics.White)
			}
		})
	}
	b.Run("ChangingScore", func(b *testing.B) {
		c := canvas(b, 320, 180)
		scores := []string{"9", "10", "100"}
		i := 0
		for b.Loop() {
			c.TextScaled(240, 10, scores[i], 2, graphics.White)
			i = (i + 1) % len(scores)
		}
	})
	b.Run("Heading", func(b *testing.B) {
		c := canvas(b, 320, 180)
		for b.Loop() {
			c.TextScaled(97, 10, "SCORES", 3, graphics.Yellow)
		}
	})
	b.Run("LargeScale", func(b *testing.B) {
		c := canvas(b, 2, 2)
		const s = math.MaxInt / 13
		for b.Loop() {
			c.TextScaled(-3*s, -2*s, "!", s, graphics.White)
		}
	})
}
