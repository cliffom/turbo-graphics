// Command circles draws ten yellow rings in a standalone window.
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
	for radius := 20; radius <= 200; radius += 20 {
		screen.Circle(320, 240, radius, graphics.Yellow)
	}
	options := graphics.WindowOptions{Title: "Hello Graphics"}
	if err := screen.ShowWithOptions(options); err != nil {
		log.Fatal(err)
	}
}
