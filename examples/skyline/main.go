// Command skyline draws six buildings with separate pens for walls and lights.
package main

import (
	"image"
	"log"

	graphics "github.com/cliffom/turbo-graphics"
)

// Try 72 instead of 48. Restore 48, then try a gap of 16.
var heights = []int{48, 80, 56, 104, 64, 88}

const gap = 12

func main() {
	screen, err := graphics.New(320, 180)
	if err != nil {
		log.Fatal(err)
	}
	drawSkyline(screen, heights, gap)

	options := graphics.WindowOptions{Title: "Skyline", InitialScale: 3, IntegerScale: true}
	if err := screen.ShowWithOptions(options); err != nil {
		log.Fatal(err)
	}
}

func drawSkyline(screen *graphics.Canvas, heights []int, gap int) {
	screen.Clear(graphics.RGB(15, 22, 52))
	walls := screen.Pen(graphics.White)
	lights := screen.Pen(graphics.Yellow)
	walls.MoveTo(24, 144)
	for _, height := range heights {
		left := walls.Position()
		walls.LineBy(0, -height)
		walls.LineBy(32, 0)
		walls.LineBy(0, height)
		walls.MoveBy(gap, 0)
		drawLights(lights, left, height)
	}
}

func drawLights(lights *graphics.Pen, left image.Point, height int) {
	for y := left.Y - 12; y > left.Y-height+4; y -= 12 {
		lights.SetInk(graphics.Yellow)
		lights.MoveTo(left.X+6, y)
		lights.LineTo(left.X+11, y)
		lights.SetInk(graphics.LightCyan)
		lights.MoveTo(left.X+21, y-3)
		lights.LineTo(left.X+26, y-3)
	}
}
