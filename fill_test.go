package graphics

import (
	"image"
	"image/color"
	"math"
	"testing"
)

func checkFill(t *testing.T, c *Canvas, area image.Rectangle, ink, background color.RGBA) {
	t.Helper()
	for y := range c.pixels.Rect.Dy() {
		for x := range c.pixels.Rect.Dx() {
			want := background
			if image.Pt(x, y).In(area) {
				want = ink
			}
			if got := c.pixels.RGBAAt(x, y); got != want {
				t.Fatalf("(%d,%d) = %v, want %v for %v over %v", x, y, got, want, ink, background)
			}
		}
	}
}

func TestFillRectangleRGBA(t *testing.T) {
	const width, height = 11, 7
	for _, tc := range []struct {
		name           string
		x0, y0, x1, y1 int
		want           image.Rectangle // visible area, exclusive maximum
	}{
		{"pixel", 10, 6, 10, 6, image.Rect(10, 6, 11, 7)},
		{"row", 10, 3, 0, 3, image.Rect(0, 3, 11, 4)},
		{"column", 4, 6, 4, 1, image.Rect(4, 1, 5, 7)},
		{"odd width", 8, 1, 2, 4, image.Rect(2, 1, 9, 5)},
		{"top left", -3, -2, 4, 2, image.Rect(0, 0, 5, 3)},
		{"bottom right", 6, math.MaxInt, math.MaxInt, 4, image.Rect(6, 4, 11, 7)},
		{"full", math.MaxInt, math.MinInt, math.MinInt, math.MaxInt, image.Rect(0, 0, width, height)},
		{"above", 0, -1, 7, math.MinInt, image.Rectangle{}},
		{"right", math.MaxInt, 1, width, 5, image.Rectangle{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := artCanvas(t, width, height)
			alias := *c
			fill := func(ink Color, background color.RGBA) {
				t.Helper()
				c.state.dirty = false
				alias.FillRectangle(tc.x0, tc.y0, tc.x1, tc.y1, ink)
				visible := !tc.want.Empty()
				if c.state.dirty != visible {
					t.Fatalf("dirty = %t for visible area %v", c.state.dirty, tc.want)
				}
				checkFill(t, c, tc.want, ink.rgba(), background)
			}
			for _, ink := range []Color{Black, RGB(19, 73, 211)} {
				c.ClearTransparent()
				fill(ink, color.RGBA{})
				c.Clear(Blue)
				fill(ink, Blue.rgba())
			}
		})
	}
}

func TestClearOpacity(t *testing.T) {
	c := artCanvas(t, 9, 5)
	alias := *c
	check := func(want color.RGBA) {
		t.Helper()
		if !c.state.dirty {
			t.Fatal("missing pending upload")
		}
		checkFill(t, c, c.pixels.Rect, want, color.RGBA{})
		c.state.dirty = false
	}
	check(Black.rgba())
	alias.Clear(RGB(1, 2, 3))
	check(color.RGBA{1, 2, 3, 255})
	alias.ClearTransparent()
	check(color.RGBA{})
	alias.Clear(Black)
	alias.FillRectangle(0, 5, 8, math.MaxInt, White) // Clipping must preserve the pending clear.
	check(Black.rgba())
}

func TestSolidSpan(t *testing.T) {
	const width = 269
	for _, padding := range []int{0, 3} {
		root := artCanvas(t, width+2*padding, 5)
		outer, err := root.View(image.Rect(padding, 1, padding+width, 5))
		if err != nil {
			t.Fatal(err)
		}
		panel, err := outer.View(image.Rect(0, 1, width, 4))
		if err != nil {
			t.Fatal(err)
		}
		for _, left := range []int{-4, 0, 1, width} {
			for length := 1; length <= width+5; length++ {
				right := left + length - 1
				area := image.Rect(left, 2, right+1, 3).Intersect(panel.pixels.Rect).Add(image.Pt(padding, 2))
				root.ClearTransparent()
				for _, ends := range [][2]int{{left, right}, {right, left}} {
					root.state.dirty = false
					panel.solidSpan(ends[0], ends[1], 2, LightRed)
					if root.state.dirty != !area.Empty() {
						t.Fatalf("span %v dirty = %t", ends, root.state.dirty)
					}
					checkFill(t, root, area, LightRed.rgba(), color.RGBA{})
				}
			}
		}
	}
}

func TestFillBands(t *testing.T) {
	const width = 961
	for _, padding := range []int{0, 3} {
		root := artCanvas(t, width+2*padding, 70)
		outer, err := root.View(image.Rect(padding, 1, padding+width, 69))
		if err != nil {
			t.Fatal(err)
		}
		panel, err := outer.View(image.Rect(0, 1, width, 67))
		if err != nil {
			t.Fatal(err)
		}
		for _, test := range []struct {
			name    string
			paint   func()
			visible image.Rectangle
		}{
			{"clear", func() { panel.Clear(LightRed) }, image.Rect(0, 0, width, 66)},
			{"reversed", func() { panel.FillRectangle(width+3, 64, -4, 1, LightRed) }, image.Rect(0, 1, width, 65)},
			{"clipped", func() { panel.FillRectangle(-3, 58, width, 80, LightRed) }, image.Rect(0, 58, width, 66)},
			{"single", func() { panel.FillRectangle(0, 65, width-1, 65, LightRed) }, image.Rect(0, 65, width, 66)},
			{"partial", func() { panel.FillRectangle(1, 1, width, 64, LightRed) }, image.Rect(1, 1, width, 65)},
			{"outside", func() { panel.FillRectangle(0, 66, width, 67, LightRed) }, image.Rectangle{}},
		} {
			root.ClearTransparent()
			for range 2 {
				root.state.dirty = false
				test.paint()
				if root.state.dirty != !test.visible.Empty() {
					t.Fatalf("%s padding %d dirty = %t", test.name, padding, root.state.dirty)
				}
				checkFill(t, root, test.visible.Add(image.Pt(padding, 2)), LightRed.rgba(), color.RGBA{})
			}
			if n := testing.AllocsPerRun(100, test.paint); n != 0 {
				t.Fatalf("%s padding %d allocated %g", test.name, padding, n)
			}
		}
	}
}
