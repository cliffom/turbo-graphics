// Command quilt draws eight patches with repeating patterns.
package main

import (
	"image"
	"log"

	graphics "github.com/cliffom/turbo-graphics"
)

func patterns() (graphics.FillStyle, graphics.FillStyle) {
	// Try 0b00111100 on the first row, or turn the stripes vertical.
	diamond := graphics.FillStyle{
		Pattern: graphics.FillCustom,
		Rows: [8]byte{
			0b00011000,
			0b00111100,
			0b01111110,
			0b11111111,
			0b11111111,
			0b01111110,
			0b00111100,
			0b00011000,
		},
	}
	stripes := graphics.FillStyle{Pattern: graphics.FillHorizontal}
	return diamond, stripes
}

func main() {
	screen, err := graphics.New(320, 180)
	if err != nil {
		log.Fatal(err)
	}
	diamond, stripes := patterns()
	drawQuilt(screen, diamond, stripes)
	options := graphics.WindowOptions{Title: "Patchwork Quilt", InitialScale: 3, IntegerScale: true}
	if err := screen.ShowWithOptions(options); err != nil {
		log.Fatal(err)
	}
}

func drawQuilt(screen *graphics.Canvas, diamond, stripes graphics.FillStyle) {
	teal := graphics.RGB(10, 99, 112)
	berry := graphics.RGB(154, 39, 85)
	peach := graphics.RGB(255, 185, 133)
	screen.Clear(graphics.RGB(29, 25, 63))
	screen.Text(108, 5, "PATCHWORK QUILT", graphics.White)
	stitch := graphics.LineStyle{Pattern: graphics.LineDashed}
	screen.LineWithStyle(16, 11, 96, 11, stitch, peach)
	screen.LineWithStyle(303, 11, 223, 11, stitch, peach)
	screen.LineWithStyle(16, 171, 303, 171, stitch, peach)

	screen.FillRectangle(16, 24, 79, 87, graphics.Blue)
	screen.FillRectangleWithStyle(16, 24, 79, 87, diamond, graphics.Yellow)
	screen.Rectangle(16, 24, 79, 87, graphics.White)

	screen.FillRectangle(92, 24, 155, 87, teal)
	screen.FillRectangleWithStyle(92, 24, 155, 87, stripes, graphics.LightCyan)
	screen.Rectangle(92, 24, 155, 87, graphics.White)

	checks := graphics.FillStyle{Pattern: graphics.FillCheckerboard}
	hatch := graphics.FillStyle{Pattern: graphics.FillHatch}
	cross := graphics.FillStyle{Pattern: graphics.FillCrossHatch}

	screen.FillCircle(199, 55, 31, berry)
	screen.FillCircleWithStyle(199, 55, 31, checks, peach)
	screen.Circle(199, 55, 31, graphics.White)

	screen.FillEllipse(274, 55, 30, 23, graphics.Blue)
	screen.FillEllipseWithStyle(274, 55, 30, 23, cross, graphics.LightCyan)
	screen.Ellipse(274, 55, 30, 23, graphics.White)

	screen.FillRoundRectangle(16, 100, 79, 163, 14, berry)
	screen.FillRoundRectangleWithStyle(16, 100, 79, 163, 14, hatch, peach)
	screen.RoundRectangle(16, 100, 79, 163, 14, graphics.White)

	kite := []image.Point{{124, 100}, {155, 131}, {124, 163}, {92, 131}}
	screen.FillPolygon(kite, graphics.Blue)
	screen.FillPolygonWithStyle(kite, cross, graphics.Yellow)
	screen.Polygon(kite, graphics.White)

	screen.PieSlice(199, 131, 31, 90, 360, teal)
	screen.PieSliceWithStyle(199, 131, 31, 90, 360, checks, graphics.LightCyan)
	screen.Arc(199, 131, 31, 90, 360, graphics.White)
	screen.Polyline([]image.Point{{199, 100}, {199, 131}, {230, 131}}, graphics.White)

	screen.Sector(274, 131, 30, 23, 0, 270, berry)
	screen.SectorWithStyle(274, 131, 30, 23, 0, 270, hatch, peach)
	screen.EllipticalArc(274, 131, 30, 23, 0, 270, graphics.White)
	screen.Polyline([]image.Point{{304, 131}, {274, 131}, {274, 154}}, graphics.White)
}
