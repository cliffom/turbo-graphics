package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	graphics "github.com/cliffom/turbo-graphics"
	"github.com/cliffom/turbo-graphics/graphicstest"
)

func setup(t testing.TB, path string) (*editor, *graphics.Canvas) {
	t.Helper()
	e, err := newEditor(path)
	if err != nil {
		t.Fatal(err)
	}
	c, err := graphics.New(480, 270)
	if err != nil {
		t.Fatal(err)
	}
	return e, c
}

func pixels(c *graphics.Canvas) []byte {
	p := make([]byte, c.Size().X*c.Size().Y*4)
	c.ReadPixels(p)
	return p
}

func TestEditor(t *testing.T) {
	e, c := setup(t, "")
	d, err := graphicstest.NewFixed(c, 10, e.update, func() { e.draw(c) })
	if err != nil {
		t.Fatal(err)
	}
	now := time.Unix(1, 0)
	d.Reset(now)
	frame := func(s graphicstest.Sample) bool { now = now.Add(time.Second / 10); return d.Frame(now, s) }
	idle := graphicstest.Sample{}
	key := func(k graphics.Key) bool { frame(idle); return frame(graphicstest.Sample{Keys: []graphics.Key{k}}) }
	click := func(x, y int, b graphics.MouseButton) {
		frame(idle)
		frame(graphicstest.Sample{MouseX: float64(x), MouseY: float64(y), MouseButtons: []graphics.MouseButton{b}})
	}
	frame(idle)
	if c.GetPixel(0, 0) != night || e.selected != (image.Point{}) {
		t.Fatal("initial frame")
	}
	click(148, 188, graphics.MouseLeft)
	if e.selected != (image.Point{}) {
		t.Fatal("outside selected")
	}
	click(147, 187, graphics.MouseLeft)
	if e.selected != image.Pt(16, 16) {
		t.Fatal("last cell")
	}
	click(147, 187, graphics.MouseRight)
	if e.sheet.GetPixel(31, 31) != gold {
		t.Fatal("last sheet pixel")
	}
	key(graphics.KeyC)
	stamp := e.stamp
	frame(graphicstest.Sample{Keys: []graphics.Key{graphics.KeyC}})
	if e.stamp != stamp {
		t.Fatal("held capture repeated")
	}
	want := pixels(e.selection())
	key(graphics.KeyE)
	if e.selection().GetPixel(15, 15) != graphics.Blue {
		t.Fatal("edit")
	}
	click(268, 60, graphics.MouseLeft)
	click(459, 187, graphics.MouseLeft)
	for _, pt := range []image.Point{{0, 0}, {80, 48}} {
		v, err := e.board.View(image.Rectangle{Min: pt, Max: pt.Add(image.Pt(16, 16))})
		if err != nil || !bytes.Equal(pixels(v), want) {
			t.Fatal("stamp changed after source edit")
		}
	}
	before := pixels(e.board)
	click(460, 60, graphics.MouseLeft)
	key(graphics.KeyS)
	if len(e.saved) == 0 {
		t.Fatal("missing PNG")
	}
	first := &e.saved[0]
	frame(graphicstest.Sample{Keys: []graphics.Key{graphics.KeyS}})
	if first != &e.saved[0] {
		t.Fatal("held save repeated")
	}
	key(graphics.KeyR)
	if bytes.Equal(pixels(e.board), before) {
		t.Fatal("reset")
	}
	key(graphics.KeyL)
	if !bytes.Equal(pixels(e.board), before) {
		t.Fatal("board or overlays changed")
	}
	if key(graphics.KeyQ) {
		t.Fatal("quit ignored")
	}
}

func TestBoardFiles(t *testing.T) {
	path := filepath.Join(t.TempDir(), "board.png")
	e, _ := setup(t, path)
	e.board.Pixel(0, 0, graphics.Black)
	want := pixels(e.board)
	if err := e.save(); err != nil {
		t.Fatal(err)
	}
	e.board.Clear(mint)
	if err := e.save(); err == nil {
		t.Fatal("overwrote an existing file")
	}
	if err := e.load(); err != nil || !bytes.Equal(pixels(e.board), want) {
		t.Fatalf("reload: %v", err)
	}
	partial := image.NewNRGBA(image.Rect(0, 0, boardWidth, boardHeight))
	partial.SetNRGBA(0, 0, color.NRGBA{A: 254})
	var buf bytes.Buffer
	check := func(data []byte) {
		t.Helper()
		if err := os.WriteFile(path, data, 0600); err != nil {
			t.Fatal(err)
		}
		if err := e.load(); err == nil || !bytes.Equal(pixels(e.board), want) {
			t.Fatal("bad load replaced drawing")
		}
	}
	check([]byte("broken"))
	check(make([]byte, (1<<20)+1))
	for _, pic := range []image.Image{partial, image.NewGray(image.Rect(0, 0, 1, 1))} {
		buf.Reset()
		if err := png.Encode(&buf, pic); err != nil {
			t.Fatal(err)
		}
		check(buf.Bytes())
	}
}

func BenchmarkEditor(b *testing.B) {
	e, c := setup(b, "")
	for _, name := range []string{"Empty", "Full"} {
		if name == "Full" {
			for y := 0; y < boardHeight; y += tileSize {
				for x := 0; x < boardWidth; x += tileSize {
					e.board.DrawSprite(x, y, e.stamp, 1)
				}
			}
		}
		b.Run(name, func(b *testing.B) {
			for b.Loop() {
				e.draw(c)
			}
		})
	}
	b.Run("Capture", func(b *testing.B) {
		for b.Loop() {
			e.stamp = e.selection().Sprite()
		}
	})
}
