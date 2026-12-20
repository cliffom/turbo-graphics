// Command lines draws a new arrangement of colored lines on every run.
package main

import (
	"log"
	"math/rand/v2"

	graphics "github.com/cliffom/turbo-graphics"
)

func main() {
	const width, height = 640, 480
	screen, err := graphics.New(width, height)
	if err != nil {
		log.Fatal(err)
	}
	const count = 100
	inks := []graphics.Color{graphics.LightBlue, graphics.LightCyan, graphics.LightMagenta, graphics.Yellow}
	for range count {
		ink := inks[rand.IntN(len(inks))]
		screen.Line(rand.IntN(width), rand.IntN(height), rand.IntN(width), rand.IntN(height), ink)
	}
	options := graphics.WindowOptions{Title: "Random Lines"}
	if err := screen.ShowWithOptions(options); err != nil {
		log.Fatal(err)
	}
}
