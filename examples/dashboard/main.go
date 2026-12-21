// Command dashboard draws two signals with the same local plot coordinates.
package main

import (
	"image"
	"log"

	graphics "github.com/cliffom/turbo-graphics"
)

func main() {
	screen, err := graphics.New(320, 180)
	if err != nil {
		log.Fatal(err)
	}

	// Try 48 for a lower peak. Restore 24, then try 56 for a lower panel.
	leftPeak := 24
	rightTop := 44
	if err := drawDashboard(screen, leftPeak, rightTop); err != nil {
		log.Fatal(err)
	}

	options := graphics.WindowOptions{Title: "Split-Screen Dashboard", InitialScale: 3, IntegerScale: true}
	if err := screen.ShowWithOptions(options); err != nil {
		log.Fatal(err)
	}
}

func drawDashboard(screen *graphics.Canvas, leftPeak, rightTop int) error {
	screen.Clear(graphics.RGB(8, 15, 30))
	screen.Text(12, 6, "SIGNAL MONITOR", graphics.White)
	screen.Text(266, 6, "ONLINE", graphics.LightGreen)
	screen.Line(12, 23, 307, 23, graphics.RGB(65, 89, 118))
	screen.Line(160, 30, 160, 159, graphics.LightGray)
	screen.Text(12, 28, "A / PULSE", graphics.Yellow)
	screen.Text(172, 28, "B / ECHO", graphics.LightCyan)

	left, err := screen.View(image.Rect(12, 44, 148, 148))
	if err != nil {
		return err
	}
	right, err := screen.View(image.Rect(172, rightTop, 308, rightTop+104))
	if err != nil {
		return err
	}
	plot(left, leftPeak, graphics.Yellow)
	plot(right, 38, graphics.LightCyan)
	return nil
}

func plot(panel *graphics.Canvas, peakY int, ink graphics.Color) {
	panel.Clear(graphics.RGB(16, 33, 54))
	grid := graphics.RGB(32, 58, 79)
	size := panel.Size()
	for x := 8; x < size.X; x += 16 {
		panel.Line(x, 0, x, size.Y-1, grid)
	}
	for y := 8; y < size.Y; y += 16 {
		panel.Line(0, y, size.X-1, y, grid)
	}

	// Both ends extend beyond the panel. The view clips them automatically.
	points := []image.Point{{-12, 72}, {32, 72}, {56, peakY}, {80, 72}, {160, 72}}
	panel.Polyline(points, ink)
}
