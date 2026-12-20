// Command bounce moves a ball one step per frame. Press Escape to close.
package main

import (
	"log"

	graphics "github.com/cliffom/turbo-graphics"
)

const (
	width  = 640
	height = 480
	radius = 16
)

func main() {
	screen, err := graphics.New(width, height)
	if err != nil {
		log.Fatal(err)
	}

	x, y := width/2, height/2
	dx, dy := 3, 2
	options := graphics.WindowOptions{Title: "Bouncing Ball"}
	err = screen.AnimateWithOptions(func(in graphics.Input) bool {
		screen.Clear(graphics.Black)
		screen.FillCircle(x, y, radius, graphics.Yellow)
		x, dx = step(x, dx, width)
		y, dy = step(y, dy, height)
		return true
	}, options)
	if err != nil {
		log.Fatal(err)
	}
}

// Touch the last visible pixel before reversing direction.
func step(position, velocity, size int) (int, int) {
	position += velocity
	if position <= radius {
		return radius, -velocity
	}
	if position >= size-1-radius {
		return size - 1 - radius, -velocity
	}
	return position, velocity
}
