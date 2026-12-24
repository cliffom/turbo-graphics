// Command technical draws a mounting plate. Run go run ./examples/technical.
package main

import (
	"log"

	graphics "github.com/cliffom/turbo-graphics"
)

func main() {
	screen, err := graphics.New(320, 180)
	if err != nil {
		log.Fatal(err)
	}

	// Try width 4. Restore 2, then change the mask to 0b11000000.
	outline := graphics.LineStyle{Width: 2}
	center := graphics.LineStyle{Pattern: graphics.CustomLinePattern(0b11110000)}
	drawPlate(screen, outline, center)

	options := graphics.WindowOptions{Title: "Technical Drawing", InitialScale: 3, IntegerScale: true}
	if err := screen.ShowWithOptions(options); err != nil {
		log.Fatal(err)
	}
}

const navy graphics.Color = 0x0b2039

func drawPlate(screen *graphics.Canvas, outline, center graphics.LineStyle) {
	screen.Clear(navy)
	drawDimensions(screen)
	drawAxes(screen, center)

	// Draw the rims last so the axes pass underneath them.
	screen.RoundRectangleWithStyle(32, 40, 287, 139, 16, outline, graphics.White)
	screen.CircleWithStyle(88, 90, 24, outline, graphics.White)
	screen.CircleWithStyle(232, 90, 24, outline, graphics.White)
}

func drawAxes(screen *graphics.Canvas, center graphics.LineStyle) {
	screen.LineWithStyle(48, 90, 272, 90, center, graphics.Yellow)
	left := screen.Pen(graphics.LightCyan)
	right := screen.Pen(graphics.LightGreen)
	left.SetStyle(center)
	right.SetStyle(center)
	left.MoveTo(88, 56)
	right.MoveTo(232, 56)
	// The first 19 steps leave each pen partway through its mask.
	left.LineTo(88, 75)
	right.LineTo(232, 75)
	left.LineTo(88, 124)
	right.LineTo(232, 124)
}

func drawDimensions(screen *graphics.Canvas) {
	const guide = 0x739dc1
	screen.Text(32, 13, "MOUNTING PLATE", graphics.White)
	screen.Text(238, 13, "FIG. 01", graphics.LightCyan)
	screen.Line(32, 30, 287, 30, guide)
	for _, x := range []int{88, 232} {
		screen.Line(x, 146, x, 166, guide)
		screen.Line(x-3, 163, x+3, 157, graphics.LightCyan)
	}
	screen.Line(80, 160, 132, 160, guide)
	screen.Line(188, 160, 240, 160, guide)
	screen.Text(139, 154, "144 PX", graphics.White)
}
