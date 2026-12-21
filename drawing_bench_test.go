package graphics_test

import (
	"image"
	"testing"

	graphics "github.com/cliffom/turbo-graphics"
)

// Use the same canvas as BenchmarkFillRectangle and the Gotris replay.
const (
	benchWidth  = 900
	benchHeight = 612
)

func BenchmarkNewCanvas(b *testing.B) {
	// Keep the pixel buffer small so construction costs remain visible.
	for b.Loop() {
		if _, err := graphics.New(16, 16); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkPixel(b *testing.B) {
	c := canvas(b, benchWidth, benchHeight)
	var ink graphics.Color
	for b.Loop() {
		ink++
		c.Pixel(10, 10, ink)
	}
	want := graphics.RGB(byte(ink>>16), byte(ink>>8), byte(ink))
	if got := c.GetPixel(10, 10); got != want {
		b.Fatalf("pixel = %06x, want %06x", got, want)
	}
}

func BenchmarkPixelClipped(b *testing.B) {
	c := canvas(b, benchWidth, benchHeight)
	for b.Loop() {
		c.Pixel(-1, 10, graphics.White)
	}
}

// One operation redraws the entire canvas through individual Pixel calls.
func BenchmarkPixelFrame(b *testing.B) {
	c := canvas(b, benchWidth, benchHeight)
	var ink graphics.Color
	for b.Loop() {
		ink++
		for y := range benchHeight {
			for x := range benchWidth {
				c.Pixel(x, y, ink+graphics.Color(x+y))
			}
		}
	}
}

// Capture one opaque 960×720 frame into a reusable image. GetPixel cannot
// distinguish transparent pixels from opaque black.
func BenchmarkReadPixels(b *testing.B) {
	c := canvas(b, spaceWidth, spaceHeight)
	drawPlanet(c, 1)
	frame := image.NewRGBA(image.Rect(0, 0, spaceWidth, spaceHeight))
	b.Run("GetPixel", func(b *testing.B) {
		for b.Loop() {
			for y := range spaceHeight {
				for x := range spaceWidth {
					ink := c.GetPixel(x, y)
					i := frame.PixOffset(x, y)
					frame.Pix[i], frame.Pix[i+1], frame.Pix[i+2], frame.Pix[i+3] =
						byte(ink>>16), byte(ink>>8), byte(ink), 255
				}
			}
		}
	})
	b.Run("ReadPixels", func(b *testing.B) {
		for b.Loop() {
			c.ReadPixels(frame.Pix)
		}
	})
}

func BenchmarkShapes(b *testing.B) {
	for _, tc := range []struct {
		name string
		draw func(*graphics.Canvas, graphics.Color)
	}{
		{"ShortLine", func(c *graphics.Canvas, ink graphics.Color) { c.Line(10, 10, 25, 18, ink) }},
		{"LongLine", func(c *graphics.Canvas, ink graphics.Color) { c.Line(0, 0, benchWidth-1, benchHeight-1, ink) }},
		{"Polyline", func(c *graphics.Canvas, ink graphics.Color) {
			c.Polyline([]image.Point{{50, 250}, {250, 50}, {450, 250}}, ink)
		}},
		{"Polygon", func(c *graphics.Canvas, ink graphics.Color) {
			c.Polygon([]image.Point{{50, 250}, {250, 50}, {450, 250}}, ink)
		}},
		{"FillPolygon", func(c *graphics.Canvas, ink graphics.Color) {
			c.FillPolygon([]image.Point{{50, 250}, {250, 50}, {450, 250}}, ink)
		}},
		{"Arc", func(c *graphics.Canvas, ink graphics.Color) { c.Arc(450, 306, 100, 0, 90, ink) }},
		{"EllipticalArc", func(c *graphics.Canvas, ink graphics.Color) { c.EllipticalArc(450, 306, 160, 80, 300, 60, ink) }},
		{"PieSlice", func(c *graphics.Canvas, ink graphics.Color) { c.PieSlice(450, 306, 100, 0, 90, ink) }},
		{"Sector", func(c *graphics.Canvas, ink graphics.Color) { c.Sector(450, 306, 160, 80, 300, 60, ink) }},
		{"RoundRectangle", func(c *graphics.Canvas, ink graphics.Color) { c.RoundRectangle(250, 206, 650, 406, 32, ink) }},
		{"FillRoundRectangle", func(c *graphics.Canvas, ink graphics.Color) { c.FillRoundRectangle(250, 206, 650, 406, 32, ink) }},
		{"Circle", func(c *graphics.Canvas, ink graphics.Color) { c.Circle(benchWidth/2, benchHeight/2, 100, ink) }},
		{"Ellipse", func(c *graphics.Canvas, ink graphics.Color) { c.Ellipse(benchWidth/2, benchHeight/2, 160, 80, ink) }},
		{"FillCircle", func(c *graphics.Canvas, ink graphics.Color) { c.FillCircle(benchWidth/2, benchHeight/2, 100, ink) }},
		{"FillEllipse", func(c *graphics.Canvas, ink graphics.Color) { c.FillEllipse(benchWidth/2, benchHeight/2, 160, 80, ink) }},
	} {
		b.Run(tc.name, func(b *testing.B) {
			c := canvas(b, benchWidth, benchHeight)
			var ink graphics.Color
			for b.Loop() {
				ink++
				tc.draw(c, ink)
			}
		})
	}
}

func BenchmarkLineBaseline(b *testing.B) {
	const m = graphics.MaxCoordinate
	road := []image.Point{{24, 112}, {146, 112}, {146, 48}, {296, 48}}
	c := canvas(b, 320, 180)
	b.Run("ReversedSteep", func(b *testing.B) {
		for b.Loop() {
			c.Line(90, 179, 10, 0, graphics.White)
		}
	})
	b.Run("Far", func(b *testing.B) {
		for b.Loop() {
			c.Line(-m, -m, m, m, graphics.White)
		}
	})
	b.Run("Road", func(b *testing.B) {
		for b.Loop() {
			c.Polyline(road, graphics.White)
		}
	})
}

func BenchmarkLineWithStyle(b *testing.B) {
	const m = graphics.MaxCoordinate
	for _, tc := range []struct {
		name           string
		x0, y0, x1, y1 int
		style          graphics.LineStyle
	}{
		{"Dashes", 0, 0, 899, 611, graphics.LineStyle{Pattern: graphics.LineDashed}},
		{"ReversedDots", 899, 611, 0, 0, graphics.LineStyle{Width: 2, Pattern: graphics.LineDotted}},
		{"Hidden", -m, 0, -8, 12, graphics.LineStyle{Pattern: graphics.LineDashed}},
		{"FarDots", -m, 0, m, 0, graphics.LineStyle{Pattern: graphics.LineDotted}},
		{"One", 0, 0, 899, 611, graphics.LineStyle{Width: 1}},
		{"Even", 0, 0, 899, 611, graphics.LineStyle{Width: 2}},
		{"Odd", 0, 0, 899, 611, graphics.LineStyle{Width: 9}},
		{"Road", 0, 112, 899, 112, graphics.LineStyle{Width: 9}},
		{"Far", -m, -m, m, m, graphics.LineStyle{Width: 3}},
	} {
		b.Run(tc.name, func(b *testing.B) {
			c := canvas(b, benchWidth, benchHeight)
			for b.Loop() {
				c.LineWithStyle(tc.x0, tc.y0, tc.x1, tc.y1, tc.style, graphics.White)
			}
		})
	}
}

func BenchmarkPolylineWithStyle(b *testing.B) {
	const m = graphics.MaxCoordinate
	road := []image.Point{{24, 112}, {146, 112}, {146, 48}, {296, 48}}
	center := graphics.LineStyle{Pattern: graphics.LineDashed}
	for _, tc := range []struct {
		name   string
		points []image.Point
		style  graphics.LineStyle
	}{
		{"Road", road, graphics.LineStyle{Width: 9}},
		{"Center", road, center},
		{"Dots", road, graphics.LineStyle{Width: 2, Pattern: graphics.LineDotted}},
		{"Repeated", []image.Point{{24, 112}, {146, 112}, {146, 112}, {146, 48}, {146, 48}, {296, 48}}, center},
		{"Far", []image.Point{{-m, -1}, {-m, 112}, {146, 112}, {146, 48}, {296, 48}}, center},
	} {
		b.Run(tc.name, func(b *testing.B) {
			c := canvas(b, 320, 180)
			for b.Loop() {
				c.PolylineWithStyle(tc.points, tc.style, graphics.White)
			}
		})
	}
}

var skylineHeights = [...]int{48, 80, 56, 104, 64, 88}

func BenchmarkSkylineLines(b *testing.B) {
	c := canvas(b, 320, 180)
	b.ReportAllocs()
	for b.Loop() {
		x := 24
		for _, height := range skylineHeights {
			roof := 144 - height
			c.Line(x, 144, x, roof, graphics.White)
			c.Line(x, roof, x+32, roof, graphics.White)
			c.Line(x+32, roof, x+32, 144, graphics.White)
			x += 32 + 12
		}
	}
}

func BenchmarkPenAbsolute(b *testing.B) {
	p := canvas(b, 320, 180).Pen(graphics.White)
	b.ReportAllocs()
	for b.Loop() {
		p.MoveTo(24, 144)
		x := 24
		for _, height := range skylineHeights {
			p.LineTo(x, 144-height)
			p.LineTo(x+32, 144-height)
			p.LineTo(x+32, 144)
			x += 32 + 12
			p.MoveTo(x, 144)
		}
	}
}

func BenchmarkPenRelative(b *testing.B) {
	p := canvas(b, 320, 180).Pen(graphics.White)
	b.ReportAllocs()
	for b.Loop() {
		p.MoveTo(24, 144)
		for _, height := range skylineHeights {
			p.LineBy(0, -height)
			p.LineBy(32, 0)
			p.LineBy(0, height)
			p.MoveBy(12, 0)
		}
	}
}

func BenchmarkLineInk(b *testing.B) {
	c := canvas(b, 320, 180)
	b.ReportAllocs()
	for b.Loop() {
		c.Line(2, 3, 3, 3, graphics.Yellow)
		c.Line(3, 3, 3, 2, graphics.LightCyan)
	}
}

func BenchmarkPenInk(b *testing.B) {
	p := canvas(b, 320, 180).Pen(graphics.Yellow)
	b.ReportAllocs()
	for b.Loop() {
		p.MoveTo(2, 3)
		p.SetInk(graphics.Yellow)
		p.LineTo(3, 3)
		p.SetInk(graphics.LightCyan)
		p.LineTo(3, 2)
	}
}
