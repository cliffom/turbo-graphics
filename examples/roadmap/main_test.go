package main

import (
	"testing"

	graphics "github.com/cliffom/turbo-graphics"
)

func TestRoadMap(t *testing.T) {
	grass := graphics.RGB(48, 118, 78)
	for _, tc := range []struct {
		name               string
		width              int
		pattern            graphics.LinePattern
		edge, second, turn graphics.Color
	}{
		{"original", 9, graphics.LineDashed, graphics.DarkGray, graphics.White, graphics.White},
		{"narrow", 5, graphics.LineDashed, grass, graphics.White, graphics.White},
		{"dots", 9, graphics.LineDotted, graphics.DarkGray, graphics.DarkGray, graphics.DarkGray},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, err := graphics.New(320, 180)
			if err != nil {
				t.Fatal(err)
			}
			drawMap(c, graphics.LineStyle{Width: tc.width}, graphics.LineStyle{Pattern: tc.pattern})
			check := func(x, y int, want graphics.Color) {
				t.Helper()
				if got := c.GetPixel(x, y); got != want {
					t.Errorf("(%d,%d) = %06x, want %06x", x, y, got, want)
				}
			}
			check(60, 108, tc.edge)
			check(24, 112, graphics.White)
			check(25, 112, tc.second)
			// The first bend is 122 steps from the start.
			check(146, 111, tc.turn)
			gap := graphics.DarkGray
			if tc.pattern == graphics.LineDotted {
				gap = graphics.White
			}
			check(146, 110, gap)
			check(146, 106, graphics.White)
			check(148, 48, gap)
			check(152, 48, graphics.White)
			for _, y := range []int{152, 153} {
				for _, x := range []int{24, 25, 32, 33, 296, 297} {
					check(x, y, graphics.Yellow)
				}
				for x := 26; x <= 31; x++ {
					check(x, y, grass)
				}
			}
		})
	}
}
