package main

import (
	"testing"
	"time"

	graphics "github.com/cliffom/turbo-graphics"
	"github.com/cliffom/turbo-graphics/graphicstest"
)

func TestScoreboardTitle(t *testing.T) {
	// The top left of the scoreboard should show the window title.
	screen, err := graphics.New(width, height)
	if err != nil {
		t.Fatal(err)
	}
	var game rally
	game.resetBall()
	game.draw(screen)
	want, err := graphics.New(width/2, topEdge)
	if err != nil {
		t.Fatal(err)
	}
	want.Clear(screen.GetPixel(0, 0))
	want.Text(leftEdge, 23, title, graphics.LightCyan)
	for y := range topEdge {
		for x := range width / 2 {
			if screen.GetPixel(x, y) != want.GetPixel(x, y) {
				t.Fatalf("scoreboard differs from %q at (%d, %d)", title, x, y)
			}
		}
	}
}

func TestServeAtDifferentFrameRates(t *testing.T) {
	for _, fps := range []int{30, 60, 120} {
		screen, err := graphics.New(width, height)
		if err != nil {
			t.Fatal(err)
		}
		game := rally{paddle: (width - paddleWidth) / 2}
		game.resetBall()
		x, y := game.x, game.y
		draw := func() { game.draw(screen) }
		draw()
		if x != game.paddle+paddleWidth/2 || y != paddleY-radius-1 || screen.GetPixel(x, y) != graphics.White {
			t.Fatal("ball must start on the paddle before the first tick")
		}
		driver, err := graphicstest.NewFixed(screen, tickRate, game.update, draw)
		if err != nil {
			t.Fatal(err)
		}
		// Tap Space for one display frame. Half a second advances 30 ticks.
		start := time.Unix(1, 0)
		driver.Frame(start, graphicstest.Sample{Keys: []graphics.Key{graphics.KeySpace}})
		for frame := 1; frame <= fps/2; frame++ {
			driver.Frame(start.Add(time.Second*time.Duration(frame)/time.Duration(fps)), graphicstest.Sample{})
		}
		if !game.playing || game.x != x+60 || game.y != y-90 || screen.GetPixel(game.x, game.y) != graphics.White {
			t.Errorf("at %d FPS ball at (%d, %d), want (%d, %d) on screen", fps, game.x, game.y, x+60, y-90)
		}
	}
}

func TestRally(t *testing.T) {
	r := rally{x: width / 2, y: paddleY - radius - 1, dx: 2, dy: -3, playing: true}
	for range height {
		r.move()
		if r.score != 0 {
			break
		}
	}
	if r.score != 1 || r.dy < 0 {
		t.Fatal("missed brick", r)
	}
	r.paddle = width / 2
	r.x, r.y = r.paddle+5, paddleY-radius-1
	r.move()
	if r.dy >= 0 || r.dx >= 0 {
		t.Fatal("left paddle edge", r)
	}
	r.x, r.y, r.dy = 10, paddleY-radius-1, 3
	for range height - paddleY {
		r.move()
	}
	if r.playing {
		t.Fatal("missed paddle did not end rally")
	}
	for i := range r.cleared {
		r.cleared[i] = true
	}
	r.cleared[0] = false
	r.score = len(r.cleared) - 1
	r.x, r.y, r.dy = leftEdge+brickWidth/2, topEdge+brickHeight+radius, -3
	r.playing = true
	r.move()
	if r.playing || r.score != len(r.cleared) {
		t.Fatal("last brick", r)
	}
}
