package graphics_test

import (
	"bytes"
	"image"
	"math"
	"testing"

	graphics "github.com/cliffom/turbo-graphics"
)

// A second, offset origin catches accidental alignment to an enclosing canvas.
func panelAt(t testing.TB, root *graphics.Canvas, r image.Rectangle, nested bool) *graphics.Canvas {
	t.Helper()
	if nested {
		outer := r.Inset(-1)
		root = view(t, root, outer)
		r = r.Sub(outer.Min)
	}
	return view(t, root, r)
}

func checkPanel(t *testing.T, root, control *graphics.Canvas, at image.Point, want []byte) {
	t.Helper()
	w := root.Size().X
	replacePanel(want, w, at, control)
	got := packed(root)
	for i, v := range got {
		if v != want[i] {
			t.Fatalf("parent (%d,%d) channel %d = %d, want %d", i/4%w, i/4/w, i%4, v, want[i])
		}
	}
}

func TestViewDrawing(t *testing.T) {
	const ink = graphics.Yellow
	const limit = graphics.MaxCoordinate
	path := []image.Point{{-4, 2}, {6, -2}, {6, -2}, {12, 6}, {3, 12}}
	style := graphics.FillStyle{Pattern: graphics.FillCustom, Rows: [8]byte{0x81, 0x12, 0x48, 0xb5, 0x61, 0xc3, 0x08, 0x55}}
	for name, nested := range map[string]bool{"direct": false, "nested": true} {
		t.Run(name, func(t *testing.T) {
			test := func(name string, draw func(*graphics.Canvas)) {
				t.Run(name, func(t *testing.T) {
					root := guarded(t, 17, 18)
					c := panelAt(t, root, image.Rect(3, 5, 12, 14), nested)
					control := guarded(t, 9, 9)
					c.ClearTransparent()
					c.DrawSprite(0, 0, control.Sprite(), 1)
					want := packed(root)
					draw(c)
					draw(control)
					checkPanel(t, root, control, image.Pt(3, 5), want)
					if !bytes.Equal(packed(c), packed(control)) {
						t.Fatal("local read differs")
					}
				})
			}
			test("pixel", func(c *graphics.Canvas) {
				c.Pixel(8, 8, ink)
				pixel(t, c, 8, 8, ink)
				pixel(t, c, 9, 8, graphics.Black)
			})
			test("outside", func(c *graphics.Canvas) { c.Pixel(-1, 0, ink) })
			test("clear", func(c *graphics.Canvas) { c.Clear(graphics.Black) })
			test("transparent", func(c *graphics.Canvas) { c.ClearTransparent() })
			test("reverse", func(c *graphics.Canvas) { c.Line(12, -1, -3, 7, ink) })
			test("limit", func(c *graphics.Canvas) { c.Line(-limit, -limit, limit, limit, ink) })
			test("wide", func(c *graphics.Canvas) { c.LineWithStyle(-1, -4, -1, 14, graphics.LineStyle{Width: 5}, ink) })
			test("path", func(c *graphics.Canvas) { c.Polyline(path, ink) })
			test("empty", func(c *graphics.Canvas) { c.Polyline(nil, ink) })
			test("invalid", func(c *graphics.Canvas) { c.Polygon([]image.Point{{0, 0}, {8, 8}, {math.MaxInt, 0}}, ink) })
			test("dashes", func(c *graphics.Canvas) {
				c.PolylineWithStyle(path, graphics.LineStyle{Pattern: graphics.LineDashed}, ink)
			})
			test("dots", func(c *graphics.Canvas) {
				c.PolylineWithStyle(path, graphics.LineStyle{Pattern: graphics.LineDotted, Width: 2}, ink)
			})
			test("polygon", func(c *graphics.Canvas) { c.Polygon(path, ink) })
			test("fill polygon", func(c *graphics.Canvas) { c.FillPolygon(path, ink) })
			test("rectangle", func(c *graphics.Canvas) { c.Rectangle(-1, 3, 5, 10, ink) })
			test("fill rectangle", func(c *graphics.Canvas) { c.FillRectangle(6, 5, -1, 10, ink) })
			test("rounded", func(c *graphics.Canvas) { c.RoundRectangle(1, 1, 11, 7, 4, ink) })
			test("fill rounded", func(c *graphics.Canvas) { c.FillRoundRectangle(1, -2, 11, 7, 2, ink) })
			test("circle", func(c *graphics.Canvas) { c.Circle(0, 5, 5, ink) })
			test("fill circle", func(c *graphics.Canvas) { c.FillCircle(0, 5, 5, ink) })
			test("ellipse", func(c *graphics.Canvas) { c.Ellipse(8, 2, 5, 3, ink) })
			test("flat", func(c *graphics.Canvas) { c.FillEllipse(4, 4, 0, 8, ink) })
			test("arc", func(c *graphics.Canvas) { c.Arc(1, 6, 6, 300, 120, ink) })
			test("oval", func(c *graphics.Canvas) { c.EllipticalArc(4, 3, 6, 2, 0, 360, ink) })
			test("point", func(c *graphics.Canvas) { c.EllipticalArc(4, 3, 0, 0, 0, 90, ink) })
			test("pie", func(c *graphics.Canvas) { c.PieSlice(4, 2, 7, 0, 270, ink) })
			test("sector", func(c *graphics.Canvas) { c.Sector(2, 4, 6, 0, 0, 270, ink) })
			test("tile rectangle", func(c *graphics.Canvas) { c.FillRectangleWithStyle(-1, -1, 10, 10, style, ink) })
			test("tile rounded", func(c *graphics.Canvas) { c.FillRoundRectangleWithStyle(-1, 1, 9, 9, 3, style, ink) })
			test("tile circle", func(c *graphics.Canvas) { c.FillCircleWithStyle(2, 2, 5, style, ink) })
			test("tile ellipse", func(c *graphics.Canvas) { c.FillEllipseWithStyle(6, 4, 6, 3, style, ink) })
			test("tile polygon", func(c *graphics.Canvas) { c.FillPolygonWithStyle(path, style, ink) })
			test("tile pie", func(c *graphics.Canvas) { c.PieSliceWithStyle(4, 4, 6, 20, 300, style, ink) })
			test("tile sector", func(c *graphics.Canvas) { c.SectorWithStyle(4, 4, 6, 4, 300, 120, style, ink) })
			for _, p := range []image.Point{{-3, 0}, {6, 0}, {0, -6}, {0, 5}} {
				test("text"+p.String(), func(c *graphics.Canvas) { c.Text(p.X, p.Y, "W", ink) })
				test("scaled"+p.String(), func(c *graphics.Canvas) { c.TextScaled(p.X, p.Y, "W", 2, ink) })
			}
			test("large", func(c *graphics.Canvas) { c.TextScaled(-4096, -12288, "W", 4096, ink) })
		})
	}
}

func TestViewPatternAndFlood(t *testing.T) {
	for _, nested := range []bool{false, true} {
		root := canvas(t, 17, 18)
		at := image.Pt(3, 5)
		c := panelAt(t, root, image.Rect(3, 5, 12, 14), nested)
		expected := canvas(t, 17, 18)
		for _, p := range []image.Point{{3, 5}, {11, 5}, {10, 6}, {3, 13}, {11, 13}} {
			expected.Pixel(p.X, p.Y, graphics.Red)
		}
		c.FillRectangleWithStyle(0, 0, 8, 8, graphics.FillStyle{Pattern: graphics.FillCustom, Rows: [8]byte{0x80, 1}}, graphics.Red)
		if !bytes.Equal(packed(root), packed(expected)) {
			t.Fatal("incorrect local pattern phase")
		}
		root.Clear(graphics.Black)
		control := canvas(t, 9, 9)
		want := packed(root)
		for _, op := range []func(*graphics.Canvas){
			func(c *graphics.Canvas) { c.FloodFill(-1, 0, graphics.Green) },
			func(c *graphics.Canvas) { c.FloodFill(4, 4, graphics.Black) },
			func(c *graphics.Canvas) { c.FloodFill(4, 4, graphics.Blue) },
			func(c *graphics.Canvas) { c.ClearTransparent() },
			func(c *graphics.Canvas) { c.Pixel(1, 0, graphics.Black) },
			func(c *graphics.Canvas) { c.Pixel(0, 1, graphics.Black) },
			func(c *graphics.Canvas) { c.FloodFill(0, 0, graphics.Red) },
			func(c *graphics.Canvas) { c.FloodFill(8, 8, graphics.Green) },
		} {
			op(c)
			op(control)
			checkPanel(t, root, control, at, want)
		}
	}
}

func TestViewPens(t *testing.T) {
	for _, nested := range []bool{false, true} {
		root := guarded(t, 17, 18)
		r := image.Rect(3, 5, 12, 14)
		c := panelAt(t, root, r, nested)
		other := view(t, root, r)
		control := canvas(t, 9, 9)
		c.Clear(graphics.Black)
		want := packed(root)
		a, b := c.Pen(graphics.Red), control.Pen(graphics.Red)
		second := c.Pen(graphics.Blue)
		if a.Position() != (image.Point{}) {
			t.Fatal("wrong origin")
		}
		for _, op := range []func(*graphics.Pen){
			func(p *graphics.Pen) { p.LineTo(12, 2) },
			func(p *graphics.Pen) { p.LineBy(0, 3) },
			func(p *graphics.Pen) { p.LineBy(math.MinInt, 1) },
			func(p *graphics.Pen) { p.LineTo(-1, 5) },
			func(p *graphics.Pen) { p.MoveBy(3, 1) },
		} {
			op(a)
			op(b)
			if a.Position() != b.Position() {
				t.Fatal("pen travel differs")
			}
			checkPanel(t, root, control, r.Min, want)
		}
		for _, target := range []*graphics.Canvas{other, root} {
			target.Clear(graphics.Green)
			control.Clear(graphics.Green)
			want = packed(root)
			if a.Position() != image.Pt(2, 6) || second.Position() != (image.Point{}) {
				t.Fatal("clear moved pen")
			}
			a.LineBy(0, 0)
			control.Pixel(2, 6, graphics.Red)
			checkPanel(t, root, control, r.Min, want)
			second.LineTo(0, 0)
			control.Pixel(0, 0, graphics.Blue)
			checkPanel(t, root, control, r.Min, want)
		}
	}
}

func TestViewDrawingAllocations(t *testing.T) {
	for _, nested := range []bool{false, true} {
		c := panelAt(t, canvas(t, 320, 180), image.Rect(12, 44, 148, 148), nested)
		control := canvas(t, 136, 104)
		a, b := c.Pen(graphics.Red), control.Pen(graphics.Red)
		for name, op := range map[string]func(*graphics.Canvas, *graphics.Pen){
			"trace": func(c *graphics.Canvas, _ *graphics.Pen) { tracePanel(c) },
			"clear": func(c *graphics.Canvas, _ *graphics.Pen) { c.Clear(graphics.Green) },
			"line":  func(c *graphics.Canvas, _ *graphics.Pen) { c.Line(-2, 5, 140, 90, graphics.White) },
			"fill": func(c *graphics.Canvas, _ *graphics.Pen) {
				c.FillCircleWithStyle(10, 5, 12, graphics.FillStyle{Pattern: graphics.FillHatch}, graphics.Blue)
			},
			"pen":  func(_ *graphics.Canvas, p *graphics.Pen) { p.MoveTo(0, 1); p.LineBy(7, 7) },
			"text": func(c *graphics.Canvas, _ *graphics.Pen) { c.Text(1, 1, "Go", graphics.Yellow) },
		} {
			want := testing.AllocsPerRun(100, func() { op(control, b) })
			got := testing.AllocsPerRun(100, func() { op(c, a) })
			if got != want || (name != "text" && want != 0) || !bytes.Equal(packed(c), packed(control)) {
				t.Fatalf("%s nested=%t allocations %g vs %g or pixels differ", name, nested, got, want)
			}
		}
	}
}
