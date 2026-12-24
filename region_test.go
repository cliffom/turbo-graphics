package graphics_test

import (
	"bytes"
	"image"
	"math"
	"testing"

	graphics "github.com/cliffom/turbo-graphics"
)

type rgba = [4]byte

var regionColors = map[byte]rgba{
	'W': {255, 255, 255, 255}, 'B': {0, 0, 170, 255}, 'R': {170, 0, 0, 255},
	'Y': {255, 255, 85, 255}, 'K': {0, 0, 0, 255}, '.': {},
}

func picture(t testing.TB, rows ...string) *graphics.Canvas {
	t.Helper()
	c := canvas(t, len(rows[0]), len(rows))
	c.ClearTransparent()
	for y, row := range rows {
		for x := range len(row) {
			v, ok := regionColors[row[x]]
			if !ok || len(row) != c.Size().X {
				t.Fatalf("bad row %q", row)
			}
			if v[3] != 0 {
				c.Pixel(x, y, graphics.RGB(v[0], v[1], v[2]))
			}
		}
	}
	return c
}

func splitBox(c *graphics.Canvas) {
	c.FillRectangle(1, 1, 7, 5, graphics.Blue)
	c.Line(4, 1, 4, 5, graphics.Red)
	c.Rectangle(0, 0, 8, 6, graphics.White)
}

func boxBytes(middle string) []byte {
	var out []byte
	for _, row := range []string{"WWWWWWWWW", middle, middle, middle, middle, middle, "WWWWWWWWW"} {
		for i := range len(row) {
			v := regionColors[row[i]]
			out = append(out, v[:]...)
		}
	}
	return out
}

// A zero border means flood. Discover the entire region on frozen bytes
// before applying any ink. The diagrams describe individual repeating rows.
func regionWant(c *graphics.Canvas, seed image.Point, border byte, rows []string) []byte {
	src := packed(c)
	bounds := image.Rectangle{Max: c.Size()}
	if !seed.In(bounds) {
		return src
	}
	offset := func(p image.Point) int { return 4 * (p.Y*bounds.Dx() + p.X) }
	at := func(p image.Point) rgba { return rgba(src[offset(p):]) }
	seen := map[image.Point]bool{}
	stack := []image.Point{seed}
	for len(stack) > 0 {
		p := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if !p.In(bounds) || seen[p] {
			continue
		}
		if border == 0 && at(p) != at(seed) || border != 0 && at(p) == regionColors[border] {
			continue
		}
		seen[p] = true
		for _, step := range []image.Point{{0, -1}, {0, 1}, {-1, 0}, {1, 0}} {
			stack = append(stack, p.Add(step))
		}
	}
	want := bytes.Clone(src)
	yellow := regionColors['Y']
	for p := range seen {
		row := rows[p.Y%len(rows)]
		if row[p.X%len(row)] == '#' {
			copy(want[offset(p):], yellow[:])
		}
	}
	return want
}

func checkRegion(t testing.TB, c *graphics.Canvas, want []byte) {
	t.Helper()
	got := packed(c)
	if !bytes.Equal(got, want) {
		for i := range got {
			if got[i] != want[i] {
				t.Fatalf("pixel (%d,%d) channel %d = %d, want %d", i/4%c.Size().X, i/4/c.Size().X, i%4, got[i], want[i])
			}
		}
		t.Fatal("wrong region length")
	}
}

var outsideSeeds = []image.Point{{-1, 0}, {0, -1}, {9, 0}, {0, 7}, {math.MaxInt, 0}, {0, math.MaxInt}, {math.MinInt, 0}, {0, math.MinInt}}

func TestRegionBaseline(t *testing.T) {
	c := canvas(t, 9, 7)
	splitBox(c)
	checkRegion(t, c, boxBytes("WBBBRBBBW"))
	for _, p := range outsideSeeds {
		c.FloodFill(p.X, p.Y, graphics.Yellow)
		checkRegion(t, c, boxBytes("WBBBRBBBW"))
	}
	want := boxBytes("WYYYRBBBW")
	if !bytes.Equal(regionWant(c, image.Pt(2, 2), 0, []string{"#"}), want) {
		t.Fatal("reference differs from diagram")
	}
	for range 2 {
		c.FloodFill(2, 2, graphics.Yellow)
		checkRegion(t, c, want)
	}
	for _, rows := range [][]string{{"B"}, {"B", "B", "R", "B"}, {"BBRBB"}, {"BK.", "KBK", ".KB"}, {"..KK", "K.K."}} {
		for y, row := range rows {
			for x := range len(row) {
				c := picture(t, rows...)
				want := regionWant(c, image.Pt(x, y), 0, []string{"#"})
				c.FloodFill(x, y, graphics.Yellow)
				checkRegion(t, c, want)
			}
		}
	}
}
