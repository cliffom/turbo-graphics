package animation

import (
	"image"
	"math"
	"testing"
)

func TestLogicalPointer(t *testing.T) {
	size := image.Pt(640, 480)
	// CursorPositionF removes the display scale and letterbox offsets.
	// Supply its fractional logical coordinates, including half-pixel edges.
	for _, tt := range []struct {
		x, y   float64
		px, py int
		ok     bool
	}{
		{0, 0, 0, 0, true}, {639, 0, 639, 0, true}, {0, 479, 0, 479, true},
		{639.5, 479.5, 639, 479, true}, {12.75, 9.125, 12, 9, true},
		{-0.5, 0, 0, 0, false}, {0, -0.25, 0, 0, false}, {640, 10, 0, 0, false},
		{12, 480, 0, 0, false}, {-80, 240, 0, 0, false}, {720, 240, 0, 0, false},
		{math.NaN(), 4, 0, 0, false},
	} {
		var s inputState
		in := s.filter(Sample{X: tt.x, Y: tt.y}, size)
		x, y, ok := in.MousePosition()
		if x != tt.px || y != tt.py || ok != tt.ok {
			t.Errorf("(%v, %v) mapped to (%d, %d, %t)", tt.x, tt.y, x, y, ok)
		}
	}
}

func TestDrag(t *testing.T) {
	var s inputState
	size := image.Pt(10, 10)
	left := MouseBit(MouseLeft)
	at := func(buttons Controls, x float64) Input {
		return s.filter(Sample{Down: buttons, X: x, Y: 4}, size)
	}
	for _, x := range []float64{-1, 2, 3} {
		if in := at(left, x); in.MouseDown(MouseLeft) {
			t.Fatal("press in the margin started a stroke")
		}
	}
	at(0, 3)
	start := at(left, 3)
	drag := at(left, 7)
	outside := at(left, 10)
	end := at(0, 11)
	if !start.MousePressed(MouseLeft) || !start.MouseDown(MouseLeft) || drag.MousePressed(MouseLeft) || !drag.MouseDown(MouseLeft) || !outside.MouseDown(MouseLeft) || !end.MouseReleased(MouseLeft) || end.MouseDown(MouseLeft) {
		t.Fatal(start, drag, outside, end)
	}
	after := at(0, 3)
	if _, _, inside := outside.MousePosition(); inside || after.MouseReleased(MouseLeft) {
		t.Fatal("outside drag or repeated release")
	}
}

func TestRapidPress(t *testing.T) {
	var s inputState
	size := image.Pt(640, 480)
	both := KeyBit(KeySpace) | MouseBit(MouseLeft)
	raw := Sample{Down: both, Pressed: both, X: 10, Y: 15}
	s.filter(raw, size)
	raw.X = 400
	again := s.filter(raw, size)
	if !again.KeyPressed(KeySpace) || !again.KeyReleased(KeySpace) || !again.MousePressed(MouseLeft) || !again.MouseReleased(MouseLeft) || again.down != both {
		t.Fatal("missed re-press", again)
	}
	raw.X = -1
	outside := s.filter(raw, size)
	if !outside.MouseReleased(MouseLeft) || outside.MouseDown(MouseLeft) || outside.MousePressed(MouseLeft) {
		t.Fatal("re-press in margin", outside)
	}
	raw.X = 10
	if in := s.filter(raw, size); !in.MousePressed(MouseLeft) {
		t.Fatal("suppressed new stroke")
	}
	s.paused = true
	if in := s.filter(raw, size); in.pressed != 0 || in.down != 0 {
		t.Fatal("focus click replayed", in)
	}
	if in := s.filter(raw, size); in.pressed != both || in.released != 0 {
		t.Fatal("blocked after fresh press", in)
	}
}
