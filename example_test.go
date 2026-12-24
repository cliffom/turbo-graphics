package graphics_test

import (
	"fmt"
	"image"
	"log"

	graphics "github.com/cliffom/turbo-graphics"
)

// Capture two frames in the same image. The black pixel moves to the right.
func ExampleCanvas_ReadPixels() {
	screen, err := graphics.New(2, 1)
	if err != nil {
		panic(err)
	}
	size := screen.Size()
	frame := image.NewRGBA(image.Rect(0, 0, size.X, size.Y))
	for x := range size.X {
		screen.ClearTransparent()
		screen.Pixel(x, 0, graphics.Black)
		screen.ReadPixels(frame.Pix)
		fmt.Println(frame.RGBAAt(0, 0), frame.RGBAAt(1, 0))
	}
	// Output:
	// {0 0 0 255} {0 0 0 0}
	// {0 0 0 0} {0 0 0 255}
}

// Run this example from main. Escape closes the window.
func ExampleCanvas_Show() {
	screen, err := graphics.New(640, 480)
	if err != nil {
		log.Fatal(err)
	}
	screen.Circle(320, 240, 100, graphics.Yellow)
	if err := screen.Show(); err != nil {
		log.Fatal(err)
	}
}

// Drag to paint, press Space to clear and press Enter to finish.
func ExampleCanvas_Animate() {
	screen, err := graphics.New(640, 480)
	if err != nil {
		log.Fatal(err)
	}
	err = screen.Animate(func(in graphics.Input) bool {
		if in.KeyPressed(graphics.KeySpace) {
			screen.Clear(graphics.Black)
		}
		if x, y, inside := in.MousePosition(); inside && in.MouseDown(graphics.MouseLeft) {
			screen.FillCircle(x, y, 3, graphics.LightCyan)
		}
		return !in.KeyPressed(graphics.KeyEnter)
	})
	if err != nil {
		log.Fatal(err)
	}
}

// Hold left or right to move. Tap the bottom face button or Space to
// switch colors once, even if you keep holding the button.
func ExampleInput_Gamepad() {
	screen, err := graphics.New(320, 200)
	if err != nil {
		log.Fatal(err)
	}
	x := 160
	ink, next := graphics.Yellow, graphics.LightCyan
	err = screen.Animate(func(in graphics.Input) bool {
		pad := in.Gamepad()
		axis, _ := pad.LeftStick()
		if in.KeyDown(graphics.KeyLeft) || pad.Down(graphics.ButtonDPadLeft) || axis < -0.35 {
			x--
		}
		if in.KeyDown(graphics.KeyRight) || pad.Down(graphics.ButtonDPadRight) || axis > 0.35 {
			x++
		}
		x = max(10, min(309, x))
		if in.KeyPressed(graphics.KeySpace) || pad.Pressed(graphics.ButtonSouth) {
			ink, next = next, ink
		}
		screen.Clear(graphics.Black)
		screen.FillCircle(x, 100, 10, ink)
		return true
	})
	if err != nil {
		log.Fatal(err)
	}
}

// Place the same label three ways between x = 20 and x = 119.
func ExampleTextSize() {
	const left, right = 20, 120
	size := graphics.TextSize("Go", 2)
	fmt.Println(size.X, size.Y)
	fmt.Println(left, left+(right-left-size.X)/2, right-size.X)
	// Output:
	// 28 26
	// 20 56 92
}

// Read back the first twelve centers of two one-pixel patterns.
func ExampleCanvas_LineWithStyle() {
	screen, err := graphics.New(12, 2)
	if err != nil {
		panic(err)
	}
	for y, pattern := range []graphics.LinePattern{graphics.LineDashed, graphics.LineDotted} {
		screen.LineWithStyle(0, y, 11, y, graphics.LineStyle{Pattern: pattern}, graphics.White)
		for x := range 12 {
			if screen.GetPixel(x, y) == graphics.White {
				fmt.Print("#")
			} else {
				fmt.Print(".")
			}
		}
		fmt.Println()
	}
	// Output:
	// ####....####
	// #...#...#...
}

// Split a checkerboard away from a tile boundary. Each call uses the
// same canvas origin, so the second piece continues the first.
func ExampleCanvas_FillRectangleWithStyle() {
	screen, err := graphics.New(12, 8)
	if err != nil {
		panic(err)
	}
	screen.Clear(graphics.Blue)
	checks := graphics.FillStyle{Pattern: graphics.FillCheckerboard}
	screen.FillRectangleWithStyle(0, 0, 4, 7, checks, graphics.Yellow)
	screen.FillRectangleWithStyle(5, 0, 11, 7, checks, graphics.Yellow)
	marks := map[graphics.Color]string{graphics.Yellow: "#", graphics.Blue: "."}
	for _, y := range []int{0, 4} {
		for x := range screen.Size().X {
			fmt.Print(marks[screen.GetPixel(x, y)])
		}
		fmt.Println()
	}
	// Output:
	// ####....####
	// ....####....
}

// Lift the pen between buildings so the gap stays blue.
func ExampleCanvas_Pen() {
	screen, err := graphics.New(11, 6)
	if err != nil {
		panic(err)
	}
	screen.Clear(graphics.Blue)
	pen := screen.Pen(graphics.Yellow)
	pen.MoveTo(1, 4)
	pen.LineBy(0, -3)
	pen.LineBy(3, 0)
	pen.LineBy(0, 3)
	pen.MoveBy(3, 0)
	pen.LineBy(0, -2)
	pen.LineBy(2, 0)
	pen.LineBy(0, 2)

	fmt.Println(pen.Position())
	fmt.Println("yellow endpoint", screen.GetPixel(9, 4) == graphics.Yellow)
	fmt.Println("blue gap", screen.GetPixel(5, 4) == graphics.Blue)
	// Output:
	// (9,4)
	// yellow endpoint true
	// blue gap true
}

// A line can cross both panel edges without touching its neighbors.
func ExampleCanvas_View() {
	screen, err := graphics.New(9, 7)
	if err != nil {
		panic(err)
	}
	panel, err := screen.View(image.Rect(2, 1, 7, 5))
	if err != nil {
		panic(err)
	}
	panel.Clear(graphics.Blue)
	panel.Line(-2, 2, 8, 2, graphics.Yellow)
	fmt.Println(panel.Size())
	fmt.Println(screen.GetPixel(2, 3) == graphics.Yellow)
	fmt.Println(screen.GetPixel(1, 3) == graphics.Black, screen.GetPixel(7, 3) == graphics.Black)
	// Output:
	// (5,4)
	// true
	// true true
}

func freshBox() *graphics.Canvas {
	screen, err := graphics.New(9, 7)
	if err != nil {
		panic(err)
	}
	screen.FillRectangle(1, 1, 7, 5, graphics.Blue)
	screen.Line(4, 1, 4, 5, graphics.Red)
	screen.Rectangle(0, 0, 8, 6, graphics.White)
	return screen
}

func boxRow(screen *graphics.Canvas, y int) string {
	letters := map[graphics.Color]byte{graphics.Blue: 'B', graphics.Red: 'R', graphics.Yellow: 'Y', graphics.White: 'W'}
	var row [9]byte
	for x := range row {
		row[x] = letters[screen.GetPixel(x, y)]
	}
	return string(row[:])
}

// Compare the same row on two fresh pictures.
func ExampleCanvas_BoundaryFill() {
	left, both := freshBox(), freshBox()
	left.FloodFill(2, 2, graphics.Yellow)
	both.BoundaryFill(2, 2, graphics.White, graphics.Yellow)
	fmt.Println(boxRow(left, 2))
	fmt.Println(boxRow(both, 2))
	// Output:
	// WYYYRBBBW
	// WYYYYYYYW
}

// The seed is in a gap on row 2. The stripe on row 4 still gets ink.
func ExampleCanvas_BoundaryFillWithStyle() {
	left, both := freshBox(), freshBox()
	style := graphics.FillStyle{Pattern: graphics.FillHorizontal}
	left.FloodFillWithStyle(2, 2, style, graphics.Yellow)
	both.BoundaryFillWithStyle(2, 2, graphics.White, style, graphics.Yellow)
	for _, y := range []int{2, 4} {
		fmt.Println(y, boxRow(left, y), boxRow(both, y))
	}
	// Output:
	// 2 WBBBRBBBW WBBBRBBBW
	// 4 WYYYRBBBW WYYYYYYYW
}

func ExampleCustomLinePattern() {
	screen, err := graphics.New(16, 1)
	if err != nil {
		panic(err)
	}
	style := graphics.LineStyle{Pattern: graphics.CustomLinePattern(0b10110000)}
	screen.LineWithStyle(0, 0, 15, 0, style, graphics.Yellow)
	for x := range 16 {
		if screen.GetPixel(x, 0) == graphics.Yellow {
			fmt.Print("#")
		} else {
			fmt.Print(".")
		}
	}
	fmt.Println()
	// Output:
	// #.##....#.##....
}

func ExamplePen_SetStyle() {
	screen, err := graphics.New(5, 7)
	if err != nil {
		panic(err)
	}
	pen := screen.Pen(graphics.Yellow)
	pen.SetStyle(graphics.LineStyle{Pattern: graphics.CustomLinePattern(0xb0)})
	for _, lift := range []bool{false, true} {
		screen.Clear(graphics.Black)
		pen.MoveTo(1, 1)
		pen.LineTo(4, 1)
		if lift {
			pen.MoveBy(0, 0)
		}
		pen.LineTo(4, 6)
		for y := range 7 {
			for x := range 5 {
				if screen.GetPixel(x, y) == graphics.Yellow {
					fmt.Print(image.Pt(x, y))
				}
			}
		}
		fmt.Println()
	}
	// Output:
	// (1,1)(3,1)(4,1)(4,6)
	// (1,1)(3,1)(4,1)(4,3)(4,4)
}

func ExampleNewBitmapFace() {
	face, err := graphics.NewBitmapFace(3, 3, 1, map[rune][]byte{
		'L': {0b100, 0b100, 0b111},
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(graphics.TextSizeWithStyle("L L", graphics.TextStyle{Face: face}))
	// Output:
	// (11,3)
}

func ExampleTextSizeWithStyle() {
	style := graphics.TextStyle{Face: graphics.Arcade5x7(), Scale: 2, Align: graphics.TextRight}
	size := graphics.TextSizeWithStyle("1000", style)
	fmt.Println(size, 300-size.X)
	style.Direction = graphics.TextVertical
	fmt.Println(graphics.TextSizeWithStyle("PLAY", style))
	// Output:
	// (46,14) 254
	// (10,62)
}

func ExampleCanvas_TextWithStyle() {
	screen, err := graphics.New(320, 180)
	if err != nil {
		panic(err)
	}
	style := graphics.TextStyle{Face: graphics.Arcade5x7(), Scale: 2, Align: graphics.TextRight}
	screen.TextWithStyle(300, 76, "1000", style, graphics.Yellow)
	fmt.Println(screen.GetPixel(299, 78) == graphics.Yellow, screen.GetPixel(300, 78) == graphics.Black)
	// Output:
	// true true
}
