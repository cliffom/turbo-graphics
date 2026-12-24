package graphics_test

import (
	"fmt"
	"image"
	"os"
	"testing"

	graphics "github.com/cliffom/turbo-graphics"
)

func snake(c *graphics.Canvas) {
	w, h := c.Size().X, c.Size().Y
	c.Clear(graphics.White)
	for y := 0; y < h; y += 2 {
		c.Line(0, y, w-1, y, graphics.Blue)
		x := 0
		if y%4 == 0 {
			x = w - 1
		}
		c.Pixel(x, y+1, graphics.Blue)
	}
}

func BenchmarkFloodFill(b *testing.B) {
	for _, tc := range []struct {
		name string
		w, h int
		seed image.Point
	}{
		{"uniform", 320, 180, image.Point{}}, {"split", 9, 7, image.Pt(2, 2)},
		{"large", 1024, 1024, image.Point{}}, {"snake", 1024, 1024, image.Point{}},
		{"outside", 320, 180, image.Pt(-1, 0)}, {"same", 320, 180, image.Point{}},
	} {
		b.Run(tc.name, func(b *testing.B) {
			c := canvas(b, tc.w, tc.h)
			c.Clear(graphics.Blue)
			switch tc.name {
			case "split":
				splitBox(c)
			case "snake":
				snake(c)
			}
			start := packed(c)
			ink, next := graphics.Yellow, graphics.Blue
			if tc.name == "same" {
				ink = graphics.Blue
			}
			for b.Loop() {
				c.FloodFill(tc.seed.X, tc.seed.Y, ink)
				if tc.name != "same" {
					ink, next = next, ink
				}
			}
			if tc.name != "outside" && tc.name != "same" {
				if b.N%2 == 0 {
					c.FloodFill(tc.seed.X, tc.seed.Y, graphics.Yellow)
				}
				for y := range tc.h {
					for x := range tc.w {
						i := 4 * (y*tc.w + x)
						if rgba(start[i:]) == regionColors['B'] && (tc.name != "split" || x < 4) {
							v := regionColors['Y']
							copy(start[i:], v[:])
						}
					}
				}
			}
			checkRegion(b, c, start)
		})
	}
}

func BenchmarkRegionFill(b *testing.B) {
	stripe := graphics.FillStyle{Pattern: graphics.FillHorizontal}
	sparse := graphics.FillStyle{Pattern: graphics.FillCustom, Rows: [8]byte{0x80, 0x01}}
	for _, tc := range []struct {
		name     string
		boundary bool
		style    graphics.FillStyle
	}{
		{"boundary", true, graphics.FillStyle{}},
		{"boundarySolid", true, graphics.FillStyle{}}, {"floodSolid", false, graphics.FillStyle{}},
		{"boundaryStripe", true, stripe}, {"floodStripe", false, stripe},
		{"boundarySparse", true, sparse}, {"floodSparse", false, sparse},
	} {
		run := func(b *testing.B, kind string, w, h int) {
			c := canvas(b, w, h)
			if kind == "direct" || kind == "nested" {
				root := canvas(b, 2048, 2048)
				c = panelAt(b, root, image.Rect(3, 5, 3+w, 5+h), kind == "nested")
			}
			reset := func() {
				if kind == "snake" {
					snake(c)
					return
				}
				c.Clear(graphics.Blue)
				if kind == "split" {
					c.Line(w/2, 0, w/2, h-1, graphics.Red)
				}
			}
			reset()
			want := packed(c)
			for y := range h {
				for x := range w {
					i := 4 * (y*w + x)
					if rgba(want[i:]) == regionColors['W'] || kind == "split" && !tc.boundary && x >= w/2 {
						continue
					}
					sparseMark := y%8 == 0 && x%8 == 0 || y%8 == 1 && x%8 == 7
					if tc.style == stripe && y%4 != 0 || tc.style == sparse && !sparseMark {
						continue
					}
					v := regionColors['Y']
					copy(want[i:], v[:])
				}
			}
			for b.Loop() {
				b.StopTimer()
				reset()
				b.StartTimer()
				switch {
				case tc.name == "boundary":
					c.BoundaryFill(0, 0, graphics.White, graphics.Yellow)
				case tc.boundary:
					c.BoundaryFillWithStyle(0, 0, graphics.White, tc.style, graphics.Yellow)
				default:
					c.FloodFillWithStyle(0, 0, tc.style, graphics.Yellow)
				}
			}
			checkRegion(b, c, want)
		}
		for _, kind := range []string{"root", "direct", "nested", "split"} {
			b.Run(tc.name+"/"+kind, func(b *testing.B) { run(b, kind, 320, 180) })
		}
		for _, kind := range []string{"uniform", "snake"} {
			sizes := []int{256, 512, 1024}
			if os.Getenv("TGO_BENCH_REGION_MAX") == "1" {
				sizes = []int{graphics.MaxDimension}
			}
			for _, n := range sizes {
				b.Run(fmt.Sprintf("%s/%s/%d", tc.name, kind, n), func(b *testing.B) { run(b, kind, n, n) })
			}
		}
	}

	c := canvas(b, 320, 180)
	before := packed(c)
	for name, draw := range map[string]func(){
		"border":  func() { c.BoundaryFill(0, 0, graphics.Black, graphics.Blue) },
		"outside": func() { c.BoundaryFillWithStyle(-1, 0, graphics.White, stripe, graphics.Blue) },
		"same":    func() { c.FloodFillWithStyle(0, 0, stripe, graphics.Black) },
		"blank":   func() { c.FloodFillWithStyle(0, 0, graphics.FillStyle{Pattern: graphics.FillCustom}, graphics.Blue) },
		"invalid": func() { c.BoundaryFillWithStyle(0, 0, graphics.White, graphics.FillStyle{Pattern: 255}, graphics.Blue) },
	} {
		b.Run("noop/"+name, func(b *testing.B) {
			for b.Loop() {
				draw()
			}
			checkRegion(b, c, before)
		})
	}
}
