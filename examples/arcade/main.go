// Command arcade draws an arcade title screen. Run go run ./examples/arcade.
package main

import (
	"log"

	graphics "github.com/cliffom/turbo-graphics"
)

func main() {
	// Try graphics.BitmapFace{} for the title. Restore it, then try "1000".
	titleFace := graphics.Arcade5x7()
	score := "9"

	screen, err := graphics.New(320, 180)
	if err != nil {
		log.Fatal(err)
	}
	drawScreen(screen, titleFace, score)
	options := graphics.WindowOptions{Title: "Arcade Title Screen", InitialScale: 3, IntegerScale: true}
	if err := screen.ShowWithOptions(options); err != nil {
		log.Fatal(err)
	}
}

const (
	night graphics.Color = 0x100e2d
	mint  graphics.Color = 0x55f6db
	coral graphics.Color = 0xff6585
	guide graphics.Color = 0x7375c9
)

func drawScreen(screen *graphics.Canvas, titleFace graphics.BitmapFace, score string) {
	screen.Clear(night)
	drawField(screen)

	// Mark the center of the title, the score's right edge and the middle of PLAY.
	screen.Line(160, 4, 160, 9, guide)
	screen.Line(300, 73, 300, 92, guide)
	screen.Line(17, 110, 24, 110, guide)
	screen.Line(39, 110, 46, 110, guide)

	title := graphics.TextStyle{Face: titleFace, Scale: 3, Align: graphics.TextCenter}
	screen.TextWithStyle(160, 12, "ARCADE", title, graphics.Yellow)

	digits := graphics.TextStyle{Face: graphics.Arcade5x7(), Scale: 2, Align: graphics.TextRight}
	screen.TextWithStyle(300, 76, score, digits, graphics.Yellow)

	side := graphics.TextStyle{
		Face: graphics.Arcade5x7(), Scale: 2, Direction: graphics.TextVertical,
		Align: graphics.TextCenter, VAlign: graphics.TextMiddle,
	}
	screen.TextWithStyle(32, 110, "PLAY", side, mint)
}

func drawField(screen *graphics.Canvas) {
	screen.RoundRectangle(79, 55, 241, 165, 6, guide)
	for row, ink := range []graphics.Color{coral, graphics.Yellow, mint} {
		for col := range 8 {
			x, y := 89+18*col, 65+10*row
			screen.FillRectangle(x, y, x+15, y+7, ink)
			screen.Line(x+1, y+1, x+14, y+1, graphics.White)
		}
	}
	screen.FillCircle(173, 120, 3, graphics.White)
	screen.FillRoundRectangle(120, 148, 158, 153, 2, coral)
}
