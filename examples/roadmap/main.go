// Command roadmap draws a road and a walking trail through a park.
package main

import (
	"image"
	"log"

	graphics "github.com/cliffom/turbo-graphics"
)

func main() {
	screen, err := graphics.New(320, 180)
	if err != nil {
		log.Fatal(err)
	}

	// Try width 5 on the road or LineDotted on the center line.
	surface := graphics.LineStyle{Width: 9}
	center := graphics.LineStyle{Pattern: graphics.LineDashed}
	drawMap(screen, surface, center)

	options := graphics.WindowOptions{Title: "Road Map", InitialScale: 3, IntegerScale: true}
	if err := screen.ShowWithOptions(options); err != nil {
		log.Fatal(err)
	}
}

func drawMap(screen *graphics.Canvas, surface, center graphics.LineStyle) {
	screen.Clear(graphics.RGB(48, 118, 78))
	screen.TextScaled(20, 16, "PINE", 2, graphics.White)
	screen.TextScaled(20, 40, "PARK", 2, graphics.White)
	for _, p := range []image.Point{{36, 86}, {58, 82}, {80, 90}, {102, 80}, {186, 94}, {204, 86}, {278, 105}} {
		screen.FillRectangle(p.X-1, p.Y, p.X+1, p.Y+5, graphics.Brown)
		screen.FillCircle(p.X, p.Y-4, 7, graphics.RGB(24, 78, 56))
		screen.FillCircle(p.X-2, p.Y-6, 4, graphics.RGB(101, 183, 89))
	}
	screen.FillEllipse(242, 92, 30, 18, graphics.RGB(35, 104, 167))
	screen.Text(228, 85, "LAKE", graphics.White)
	screen.Text(24, 132, "WALKING TRAIL", graphics.Yellow)

	road := []image.Point{{24, 112}, {146, 112}, {146, 48}, {296, 48}}
	trail := graphics.LineStyle{Width: 2, Pattern: graphics.LineDotted}
	screen.PolylineWithStyle(road, surface, graphics.DarkGray)
	screen.PolylineWithStyle(road, center, graphics.White)
	screen.LineWithStyle(24, 152, 296, 152, trail, graphics.Yellow)
}
