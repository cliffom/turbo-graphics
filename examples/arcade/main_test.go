package main

import (
	"bytes"
	"image"
	"testing"

	graphics "github.com/cliffom/turbo-graphics"
)

func picture(t testing.TB) *graphics.Canvas {
	t.Helper()
	c, err := graphics.New(320, 180)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func pixels(c *graphics.Canvas) []byte {
	p := make([]byte, 320*180*4)
	c.ReadPixels(p)
	return p
}

func TestArcadeTitleScreen(t *testing.T) {
	face := graphics.Arcade5x7()
	screen := picture(t)
	drawScreen(screen, face, "9")
	original := pixels(screen)
	for _, tc := range []struct {
		title          graphics.BitmapFace
		score          string
		titleX, scoreX int
		change         image.Rectangle
	}{
		{face, "9", 108, 290, image.Rectangle{}},
		{graphics.BitmapFace{}, "9", 97, 290, image.Rect(97, 12, 223, 51)},
		{face, "1000", 108, 254, image.Rect(254, 76, 300, 90)},
	} {
		drawScreen(screen, tc.title, tc.score)
		want := picture(t)
		want.Clear(night)
		drawField(want)
		want.Line(160, 4, 160, 9, guide)
		want.Line(300, 73, 300, 92, guide)
		want.Line(17, 110, 24, 110, guide)
		want.Line(39, 110, 46, 110, guide)
		want.TextWithStyle(tc.titleX, 12, "ARCADE", graphics.TextStyle{Face: tc.title, Scale: 3}, graphics.Yellow)
		style := graphics.TextStyle{Face: face, Scale: 2}
		want.TextWithStyle(tc.scoreX, 76, tc.score, style, graphics.Yellow)
		for i, r := range "PLAY" {
			want.TextWithStyle(27, 79+16*i, string(r), style, mint)
		}
		got := pixels(screen)
		if !bytes.Equal(got, pixels(want)) {
			t.Fatal("label placement", tc)
		}
		changed := false
		for i, v := range got {
			if v != original[i] {
				p := image.Pt(i/4%320, i/4/320)
				if !p.In(tc.change) {
					t.Fatalf("unexpected edit at %v", p)
				}
				changed = true
			}
		}
		if !tc.change.Empty() && !changed {
			t.Fatal("invisible edit", tc)
		}
		drawScreen(screen, face, "9")
		if !bytes.Equal(pixels(screen), original) {
			t.Fatal("restore", tc)
		}
	}
}

func BenchmarkArcadeTitleScreen(b *testing.B) {
	screen := picture(b)
	face := graphics.Arcade5x7()
	drawScreen(screen, face, "9")
	want := pixels(screen)
	for b.Loop() {
		drawScreen(screen, face, "9")
	}
	if !bytes.Equal(pixels(screen), want) {
		b.Fatal("redraw changed pixels")
	}
}
