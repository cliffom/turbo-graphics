package graphicstest_test

import (
	"fmt"
	"time"

	graphics "github.com/cliffom/turbo-graphics"
	"github.com/cliffom/turbo-graphics/graphicstest"
)

func ExampleNewFixed() {
	screen, err := graphics.New(16, 16)
	if err != nil {
		panic(err)
	}
	x := 0
	update := func(in graphics.Input) bool {
		if in.KeyPressed(graphics.KeySpace) {
			x++
		}
		return true
	}
	draw := func() { screen.Pixel(x, 0, graphics.Yellow) }
	driver, err := graphicstest.NewFixed(screen, 60, update, draw)
	if err != nil {
		panic(err)
	}

	start := time.Unix(1, 0)
	driver.Frame(start, graphicstest.Sample{})
	driver.Frame(start.Add(5*time.Millisecond), graphicstest.Sample{Keys: []graphics.Key{graphics.KeySpace}})
	driver.Frame(start.Add(8*time.Millisecond), graphicstest.Sample{})
	fmt.Println(x)
	driver.Frame(start.Add(34*time.Millisecond), graphicstest.Sample{})
	fmt.Println(x, screen.GetPixel(1, 0) == graphics.Yellow)
	// Output:
	// 0
	// 1 true
}
