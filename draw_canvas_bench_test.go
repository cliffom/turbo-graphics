package graphics_test

import (
	"fmt"
	"image"
	"math/rand/v2"
	"os"
	"slices"
	"testing"

	graphics "github.com/cliffom/turbo-graphics"
)

const (
	mountainScale  = 2
	mountainWidth  = spaceWidth / mountainScale
	mountainHeight = 74
	mountainY      = 524
	rearTicks      = 45
	frontTicks     = 19
	scrollCycle    = rearTicks * frontTicks
)

type mountainView struct {
	rear, front int
}

func viewAt(tick int) mountainView {
	return mountainView{tick / rearTicks, tick / frontTicks}
}

// Use the same stepped silhouettes and broken highlights at both resolutions.
func (v mountainView) draw(c *graphics.Canvas, top, scale int) {
	ridge := func(offset, base int, rock, light graphics.Color) {
		for x := 0; x < mountainWidth; x += 2 {
			u := x + offset
			peak := func(period int) int {
				d := u%period - period/2
				return max(d, -d) / 2
			}
			h := peak(126) + peak(54) + peak(22)
			y := base - h + (u*13%7)/3
			highlight := 1
			if u%126 >= 63 {
				highlight += (h * 2 / 3) * (u%16 + 8) / 23
			}
			column := func(start, end int, ink graphics.Color) {
				c.FillRectangle(x*scale, top+start*scale, (x+2)*scale-1, top+end*scale-1, ink)
			}
			column(y, mountainHeight, rock)
			column(y, y+highlight, light)
			if u%8 < 4 {
				column(y+highlight+2, y+highlight+4, light)
			}
		}
	}
	ridge(v.rear, 49, graphics.Blue, graphics.LightBlue)
	ridge(v.front+101, 67, graphics.Black, graphics.Blue)
}

type mountains struct {
	art       *graphics.Canvas
	snapshot  *graphics.Sprite
	view      mountainView
	refreshes int
}

func (m *mountains) refresh(view mountainView, snapshot bool) {
	m.refreshes++
	m.view = view
	m.art.ClearTransparent()
	view.draw(m.art, 0, 1)
	if snapshot {
		m.snapshot = m.art.Sprite()
	}
}

func (m *mountains) draw(screen *graphics.Canvas, tick int) {
	view := viewAt(tick)
	if m.art == nil {
		view.draw(screen, mountainY, mountainScale)
		return
	}
	if m.view != view {
		m.refresh(view, m.snapshot != nil)
	}
	if m.snapshot != nil {
		screen.DrawSprite(0, mountainY, m.snapshot, mountainScale)
	} else {
		screen.DrawCanvas(0, mountainY, m.art, mountainScale)
	}
}

// Start with the cached view at start and count only the following 855 draws.
func (m *mountains) scroll(screen *graphics.Canvas, start int) int {
	before := m.refreshes
	for tick := start + 1; tick <= start+scrollCycle; tick++ {
		m.draw(screen, tick)
	}
	return m.refreshes - before
}

func TestMountainDrawing(t *testing.T) {
	var direct mountains
	cached := mountains{art: canvas(t, mountainWidth, mountainHeight)}
	cached.refresh(viewAt(0), false)
	got, want := canvas(t, spaceWidth, spaceHeight), canvas(t, spaceWidth, spaceHeight)
	for _, tick := range []int{0, 1, frontTicks, rearTicks, scrollCycle} {
		background := graphics.Color(tick) + graphics.LightRed
		got.Clear(background)
		want.Clear(background)
		direct.draw(want, tick)
		cached.draw(got, tick)
		for y := mountainY; y < spaceHeight; y++ {
			for x := range spaceWidth {
				if got.GetPixel(x, y) != want.GetPixel(x, y) {
					t.Fatalf("tick %d at (%d,%d) differs from direct drawing", tick, x, y)
				}
			}
		}
	}
	// Measure several cycles because AllocsPerRun counts process-wide allocations.
	// Keep scrolling after warm-up so each cycle has the same refresh count.
	cached.draw(got, 0)
	tick, refreshes := 0, 0
	if n := testing.AllocsPerRun(3, func() {
		refreshes = cached.scroll(got, tick)
		tick += scrollCycle
	}); n != 0 {
		t.Fatalf("scrolling allocated %g objects per cycle", n)
	}
	// The rear moves 19 times and the front 45, sharing the last refresh.
	if refreshes != 63 {
		t.Fatalf("got %d refreshes in %d ticks, want 63", refreshes, scrollCycle)
	}
}

func BenchmarkMountains(b *testing.B) {
	for _, path := range []struct {
		name             string
		cached, snapshot bool
	}{
		{"Direct", false, false},
		{"Sprite", true, true},
		{"Canvas", true, false},
	} {
		b.Run(path.name, func(b *testing.B) {
			var m mountains
			if path.cached {
				b.Run("Setup", func(b *testing.B) {
					for b.Loop() {
						art, err := graphics.New(mountainWidth, mountainHeight)
						if err != nil {
							b.Fatal(err)
						}
						m.art = art
						m.refresh(viewAt(0), path.snapshot)
					}
				})
				m.art = canvas(b, mountainWidth, mountainHeight)
				m.refresh(viewAt(0), path.snapshot)
			}
			screen := canvas(b, spaceWidth, spaceHeight)
			for _, tc := range []struct {
				name string
				step int
			}{
				{"Still", 0}, {"Scrolling", 1}, {"Refresh", frontTicks},
			} {
				b.Run(tc.name, func(b *testing.B) {
					m.draw(screen, 0)
					tick := 0
					for b.Loop() {
						tick += tc.step
						m.draw(screen, tick)
					}
				})
			}
			b.Run("FullCycle", func(b *testing.B) {
				refreshes := 0
				for b.Loop() {
					b.StopTimer()
					m.draw(screen, 0)
					b.StartTimer()
					refreshes += m.scroll(screen, 0)
				}
				b.ReportMetric(float64(refreshes)/float64(b.N), "refreshes/op")
			})
		})
	}
}

func benchmarkDrawPair(b *testing.B, name string, screen, art *graphics.Canvas, x, y, scale int) {
	s := art.Sprite()
	b.Run(fmt.Sprintf("%s/%dx", name, scale), func(b *testing.B) {
		b.Run("Sprite", func(b *testing.B) {
			for b.Loop() {
				screen.DrawSprite(x, y, s, scale)
			}
		})
		b.Run("Canvas", func(b *testing.B) {
			for b.Loop() {
				screen.DrawCanvas(x, y, art, scale)
			}
		})
	})
}

// Reverse the sweep every other round so x=7 and x=8 take turns going first.
func alignmentOffsets(first, last int) []int {
	offsets := make([]int, last-first+1)
	for i := range offsets {
		offsets[i] = first + i
	}
	if os.Getenv("TGO_BENCH_ALIGNMENT_REVERSE") == "1" {
		slices.Reverse(offsets)
	}
	return offsets
}

// BenchmarkDrawCanvas2xAlignment compares writes to the same backing pixels
// through a view and directly on its parent. Only the destination moves.
func BenchmarkDrawCanvas2xAlignment(b *testing.B) {
	m := mountains{art: canvas(b, mountainWidth, mountainHeight)}
	m.refresh(viewAt(0), false)
	const y = 9
	for _, width := range []int{982, 981, 983, 992} {
		root := canvas(b, width, 743)
		first, last := 7, 8
		if width == 982 {
			first, last = 0, 15
		}
		// Keep consecutive offsets on the same target and backing buffer.
		offsets := alignmentOffsets(first, last)
		for _, target := range []string{"View", "Root"} {
			for _, x := range offsets {
				dst, left, top := root, x, y+mountainY
				if target == "View" {
					dst = view(b, root, image.Rect(x, y, x+spaceWidth, y+spaceHeight))
					left, top = 0, mountainY
				}
				b.Run(fmt.Sprintf("w%d/x%d/%s", width, x, target), func(b *testing.B) {
					for b.Loop() {
						dst.DrawCanvas(left, top, m.art, mountainScale)
					}
				})
			}
		}
	}
}

// A 992-pixel row has a 3968-byte stride. With every other source
// column opaque, each store starts at the same offset modulo 16.
func BenchmarkDrawCanvas2xStores(b *testing.B) {
	root := canvas(b, 992, 743)
	art := canvas(b, mountainWidth, mountainHeight)
	for _, pattern := range []string{"Transparent", "Even", "Odd", "Opaque"} {
		art.ClearTransparent()
		switch pattern {
		case "Even", "Odd":
			first := 0
			if pattern == "Odd" {
				first = 1
			}
			for x := first; x < mountainWidth; x += 2 {
				art.FillRectangle(x, 0, x, mountainHeight-1, graphics.Yellow)
			}
		case "Opaque":
			art.Clear(graphics.Yellow)
		}
		for _, x := range alignmentOffsets(4, 11) {
			b.Run(fmt.Sprintf("%s/x%d", pattern, x), func(b *testing.B) {
				for b.Loop() {
					root.DrawCanvas(x, 9+mountainY, art, mountainScale)
				}
			})
		}
	}
}

func BenchmarkDrawCanvas(b *testing.B) {
	for _, tc := range []struct {
		name                string
		side, spacing, x, y int
	}{
		{"Small", 5, 1, 0, 0},
		{"Dense", 32, 1, 0, 0},
		{"Sparse", 32, 16, 0, 0},
		{"Clipped", 32, 1, -15, -9},
	} {
		art := canvas(b, tc.side, tc.side)
		art.ClearTransparent()
		for y := range tc.side {
			for x := 0; x < tc.side; x += tc.spacing {
				art.Pixel(x, y, graphics.Yellow)
			}
		}
		for scale := 1; scale <= 4; scale++ {
			screen := canvas(b, tc.side*scale, tc.side*scale)
			benchmarkDrawPair(b, tc.name, screen, art, tc.x, tc.y, scale)
		}
	}

	screen := canvas(b, spaceWidth, spaceHeight)
	// Split the Space Gophers artwork into a body and feet. Repeat the
	// body for a wider strip. Each operation draws one source at 4×.
	for _, tc := range []struct {
		rows   []string
		copies int
	}{
		{benchSpriteRows[:8], 1},
		{benchSpriteRows[8:], 1},
		{benchSpriteRows[:8], 4},
	} {
		tile := sprite(b, tc.rows, benchSpritePalette)
		w, h := tile.Width()*tc.copies, tile.Height()
		art := canvas(b, w, h)
		draw := func(mask string) {
			benchmarkDrawPair(b, fmt.Sprintf("%dx%d/%s", w, h, mask), screen, art, 1, 1, 4)
		}
		art.ClearTransparent()
		draw("Transparent")
		for y := range h {
			for x := y; x < w; x += tile.Width() {
				art.Pixel(x, y, graphics.Black)
			}
		}
		draw("Sparse")
		art.ClearTransparent()
		for i := range tc.copies {
			art.DrawSprite(i*tile.Width(), 0, tile, 1)
		}
		draw("Mixed")
		art.Clear(graphics.Green)
		draw("Opaque")
	}

	m := mountains{art: canvas(b, mountainWidth, mountainHeight)}
	m.refresh(viewAt(0), false)
	benchmarkDrawPair(b, "Mountain", screen, m.art, 0, mountainY, mountainScale)

	// The same mask is used for both methods, outside the timed loop.
	masked := func(name string, w, h int, visible func(x, y int) bool) {
		art := canvas(b, w, h)
		art.ClearTransparent()
		for y := range h {
			for x := range w {
				if visible(x, y) {
					art.Pixel(x, y, graphics.Green)
				}
			}
		}
		benchmarkDrawPair(b, name, screen, art, 1, 1, 2)
	}

	// A shelter with an open arch and scattered holes from damage.
	rng := rand.New(rand.NewPCG(1, 2))
	masked("Shelter", 48, 24, func(x, y int) bool {
		return (y < 14 || x < 14 || x >= 34) && rng.IntN(5) != 0
	})
	masked("Transparent", mountainWidth-1, mountainHeight, func(int, int) bool { return false })
	masked("Checkerboard", mountainWidth-1, mountainHeight, func(x, y int) bool { return (x+y)%2 == 0 })

	// Exercise partial groups on both narrow and mountain-sized rows.
	irregular := func(int, int) bool { return rng.IntN(2) == 0 }
	masked("Irregular", mountainWidth-1, mountainHeight, irregular)
	for _, width := range []int{3, 4, 7, 8, 11, 12, 13, 14, 15, 16, 19} {
		masked(fmt.Sprintf("Width%d", width), width, 12, irregular)
		masked(fmt.Sprintf("Sparse%d", width), width, 12, func(x, y int) bool { return x == 0 })
	}
}

// BenchmarkSmall2x compares one fully visible draw from the same pixels
// stored as a snapshot and as a live canvas.
func BenchmarkSmall2x(b *testing.B) {
	screen := canvas(b, spaceWidth, spaceHeight)
	for _, w := range []int{3, 4, 5, 6, 7, 8, 9, 12, 16} {
		for _, h := range []int{1, 7, 11, 12, 16} {
			art := canvas(b, w, h)
			draw := func(mask string) {
				benchmarkDrawPair(b, fmt.Sprintf("%dx%d/%s", w, h, mask), screen, art, 1, 1, 2)
			}
			art.ClearTransparent()
			draw("Transparent")
			for y := range h {
				art.Pixel(0, y, graphics.Black)
			}
			draw("Sparse")
			art.ClearTransparent()
			// This sequence mixes opaque and transparent cells even at 3×1.
			rng := rand.New(rand.NewPCG(1, 6))
			for y := range h {
				for x := range w {
					if rng.IntN(2) != 0 {
						art.Pixel(x, y, graphics.Green)
					}
				}
			}
			draw("Mixed")
			art.Clear(graphics.Green)
			draw("Opaque")
		}
	}
}

func BenchmarkSmallArt(b *testing.B) {
	screen := canvas(b, spaceWidth, spaceHeight)
	draw := func(name string, s *graphics.Sprite) {
		art := canvas(b, s.Width(), s.Height())
		art.ClearTransparent()
		art.DrawSprite(0, 0, s, 1)
		benchmarkDrawPair(b, name, screen, art, 1, 1, 2)
	}
	draw("GlyphA", sprite(b, []string{
		" +++ ", "+   +", "+   +", "+++++", "+   +", "+   +", "+   +",
	}, benchSpritePalette))
	draw("Glyph1", sprite(b, []string{
		"  +  ", " ++  ", "  +  ", "  +  ", "  +  ", "  +  ", " +++ ",
	}, benchSpritePalette))
	normal, charged, enemy := projectileBoxes()
	draw("Laser", layeredSprite(b, 5, 11, normal))
	draw("Charged", layeredSprite(b, 5, 11, charged))
	draw("Shot", layeredSprite(b, 7, 12, enemy))
}

func BenchmarkSmallControls(b *testing.B) {
	screen := canvas(b, spaceWidth, spaceHeight)
	normal, _, _ := projectileBoxes()
	s := layeredSprite(b, 5, 11, normal)
	art := canvas(b, s.Width(), s.Height())
	art.ClearTransparent()
	art.DrawSprite(0, 0, s, 1)
	for _, scale := range []int{1, 3, 4} {
		benchmarkDrawPair(b, "Laser", screen, art, 1, 1, scale)
	}
	benchmarkDrawPair(b, "Clipped", screen, art, -1, -1, 2)
	b.Run("Flipped", func(b *testing.B) {
		for b.Loop() {
			screen.DrawSpriteFlipped(1, 1, s, 2, graphics.FlipHorizontal|graphics.FlipVertical)
		}
	})
	sheet := canvas(b, s.Width()+2, s.Height())
	sheet.ClearTransparent()
	sheet.DrawSprite(1, 0, s, 1)
	frame := image.Rect(1, 0, 1+s.Width(), s.Height())
	atlas := sheet.Sprite()
	b.Run("Region", func(b *testing.B) {
		for b.Loop() {
			screen.DrawSpriteRegion(1, 1, atlas, frame, 2, graphics.FlipNone)
		}
	})
}

// BenchmarkNativeDisk exercises opaque runs of varying lengths and
// transparent margins on both sides of each row.
func BenchmarkNativeDisk(b *testing.B) {
	screen := canvas(b, spaceWidth, spaceHeight)
	for _, size := range []int{49, 61} {
		art := canvas(b, size, size)
		art.ClearTransparent()
		center := size / 2
		art.FillCircle(center, center, center-2, graphics.Black)
		art.FillCircle(center+4, center+4, center-4, graphics.Green)
		benchmarkDrawPair(b, fmt.Sprintf("%dx%d", size, size), screen, art, 1, 1, 1)
	}
}
