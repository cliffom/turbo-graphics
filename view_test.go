package graphics_test

import (
	"bytes"
	"image"
	"math"
	"testing"

	graphics "github.com/cliffom/turbo-graphics"
)

func view(t testing.TB, c *graphics.Canvas, r image.Rectangle) *graphics.Canvas {
	t.Helper()
	v, err := c.View(r)
	if err != nil {
		t.Fatal(err)
	}
	if v.Size() != r.Size() {
		t.Fatalf("size = %v, want %v", v.Size(), r.Size())
	}
	return v
}

func TestViewBounds(t *testing.T) {
	root := guarded(t, 9, 7)
	before := packed(root)
	r := image.Rect(2, 1, 7, 5)
	panel := view(t, root, r)
	view(t, root, image.Rect(0, 0, 9, 7))
	view(t, root, image.Rect(8, 6, 9, 7))
	reject := func(c *graphics.Canvas, b image.Rectangle) {
		t.Helper()
		if v, err := c.View(b); v != nil || err == nil {
			t.Fatalf("accepted %v", b)
		}
	}
	reject(nil, r)
	reject(&graphics.Canvas{}, r)
	for _, b := range []image.Rectangle{
		{}, image.Rect(1, 1, 1, 3), image.Rect(1, 1, 2, 1),
		{Min: image.Pt(3, 1), Max: image.Pt(2, 3)}, {Min: image.Pt(1, 3), Max: image.Pt(2, 2)},
		image.Rect(-1, 0, 1, 1), image.Rect(0, -1, 1, 1), image.Rect(0, 0, 6, 4), image.Rect(0, 0, 5, 5),
		image.Rect(math.MinInt, math.MinInt, math.MaxInt, math.MaxInt),
		{Min: image.Pt(math.MaxInt, 1), Max: image.Pt(math.MinInt, 2)},
	} {
		reject(panel, b)
	}
	if !bytes.Equal(before, packed(root)) {
		t.Fatal("construction changed pixels")
	}
}

func TestViewSharing(t *testing.T) {
	root := guarded(t, 9, 7)
	want := packed(root)
	panel := view(t, root, image.Rect(2, 1, 7, 5))
	standalone := canvas(t, 5, 4)
	drawPanel(standalone)
	drawPanel(panel)
	replacePanel(want, 9, image.Pt(2, 1), standalone)
	if !bytes.Equal(want, packed(root)) || !bytes.Equal(packed(panel), packed(standalone)) {
		t.Fatal("reference panel differs")
	}
	alias := *panel
	alias.Pixel(0, 0, graphics.Red)
	pixel(t, root, 2, 1, graphics.Red)
	root.Pixel(6, 4, graphics.White)
	pixel(t, panel, 4, 3, graphics.White)
	child := view(t, &alias, image.Rect(1, 1, 4, 3))
	sibling := view(t, root, image.Rect(4, 2, 8, 6))
	want = packed(root)
	child.ClearTransparent()
	control := canvas(t, 3, 2)
	control.ClearTransparent()
	replacePanel(want, 9, image.Pt(3, 2), control)
	if !bytes.Equal(want, packed(root)) {
		t.Fatal("nested clear escaped")
	}
	child.Line(-4, 0, 8, 0, graphics.Cyan)
	control.Line(-4, 0, 8, 0, graphics.Cyan)
	replacePanel(want, 9, image.Pt(3, 2), control)
	if !bytes.Equal(want, packed(root)) {
		t.Fatal("nested line escaped")
	}
	pixel(t, sibling, 0, 0, graphics.Cyan)
	sibling.Pixel(1, 1, graphics.Blue)
	pixel(t, child, 2, 1, graphics.Blue)
	before := packed(root)
	sibling.DrawCanvas(0, 0, child, 1)
	if !bytes.Equal(before, packed(root)) {
		t.Fatal("alias copied")
	}
	orphan := func() *graphics.Canvas { return view(t, canvas(t, 8, 8), image.Rect(1, 1, 3, 3)) }()
	orphan.Clear(graphics.Green)
	pixel(t, orphan, 1, 1, graphics.Green)
}

func BenchmarkViewCreate(b *testing.B) {
	c := canvas(b, 1024, 768)
	for _, r := range []image.Rectangle{image.Rect(1, 1, 2, 2), image.Rect(7, 9, 967, 729)} {
		b.Run(r.Size().String(), func(b *testing.B) {
			for b.Loop() {
				if _, err := c.View(r); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkPanelView(b *testing.B) {
	v := view(b, canvas(b, 320, 180), image.Rect(12, 44, 148, 148))
	for b.Loop() {
		tracePanel(v)
	}
}

func BenchmarkPanelStandalone(b *testing.B) {
	c := canvas(b, 136, 104)
	for b.Loop() {
		tracePanel(c)
	}
}

func TestPanelViewAllocations(t *testing.T) {
	control := canvas(t, 136, 104)
	v := view(t, canvas(t, 320, 180), image.Rect(12, 44, 148, 148))
	want := testing.AllocsPerRun(100, func() { tracePanel(control) })
	if got := testing.AllocsPerRun(100, func() { tracePanel(v) }); got != want || want != 0 {
		t.Fatalf("view %g, standalone %g", got, want)
	}
}
