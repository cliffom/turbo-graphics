package graphics_test

import (
	"bytes"
	"fmt"
	"image"
	"math"
	"testing"

	graphics "github.com/cliffom/turbo-graphics"
)

func TestViewBlits(t *testing.T) {
	art := guarded(t, 13, 5)
	source := guarded(t, 21, 12)
	src := panelAt(t, source, image.Rect(2, 3, 15, 8), true)
	src.ClearTransparent()
	src.DrawSprite(0, 0, art.Sprite(), 1)
	before := packed(source)
	snap, reference := src.Sprite(), art.Sprite()
	for _, scale := range []int{1, 2, 3, 4, math.MaxInt} {
		for _, p := range []image.Point{{1, 1}, {-3, 2}, {2, -2}, {51, 1}, {1, 19}, {math.MinInt, math.MinInt}, {math.MaxInt, 1}} {
			t.Run(fmt.Sprint(scale, p), func(t *testing.T) {
				draw := func(name string, fn func(dst, s *graphics.Canvas, pic *graphics.Sprite)) {
					t.Run(name, func(t *testing.T) {
						root := guarded(t, 65, 32)
						dst := panelAt(t, root, image.Rect(3, 5, 56, 26), true)
						control := canvas(t, 53, 21)
						control.Clear(graphics.Magenta)
						dst.Clear(graphics.Magenta)
						want := packed(root)
						fn(control, art, reference)
						fn(dst, src, snap)
						checkPanel(t, root, control, image.Pt(3, 5), want)
						if !bytes.Equal(packed(source), before) {
							t.Fatal("source changed")
						}
					})
				}
				draw("view", func(dst, s *graphics.Canvas, _ *graphics.Sprite) { dst.DrawCanvas(p.X, p.Y, s, scale) })
				draw("canvas", func(dst, _ *graphics.Canvas, _ *graphics.Sprite) { dst.DrawCanvas(p.X, p.Y, art, scale) })
				draw("sprite", func(dst, _ *graphics.Canvas, pic *graphics.Sprite) { dst.DrawSprite(p.X, p.Y, pic, scale) })
				for _, flip := range []graphics.Flip{graphics.FlipNone, graphics.FlipHorizontal, graphics.FlipVertical, graphics.FlipHorizontal | graphics.FlipVertical} {
					draw(fmt.Sprint("flip", flip), func(dst, _ *graphics.Canvas, pic *graphics.Sprite) { dst.DrawSpriteFlipped(p.X, p.Y, pic, scale, flip) })
					draw(fmt.Sprint("region", flip), func(dst, _ *graphics.Canvas, pic *graphics.Sprite) {
						dst.DrawSpriteRegion(p.X, p.Y, pic, image.Rect(1, 1, 12, 5), scale, flip)
					})
				}
				got, want := guarded(t, 53, 21), guarded(t, 53, 21)
				got.DrawCanvas(p.X, p.Y, src, scale)
				want.DrawCanvas(p.X, p.Y, art, scale)
				if !bytes.Equal(packed(got), packed(want)) || !bytes.Equal(packed(source), before) {
					t.Fatal("view to standalone differs")
				}
			})
		}
	}
}

func TestViewSiblingSnapshot(t *testing.T) {
	root := guarded(t, 15, 8)
	src := view(t, root, image.Rect(1, 1, 6, 5))
	dst := view(t, root, image.Rect(8, 2, 13, 6))
	src.ClearTransparent()
	src.Pixel(0, 0, graphics.Black)
	src.Pixel(4, 3, graphics.Red)
	dst.Clear(graphics.Blue)
	want := packed(root)
	dst.DrawCanvas(0, 0, src, 1)
	if !bytes.Equal(packed(root), want) {
		t.Fatal("disjoint views copied directly")
	}
	snap := src.Sprite()
	src.Clear(graphics.Green)
	want = packed(root)
	dst.DrawSprite(0, 0, snap, 1)
	control := canvas(t, 5, 4)
	control.Clear(graphics.Blue)
	control.Pixel(0, 0, graphics.Black)
	control.Pixel(4, 3, graphics.Red)
	checkPanel(t, root, control, image.Pt(8, 2), want)
}

func blitPair(t testing.TB, sourceView, destView, nested bool) (dst, src *graphics.Canvas) {
	t.Helper()
	if sourceView {
		src = panelAt(t, canvas(t, 19, 13), image.Rect(2, 3, 15, 11), nested)
	} else {
		src = canvas(t, 13, 8)
	}
	if destView {
		dst = panelAt(t, canvas(t, 47, 29), image.Rect(3, 4, 35, 24), nested)
	} else {
		dst = canvas(t, 32, 20)
	}
	src.ClearTransparent()
	src.FillRectangleWithStyle(0, 0, 12, 7, graphics.FillStyle{Pattern: graphics.FillCheckerboard}, graphics.Yellow)
	return dst, src
}

func BenchmarkViewBlit(b *testing.B) {
	for _, pair := range []struct {
		name             string
		src, dst, nested bool
	}{
		{"Standalone", false, false, false}, {"Source", true, false, false}, {"Destination", false, true, false}, {"Both", true, true, false}, {"Nested", true, true, true},
	} {
		b.Run(pair.name, func(b *testing.B) {
			dst, src := blitPair(b, pair.src, pair.dst, pair.nested)
			for b.Loop() {
				dst.DrawCanvas(1, 1, src, 2)
			}
		})
	}
}

func TestViewBlitAllocations(t *testing.T) {
	for _, nested := range []bool{false, true} {
		for _, pair := range [][2]bool{{false, false}, {true, false}, {false, true}, {true, true}} {
			dst, src := blitPair(t, pair[0], pair[1], nested)
			snap := src.Sprite()
			for _, scale := range []int{1, 2, 3, 4} {
				got := testing.AllocsPerRun(100, func() {
					dst.DrawCanvas(1, 1, src, scale)
					dst.DrawSprite(1, 1, snap, scale)
					dst.DrawSpriteFlipped(-1, 1, snap, scale, graphics.FlipHorizontal)
					dst.DrawSpriteRegion(2, -1, snap, image.Rect(1, 1, 12, 7), scale, graphics.FlipVertical)
				})
				if got != 0 {
					t.Fatalf("views %v nested %t scale %d allocated %g", pair, nested, scale, got)
				}
				pixel(t, dst, 1, 1, graphics.Yellow)
			}
		}
	}
}
