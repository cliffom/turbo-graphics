// Command scoreboard positions labels by measuring their cells.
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

	// Try "TOP SCORES", change 3 to 2, or replace "9" with "1000".
	heading, scale := "SCORES", 3
	scores := [3]string{"9", "10", "100"}
	drawBoard(screen, heading, scale, scores)

	options := graphics.WindowOptions{Title: "Text Scoreboard", InitialScale: 3, IntegerScale: true}
	if err := screen.ShowWithOptions(options); err != nil {
		log.Fatal(err)
	}
}

func drawBoard(screen *graphics.Canvas, heading string, scale int, scores [3]string) {
	const margin, gap, rowScale = 20, 8, 2
	width := screen.Size().X
	left, right := margin, width-margin
	screen.Clear(graphics.RGB(16, 28, 56))

	size := graphics.TextSize(heading, scale)
	screen.TextScaled((width-size.X)/2, gap, heading, scale, graphics.Yellow)
	y := gap + size.Y + gap
	screen.Line(left, y, right-1, y, graphics.LightBlue)
	y += gap

	for i, label := range []string{"FOX", "OWL", "CAT"} {
		score := scores[i]
		size := graphics.TextSize(score, rowScale)
		screen.TextScaled(left, y, label, rowScale, graphics.LightCyan)
		screen.TextScaled(right-size.X, y, score, rowScale, graphics.White)
		y += size.Y + gap
	}
}
