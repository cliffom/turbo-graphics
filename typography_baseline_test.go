package graphics_test

import (
	"crypto/sha256"
	"fmt"
	"image"
	"strings"
	"testing"

	graphics "github.com/cliffom/turbo-graphics"
)

// Whole RGBA digests captured at 9a230d8, black on transparent and yellow on blue.
func TestTypographyFrozen(t *testing.T) {
	var line strings.Builder
	for r := ' '; r <= '~'; r++ {
		line.WriteRune(r)
	}
	line.WriteString("\t\n界\xff\xfe�!")
	for i, digest := range []string{
		"2661c3490cf3bf334b6742ceaa0d674e8d92f1f9672a208ef303dd2d3535446a",
		"b57e7ea88966c8757c75d61866e6d431b8c445df0510c430fac1605f69a31b2d",
		"d36c1e76c0c51e7009a3a8b82c8c460ecf84e8852af4b02dc3f4045c14d7106a",
		"16367e0eb6e43dba4c780b19f4a55a60739a3b046232d0fad1a06978f511bda5",
		"fe6974ff2db10d55b1c76444ba7caac6efaffa8758b9ecf70fa319d46f921926",
		"051912c13cc1a5b0fd08e16788e6678851215f5da4a307729a28fb7b145d4ba9",
		"39bfad2a9cb2b022006db539413566c16efcacabebd36cc5be62ff361ea107ef",
		"4429a8695b0737ad93c7d4a248df2fdf6f72b1df77bb03c1af54d4378e26b1ec",
	} {
		s := 1 + i/2
		ink := []graphics.Color{graphics.Black, graphics.Yellow}[i%2]
		w, h := 714*s, 13*s
		c := textBackground(t, w, h, ink)
		c.TextScaled(0, 0, line.String(), s, ink)
		buf := make([]byte, w*h*4)
		c.ReadPixels(buf)
		if fmt.Sprintf("%x", sha256.Sum256(buf)) != digest {
			t.Fatalf("changed sample %d", i)
		}
		styled := textBackground(t, w, h, ink)
		style := graphics.TextStyle{Scale: s}
		if s == 1 {
			style = graphics.TextStyle{}
		}
		styled.TextWithStyle(0, 0, line.String(), style, ink)
		samePixels(t, styled, c)
		if s == 1 {
			direct := textBackground(t, w, h, ink)
			direct.Text(0, 0, line.String(), ink)
			samePixels(t, direct, c)
		}
		want := textBackground(t, 19*s, 11*s, ink)
		for col, rows := range [][]byte{{0, 0, 8, 8, 8, 8, 8, 8, 8, 0, 8, 0, 0}, {}, {0, 0, 28, 54, 42, 58, 54, 54, 62, 54, 28, 0, 0}} {
			paintRows(want, col*7*s-1, -1, 7, s, rows, ink)
		}
		crop := textBackground(t, 19*s, 11*s, ink)
		crop.TextScaled(-1, -1, "! 界", s, ink)
		samePixels(t, crop, want)
	}
}

func paintRows(c *graphics.Canvas, x, y, width, s int, rows []byte, ink graphics.Color) {
	for j, row := range rows {
		for k := range width {
			if row&(1<<k) == 0 {
				continue
			}
			for dy := range s {
				for dx := range s {
					c.Pixel(x+(width-1-k)*s+dx, y+j*s+dy, ink)
				}
			}
		}
	}
}

// Tiny controls from #108, independent of the library's built-in lettering.
var gotrisRows = map[rune][]byte{
	'A': {14, 17, 17, 31, 17, 17, 17}, 'B': {30, 17, 17, 30, 17, 17, 30},
	'9': {14, 17, 17, 15, 1, 1, 14}, '1': {4, 12, 4, 4, 4, 4, 14}, '0': {14, 17, 19, 21, 25, 17, 14},
}

type spriteLetters [128]*graphics.Sprite

func cacheLetters(t testing.TB, ink graphics.Color) *spriteLetters {
	f := new(spriteLetters)
	c, err := graphics.New(5, 7)
	if err != nil {
		t.Fatal(err)
	}
	for r, rows := range gotrisRows {
		c.ClearTransparent()
		for y, bits := range rows {
			for x := range 5 {
				if bits&(16>>x) != 0 {
					c.Pixel(x, y, ink)
				}
			}
		}
		f[r] = c.Sprite()
	}
	return f
}

func (f *spriteLetters) label(c *graphics.Canvas, center, y, s int, line string) {
	x := center - (6*len(line)-1)*s/2
	for _, r := range line {
		c.DrawSprite(x, y, f[r], s)
		x += 6 * s
	}
}

func referenceLabel(c *graphics.Canvas, x, y, s int, line string, ink graphics.Color) {
	for _, r := range line {
		paintRows(c, x, y, 5, s, gotrisRows[r], ink)
		x += 6 * s
	}
}

var gotrisCases = []struct {
	line                       string
	center, left, scale, width int
}{
	{"A B", 80, 72, 1, 17}, {"A B", 80, 63, 2, 34}, {"A B", 80, 55, 3, 51},
	{"AB", 35, 19, 3, 33}, {"A", 15, 10, 2, 10}, {"B", 43, 38, 2, 10},
	{"9", 80, 73, 3, 15}, {"1000", 80, 57, 2, 46}, {"AB", 3, -8, 2, 22},
}

func TestGotrisBaseline(t *testing.T) {
	for _, ink := range []graphics.Color{ivory, graphics.Black} {
		f := cacheLetters(t, ink)
		for _, tc := range gotrisCases {
			got, want := textBackground(t, 160, 32, ink), textBackground(t, 160, 32, ink)
			f.label(got, tc.center, 8, tc.scale, tc.line)
			referenceLabel(want, tc.left, 8, tc.scale, tc.line, ink)
			samePixels(t, got, want)
		}
	}
}

var scoreSequence = []string{"9", "10", "100", "1000"}

func BenchmarkTypographyBaseline(b *testing.B) {
	b.Run("Setup", func(b *testing.B) {
		for b.Loop() {
			cacheLetters(b, ivory)
		}
	})
	f := cacheLetters(b, ivory)
	for _, target := range []string{"Root", "View"} {
		for _, tc := range []struct {
			name, line string
			center, s  int
		}{
			{"HUD", "A B", 80, 2}, {"Heading", "AB AB", 80, 5}, {"Crop", "AB", 3, 2}, {"Scores", "", 80, 0},
		} {
			b.Run(target+"/"+tc.name, func(b *testing.B) {
				c := canvas(b, 160, 48)
				if target == "View" {
					c = view(b, canvas(b, 170, 60), image.Rect(3, 5, 163, 53))
				}
				i := 0
				for b.Loop() {
					line, s := tc.line, tc.s
					if s == 0 {
						line = scoreSequence[i]
						i = (i + 1) % len(scoreSequence)
						s = min(3, max(1, 50/(6*len(line)-1)))
					}
					f.label(c, tc.center, 8, s, line)
				}
				want := canvas(b, 160, 48)
				if tc.s == 0 {
					referenceScores(want, b.N)
				} else {
					referenceLabel(want, tc.center-(6*len(tc.line)-1)*tc.s/2, 8, tc.s, tc.line, ivory)
				}
				samePixels(b, c, want)
			})
		}
	}
}

// Each iteration adds the same ink. One complete cycle covers every
// pixel that later cycles can touch. Short runs paint just the prefix.
func referenceScores(c *graphics.Canvas, n int) {
	for i, line := range scoreSequence[:min(n, len(scoreSequence))] {
		left := [...]int{73, 64, 63, 57}
		scale := [...]int{3, 3, 2, 2}
		referenceLabel(c, left[i], 8, scale[i], line, ivory)
	}
}
