// Command house draws a cottage below a mountain ridge.
package main

import (
	"image"
	"log"

	graphics "github.com/cliffom/turbo-graphics"
)

func main() {
	screen, err := graphics.New(640, 480)
	if err != nil {
		log.Fatal(err)
	}
	screen.Clear(graphics.RGB(255, 216, 164))
	screen.FillCircle(510, 100, 48, graphics.Yellow)
	ridge := []image.Point{{0, 210}, {115, 82}, {220, 190}, {430, 120}, {550, 218}, {639, 142}}
	screen.Polyline(ridge, graphics.Brown)
	screen.FillRectangle(0, 350, 639, 479, graphics.RGB(99, 158, 109))

	wall := graphics.RGB(255, 245, 216)
	frame := graphics.RGB(42, 49, 76)
	screen.FillRectangle(180, 245, 460, 395, wall)
	screen.Rectangle(180, 245, 460, 395, frame)

	// Move the peak by changing the middle point. Both calls use it.
	roof := []image.Point{{150, 245}, {320, 110}, {490, 245}}
	screen.FillPolygon(roof, graphics.LightRed)
	screen.Polygon(roof, frame)

	screen.FillRectangle(218, 285, 282, 395, frame)
	screen.FillCircle(269, 344, 4, graphics.Yellow)

	// Try 0 or 40 to change the window corners.
	radius := 16
	screen.FillRoundRectangle(327, 285, 423, 365, radius, graphics.LightCyan)
	screen.RoundRectangle(327, 285, 423, 365, radius, frame)
	screen.Line(375, 285, 375, 365, frame)
	screen.Line(327, 325, 423, 325, frame)

	options := graphics.WindowOptions{Title: "Draw a House"}
	if err := screen.ShowWithOptions(options); err != nil {
		log.Fatal(err)
	}
}
