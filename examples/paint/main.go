// Command paint draws with the arrow keys or a left drag.
// Press Space once per color change, C to clear and Escape to exit.
package main

import (
	"log"

	graphics "github.com/cliffom/turbo-graphics"
)

func main() {
	screen, err := graphics.New(640, 480)
	if err != nil {
		log.Fatal(err)
	}
	paint := newBrush(screen)
	options := graphics.WindowOptions{Title: "Paint"}
	if err := screen.AnimateWithOptions(paint, options); err != nil {
		log.Fatal(err)
	}
}

// Start with a dot in the center and keep the brush position between frames.
func newBrush(screen *graphics.Canvas) func(graphics.Input) bool {
	size := screen.Size()
	colors := []graphics.Color{graphics.Yellow, graphics.LightCyan, graphics.LightRed, graphics.LightGreen}
	ink := 0
	x, y := size.X/2, size.Y/2
	dragging := false
	const radius = 2
	screen.FillCircle(x, y, radius, colors[ink])
	return func(in graphics.Input) bool {
		oldX, oldY := x, y
		erase := in.KeyPressed(graphics.KeyC)
		changeColor := in.KeyPressed(graphics.KeySpace)
		if erase {
			screen.Clear(graphics.Black)
		}
		if changeColor {
			ink = (ink + 1) % len(colors)
		}
		mx, my, inside := in.MousePosition()
		wasDragging := dragging
		dragging = inside && in.MouseDown(graphics.MouseLeft)
		if dragging {
			x, y = mx, my
		} else {
			if in.KeyDown(graphics.KeyLeft) {
				x = max(0, x-1)
			}
			if in.KeyDown(graphics.KeyRight) {
				x = min(size.X-1, x+1)
			}
			if in.KeyDown(graphics.KeyUp) {
				y = max(0, y-1)
			}
			if in.KeyDown(graphics.KeyDown) {
				y = min(size.Y-1, y+1)
			}
		}
		moved := x != oldX || y != oldY
		if moved && dragging && wasDragging && !in.MousePressed(graphics.MouseLeft) {
			screen.Line(oldX, oldY, x, y, colors[ink])
		}
		if moved || erase || changeColor {
			screen.FillCircle(x, y, radius, colors[ink])
		}
		return true
	}
}
