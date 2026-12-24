package graphics_test

import (
	"fmt"
	"image"
	"slices"
	"testing"

	graphics "github.com/cliffom/turbo-graphics"
)

func TestStrokeViews(t *testing.T) {
	s := graphics.LineStyle{Width: 3, Pattern: graphics.CustomLinePattern(0xb0)}
	solid := graphics.LineStyle{Width: 2}
	const k = graphics.Yellow
	route := []image.Point{{20, 5}, {-1, 5}, {-1, 5}, {-1, -3}, {8, 16}, {6, 4}}
	// Draw independent controls translated by (3,5), then crop the center.
	test := func(name string, draw, control func(*graphics.Canvas)) {
		t.Run(name, func(t *testing.T) {
			big := canvas(t, 27, 24)
			big.ClearTransparent()
			control(big)
			expected := view(t, big, image.Rect(3, 5, 20, 18))
			standalone := canvas(t, 17, 13)
			standalone.ClearTransparent()
			draw(standalone)
			samePixels(t, standalone, expected)
			for _, at := range []image.Point{{3, 5}, {10, 11}} {
				r := image.Rectangle{Min: at, Max: at.Add(standalone.Size())}
				for _, nested := range []bool{false, true} {
					root := guarded(t, 27, 24)
					parent := root
					if nested {
						parent = view(t, root, image.Rect(1, 1, 27, 24))
					}
					child := view(t, parent, r.Sub(root.Size().Sub(parent.Size())))
					alias := *child
					sibling := view(t, root, r.Sub(image.Pt(1, 1)))
					alias.ClearTransparent()
					before := packed(root)
					draw(&alias)
					samePixels(t, child, expected)
					checkPanel(t, root, expected, at, before)
					samePixels(t, view(t, sibling, image.Rect(1, 1, 17, 13)), view(t, expected, image.Rect(0, 0, 16, 12)))
				}
			}
		})
	}
	test("ghost", func(c *graphics.Canvas) {
		c.RectangleWithStyle(-3, -5, 18, 16, graphics.LineStyle{Width: 2, Pattern: graphics.CustomLinePattern(0x78)}, ivory)
	}, ghostLines)
	test("button", func(c *graphics.Canvas) { c.CircleWithStyle(2, 0, 3, solid, buttonInk) }, buttonCircles)
	for _, kind := range []string{"line", "polyline", "polygon", "pen"} {
		path := make([]image.Point, len(route))
		for i, p := range route {
			path[i] = p.Add(image.Pt(3, 5))
		}
		if kind == "polygon" {
			path = append(path, path[0])
		}
		if kind == "line" {
			path = path[:2]
		}
		test(kind, func(c *graphics.Canvas) {
			switch kind {
			case "line":
				segment(route[0], route[1], s)(c, k)
			case "polyline":
				c.PolylineWithStyle(route, s, k)
			case "polygon":
				c.PolygonWithStyle(route, s, k)
			case "pen":
				p := c.Pen(k)
				p.SetStyle(s)
				p.MoveTo(20, 5)
				for _, q := range route[1:] {
					p.LineTo(q.X, q.Y)
				}
			}
		}, func(c *graphics.Canvas) { referenceStroke(path, s)(c, k) })
	}
	test("hidden", func(c *graphics.Canvas) {
		p := c.Pen(k)
		p.SetStyle(graphics.LineStyle{Pattern: graphics.CustomLinePattern(0x80)})
		p.MoveTo(-graphics.MaxCoordinate, -1)
		p.LineBy(0, 1)
		p.LineTo(16, 0)
	}, func(c *graphics.Canvas) {
		for _, x := range []int{3, 11, 19} {
			c.Pixel(x, 5, k)
		}
	})
	test("box", func(c *graphics.Canvas) { c.RectangleWithStyle(-1, 0, 17, 12, solid, k) }, func(c *graphics.Canvas) { c.Rectangle(2, 5, 20, 17, k); c.Rectangle(3, 6, 19, 16, k) })
	test("round", func(c *graphics.Canvas) { c.RoundRectangleWithStyle(-1, 0, 17, 12, 5, solid, k) }, func(c *graphics.Canvas) { c.RoundRectangle(2, 5, 20, 17, 5, k); c.RoundRectangle(3, 6, 19, 16, 4, k) })
	test("ellipse", func(c *graphics.Canvas) { c.EllipseWithStyle(8, 6, 10, 8, solid, k) }, func(c *graphics.Canvas) { c.Ellipse(11, 11, 10, 8, k); c.Ellipse(11, 11, 9, 7, k) })
	test("arc", func(c *graphics.Canvas) { c.ArcWithStyle(8, 6, 8, 300, 190, solid, k) }, func(c *graphics.Canvas) { c.Arc(11, 11, 8, 300, 190, k); c.Arc(11, 11, 7, 300, 190, k) })
	test("oval arc", func(c *graphics.Canvas) { c.EllipticalArcWithStyle(8, 6, 10, 8, 300, 190, solid, k) }, func(c *graphics.Canvas) {
		c.EllipticalArc(11, 11, 10, 8, 300, 190, k)
		c.EllipticalArc(11, 11, 9, 7, 300, 190, k)
	})
}

func BenchmarkStroke(b *testing.B) {
	route := []image.Point{{5, 6}, {120, 6}, {120, 130}, {300, 130}}
	for _, w := range []int{1, 2, 9} {
		s := graphics.LineStyle{Width: w, Pattern: graphics.CustomLinePattern(0xb0)}
		solid := graphics.LineStyle{Width: w}
		for _, tc := range []struct {
			name string
			draw func(*graphics.Canvas)
		}{
			{"Short", func(c *graphics.Canvas) { c.LineWithStyle(4, 8, 20, 8, s, ivory) }},
			{"Reversed", func(c *graphics.Canvas) { c.LineWithStyle(300, 100, 4, 8, s, ivory) }},
			{"Clipped", func(c *graphics.Canvas) {
				c.LineWithStyle(-20, 8, 330, 100, graphics.LineStyle{Width: w, Pattern: graphics.LineDashed}, ivory)
			}},
			{"Hidden", func(c *graphics.Canvas) { c.LineWithStyle(-graphics.MaxCoordinate, 1, -20, 20, s, ivory) }},
			{"Path", func(c *graphics.Canvas) { c.PolylineWithStyle(route, s, ivory) }},
			{"Pen", func(c *graphics.Canvas) {
				p := c.Pen(ivory)
				p.SetStyle(s)
				p.MoveTo(5, 6)
				for _, q := range route[1:] {
					p.LineTo(q.X, q.Y)
				}
			}},
			{"Polygon", func(c *graphics.Canvas) { c.PolygonWithStyle(route, s, ivory) }},
			{"Box", func(c *graphics.Canvas) { c.RectangleWithStyle(0, 0, 21, 21, s, ivory) }},
			{"Rounded", func(c *graphics.Canvas) { c.RoundRectangleWithStyle(32, 40, 287, 139, 16, solid, ivory) }},
			{"Circle", func(c *graphics.Canvas) { c.CircleWithStyle(88, 90, 24, solid, ivory) }},
			{"Ellipse", func(c *graphics.Canvas) { c.EllipseWithStyle(88, 90, 64, 32, solid, ivory) }},
			{"Arc", func(c *graphics.Canvas) { c.ArcWithStyle(88, 90, 24, 300, 180, solid, ivory) }},
			{"OvalArc", func(c *graphics.Canvas) { c.EllipticalArcWithStyle(88, 90, 64, 32, 300, 180, solid, ivory) }},
		} {
			root := canvas(b, 320, 180)
			tc.draw(root)
			for _, target := range []string{"Root", "View", "Nested"} {
				c := root
				if target != "Root" {
					c = panelAt(b, canvas(b, 330, 190), image.Rect(3, 5, 323, 185), target == "Nested")
				}
				tc.draw(c)
				if !slices.Equal(packed(root), packed(c)) {
					b.Fatal(tc.name, target)
				}
				b.Run(fmt.Sprintf("%s/%d/%s", tc.name, w, target), func(b *testing.B) {
					for b.Loop() {
						tc.draw(c)
					}
				})
			}
		}
	}
}
