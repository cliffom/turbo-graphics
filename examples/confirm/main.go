// Command confirm pauses a bouncing ball to ask before quitting.
package main

import (
	"log"

	graphics "github.com/cliffom/turbo-graphics"
)

func main() {
	screen, err := graphics.New(320, 120)
	if err != nil {
		log.Fatal(err)
	}

	x, dx := 16, 2
	confirm := false
	update := func(in graphics.Input) bool {
		if in.CloseRequested() {
			confirm = true
			return true
		}
		if confirm {
			if in.KeyPressed(graphics.KeyN) {
				confirm = false
			}
			return !in.KeyPressed(graphics.KeyY)
		}
		x += dx
		if x == 16 || x == 304 {
			dx = -dx
		}
		return true
	}
	draw := func() {
		screen.Clear(graphics.Black)
		screen.FillCircle(x, 80, 12, graphics.LightCyan)
		if confirm {
			screen.TextScaled(20, 16, "Quit? Y: yes   N: no", 2, graphics.Yellow)
		} else {
			screen.TextScaled(20, 16, "Press Esc to quit", 2, graphics.White)
		}
	}
	draw()
	options := graphics.WindowOptions{Title: "Confirm Quit", InitialScale: 2, IntegerScale: true, HandleClose: true}
	if err := screen.AnimateFixed(60, update, draw, options); err != nil {
		log.Fatal(err)
	}
}
