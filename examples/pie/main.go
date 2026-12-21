// Command pie highlights one slice of a chart and stretches it into an oval.
package main

import (
	"log"

	graphics "github.com/cliffom/turbo-graphics"
)

func main() {
	screen, err := graphics.New(640, 360)
	if err != nil {
		log.Fatal(err)
	}
	screen.Clear(graphics.RGB(25, 32, 54))

	// From 0 degrees on the right to 90 at the top is the upper-right
	// quarter. Try 60 instead of 90 to move the edge between two slices.
	angle := 90
	screen.PieSlice(165, 165, 112, 180, 360, graphics.LightBlue)
	screen.PieSlice(165, 165, 112, angle, 180, graphics.LightRed)
	screen.PieSlice(165, 165, 112, 0, angle, graphics.Yellow)
	screen.Arc(165, 165, 112, 0, angle, graphics.White)
	screen.Text(123, 302, "Three slices", graphics.White)

	// Keep the angles and change the horizontal and vertical radii.
	screen.Ellipse(466, 165, 138, 76, graphics.DarkGray)
	screen.Sector(466, 165, 138, 76, 0, angle, graphics.Yellow)
	screen.EllipticalArc(466, 165, 138, 76, 0, angle, graphics.White)
	screen.Text(393, 302, "Same slice on an oval", graphics.White)

	options := graphics.WindowOptions{Title: "Pie Chart"}
	if err := screen.ShowWithOptions(options); err != nil {
		log.Fatal(err)
	}
}
