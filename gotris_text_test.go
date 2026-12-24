package graphics_test

import (
	"image"
	"testing"

	graphics "github.com/cliffom/turbo-graphics"
)

// The field width and scale cap belong to the scoreboard.
func fitScore(face graphics.BitmapFace, line string, field, capScale int) graphics.TextStyle {
	s := graphics.TextStyle{Face: face, Align: graphics.TextCenter}
	if w := graphics.TextSizeWithStyle(line, s).X; w > 0 {
		s.Scale = min(capScale, max(1, field/w))
	}
	return s
}

func TestGotrisLabels(t *testing.T) {
	face := bitmap(t, 5, 7, 1, gotrisRows)
	for _, ink := range []graphics.Color{ivory, graphics.Black} {
		cache := cacheLetters(t, ink)
		for _, tc := range gotrisCases {
			s := graphics.TextStyle{Face: face, Align: graphics.TextCenter, Scale: tc.scale}
			if got := graphics.TextSizeWithStyle(tc.line, s); got != image.Pt(tc.width, 7*tc.scale) {
				t.Fatal(tc, got)
			}
			want := textBackground(t, 160, 32, ink)
			referenceLabel(want, tc.left, 8, tc.scale, tc.line, ink)
			sprites := textBackground(t, 160, 32, ink)
			cache.label(sprites, tc.center, 8, tc.scale, tc.line)
			c := textBackground(t, 160, 32, ink)
			c.TextWithStyle(tc.center, 8, tc.line, s, ink)
			samePixels(t, c, sprites)
			samePixels(t, c, want)
			s.Align = graphics.TextLeft
			left := textBackground(t, 160, 32, ink)
			left.TextWithStyle(tc.left, 8, tc.line, s, ink)
			samePixels(t, left, want)
		}
		s := graphics.TextStyle{Face: face, Scale: 2}
		c, want := textBackground(t, 160, 32, ink), textBackground(t, 160, 32, ink)
		c.TextWithStyle(10, 8, "A", s, ink)
		x := 10 + graphics.TextSizeWithStyle("A", s).X + 18
		c.TextWithStyle(x, 8, "B", s, ink)
		cache.label(want, 15, 8, 2, "A")
		cache.label(want, 43, 8, 2, "B")
		samePixels(t, c, want)
	}
}

func TestGotrisScores(t *testing.T) {
	face := bitmap(t, 5, 7, 1, gotrisRows)
	for _, tc := range []struct {
		line               string
		field, scale, left int
	}{
		{"9", 50, 3, 73}, {"1000", 50, 2, 57}, {"1000", 46, 2, 57}, {"1000", 45, 1, 69}, {"9", 4, 1, 78}, {"", 0, 0, 80},
	} {
		s := fitScore(face, tc.line, tc.field, 3)
		if s.Scale != tc.scale {
			t.Fatal(tc, s)
		}
		c, want := canvas(t, 160, 32), canvas(t, 160, 32)
		c.TextWithStyle(80, 8, tc.line, s, ivory)
		referenceLabel(want, tc.left, 8, tc.scale, tc.line, ivory)
		samePixels(t, c, want)
	}
	c := canvas(t, 160, 32)
	i := 0
	if n := testing.AllocsPerRun(100, func() {
		line := scoreSequence[i]
		c.TextWithStyle(80, 8, line, fitScore(face, line, 50, 3), ivory)
		i = (i + 1) % len(scoreSequence)
	}); n != 0 {
		t.Fatal(n)
	}
}

func BenchmarkGotrisText(b *testing.B) {
	face := bitmap(b, 5, 7, 1, gotrisRows)
	cache := cacheLetters(b, ivory)
	hud := graphics.TextStyle{Face: face, Scale: 2, Align: graphics.TextCenter}
	b.Run("Measure", func(b *testing.B) {
		for b.Loop() {
			graphics.TextSizeWithStyle("A B", hud)
		}
	})
	for _, mode := range []string{"Cached", "Styled"} {
		b.Run(mode+"/HUD", func(b *testing.B) {
			c, want := canvas(b, 160, 32), canvas(b, 160, 32)
			for b.Loop() {
				if mode == "Cached" {
					cache.label(c, 80, 8, 2, "A B")
				} else {
					c.TextWithStyle(80, 8, "A B", hud, ivory)
				}
			}
			referenceLabel(want, 63, 8, 2, "A B", ivory)
			samePixels(b, c, want)
		})
		b.Run(mode+"/Scores", func(b *testing.B) {
			c, want := canvas(b, 160, 32), canvas(b, 160, 32)
			i := 0
			for b.Loop() {
				line := scoreSequence[i]
				if mode == "Cached" {
					cache.label(c, 80, 8, min(3, max(1, 50/(6*len(line)-1))), line)
				} else {
					c.TextWithStyle(80, 8, line, fitScore(face, line, 50, 3), ivory)
				}
				i = (i + 1) % len(scoreSequence)
			}
			for _, line := range scoreSequence[:min(b.N, len(scoreSequence))] {
				w := 6*len(line) - 1
				s := min(3, max(1, 50/w))
				referenceLabel(want, 80-w*s/2, 8, s, line, ivory)
			}
			samePixels(b, c, want)
		})
	}
}
