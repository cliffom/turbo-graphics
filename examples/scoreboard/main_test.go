package main

import (
	"bytes"
	"testing"

	graphics "github.com/cliffom/turbo-graphics"
)

func TestDrawBoard(t *testing.T) {
	for _, tc := range []struct {
		heading                string
		scale, headingX, ruleY int
		first                  string
		firstX                 int
	}{
		{"SCORES", 3, 97, 55, "9", 286},
		{"TOP SCORES", 3, 55, 55, "9", 286},
		{"TOP SCORES", 2, 90, 42, "1000", 244},
	} {
		t.Run(tc.heading+"/"+tc.first, func(t *testing.T) {
			newBoard := func() *graphics.Canvas {
				c, err := graphics.New(320, 180)
				if err != nil {
					t.Fatal(err)
				}
				return c
			}
			got, want := newBoard(), newBoard()
			drawBoard(got, tc.heading, tc.scale, [3]string{tc.first, "10", "100"})
			want.Clear(graphics.RGB(16, 28, 56))
			want.TextScaled(tc.headingX, 8, tc.heading, tc.scale, graphics.Yellow)
			want.Line(20, tc.ruleY, 299, tc.ruleY, graphics.LightBlue)
			y := tc.ruleY + 8
			want.TextScaled(20, y, "FOX", 2, graphics.LightCyan)
			want.TextScaled(20, y+34, "OWL", 2, graphics.LightCyan)
			want.TextScaled(20, y+68, "CAT", 2, graphics.LightCyan)
			want.TextScaled(tc.firstX, y, tc.first, 2, graphics.White)
			want.TextScaled(272, y+34, "10", 2, graphics.White)
			want.TextScaled(258, y+68, "100", 2, graphics.White)
			a, b := make([]byte, 320*180*4), make([]byte, 320*180*4)
			got.ReadPixels(a)
			want.ReadPixels(b)
			for i := 0; i < len(a); i += 4 {
				if !bytes.Equal(a[i:i+4], b[i:i+4]) {
					t.Fatalf("unexpected pixel at (%d,%d)", i/4%320, i/4/320)
				}
			}
		})
	}
}
