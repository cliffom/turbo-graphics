// Command coloring compares flood and boundary fills. Click to paint,
// press B for the other rule, P for a pattern, R to reset or Esc to quit.
package main

import (
	"image"
	"log"

	graphics "github.com/cliffom/turbo-graphics"
)

func main() {
	openBorder := false
	rows := [8]byte{0x80, 0x40, 0x20, 0x10, 0x08, 0x04, 0x02, 0x01}

	screen, err := graphics.New(320, 180)
	if err != nil {
		log.Fatal(err)
	}
	update, err := newBook(screen, openBorder, rows)
	if err != nil {
		log.Fatal(err)
	}
	options := graphics.WindowOptions{Title: "Coloring Book", InitialScale: 3, IntegerScale: true}
	if err := screen.AnimateWithOptions(update, options); err != nil {
		log.Fatal(err)
	}
}

func newBook(screen *graphics.Canvas, openBorder bool, rows [8]byte) (func(graphics.Input) bool, error) {
	bounds := image.Rect(32, 40, 288, 152)
	art, err := screen.View(bounds)
	if err != nil {
		return nil, err
	}
	reset := func() {
		art.Clear(graphics.DarkGray)
		art.FillRectangle(16, 8, 240, 104, graphics.Blue)
		art.Line(128, 9, 128, 103, graphics.Red)
		art.Rectangle(16, 8, 240, 104, graphics.White)
		if openBorder {
			art.Pixel(64, 8, graphics.DarkGray)
		}
	}
	boundary, pattern := false, false
	legend := func() {
		rule, paint := "Flood", "Solid"
		if boundary {
			rule = "Boundary"
		}
		if pattern {
			paint = "Pattern"
		}
		screen.FillRectangle(32, 10, 287, 25, graphics.Black)
		screen.Text(32, 12, rule+" / "+paint, graphics.Yellow)
		screen.Text(190, 12, "Click to paint", graphics.White)
	}
	reset()
	legend()
	screen.Text(32, 159, "B Rule   P Pattern   R Reset   Esc", graphics.White)
	return func(in graphics.Input) bool {
		toggleRule := in.KeyPressed(graphics.KeyB)
		togglePattern := in.KeyPressed(graphics.KeyP)
		if toggleRule {
			boundary = !boundary
		}
		if togglePattern {
			pattern = !pattern
		}
		if toggleRule || togglePattern {
			legend()
		}
		if in.KeyPressed(graphics.KeyR) {
			reset()
			return true
		}
		x, y, inside := in.MousePosition()
		if !in.MousePressed(graphics.MouseLeft) || !inside || !image.Pt(x, y).In(bounds) {
			return true
		}
		p := image.Pt(x, y).Sub(bounds.Min)
		style := graphics.FillStyle{}
		if pattern {
			style = graphics.FillStyle{Pattern: graphics.FillCustom, Rows: rows}
		}
		if boundary {
			art.BoundaryFillWithStyle(p.X, p.Y, graphics.White, style, graphics.Yellow)
		} else {
			art.FloodFillWithStyle(p.X, p.Y, style, graphics.Yellow)
		}
		return true
	}, nil
}
