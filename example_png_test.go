package graphics_test

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"testing"

	graphics "github.com/cliffom/turbo-graphics"
)

func ExampleNewFromImage_png() {
	sheet, err := graphics.New(12, 8)
	if err != nil {
		panic(err)
	}
	panel, err := sheet.View(image.Rect(1, 2, 10, 8))
	if err != nil {
		panic(err)
	}
	tile, err := panel.View(image.Rect(2, 1, 7, 5))
	if err != nil {
		panic(err)
	}
	tile.ClearTransparent()
	tile.Pixel(1, 1, graphics.Black)
	tile.Pixel(3, 2, graphics.Yellow)
	frame := image.NewRGBA(image.Rectangle{Max: tile.Size()})
	tile.ReadPixels(frame.Pix)
	var data bytes.Buffer
	if err := png.Encode(&data, frame); err != nil {
		panic(err)
	}
	tile.Clear(graphics.Blue)
	picture, err := png.Decode(&data)
	if err != nil {
		panic(err)
	}
	saved, err := graphics.NewFromImage(picture)
	if err != nil {
		panic(err)
	}
	sheet.Clear(graphics.Green)
	sheet.DrawSprite(0, 0, saved.Sprite(), 1)
	fmt.Println(saved.Size(), sheet.GetPixel(0, 0) == graphics.Green, sheet.GetPixel(1, 1) == graphics.Black)
	// Output: (5,4) true true
}

func TestTilePNG(t *testing.T) {
	sheet := canvas(t, 128, 96)
	sheet.Clear(graphics.Red)
	panel := view(t, sheet, image.Rect(7, 5, 87, 69))
	tile := view(t, panel, image.Rect(10, 6, 42, 30))
	tile.ClearTransparent()
	tile.Pixel(2, 3, graphics.Black)
	tile.Pixel(28, 18, graphics.Yellow)
	stamp := tile.Sprite()
	out := image.NewRGBA(image.Rectangle{Max: tile.Size()})
	tile.ReadPixels(out.Pix)
	path := filepath.Join(t.TempDir(), "tile.png")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	writeErr := png.Encode(f, out)
	if err := errors.Join(writeErr, f.Close()); err != nil {
		t.Fatal(err)
	}
	tile.Clear(graphics.Blue)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	got, err := graphics.NewFromImage(decoded)
	if err != nil {
		t.Fatal(err)
	}
	want := make([]byte, 3072)
	want[4*(3*32+2)+3] = 255
	copy(want[4*(18*32+28):], []byte{255, 255, 85, 255})
	if got.Size() != image.Pt(32, 24) || !bytes.Equal(packed(got), want) {
		t.Fatal("incorrect PNG pixels")
	}
	checkBoardPNG(t, stamp, got.Sprite())
	got.Clear(graphics.Green)
	if !bytes.Equal(out.Pix, want) || tile.GetPixel(2, 3) != graphics.Blue || sheet.GetPixel(16, 11) != graphics.Red {
		t.Fatal("shared export")
	}
	for _, bad := range [][]byte{[]byte("bad header"), data[:len(data)/2]} {
		if _, err := png.Decode(bytes.NewReader(bad)); err == nil {
			t.Fatal("decoded broken PNG")
		}
	}
	if err := png.Encode(failedOutput{}, out); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("write error: %v", err)
	}
	partial := image.NewNRGBA(image.Rect(0, 0, 1, 1))
	partial.SetNRGBA(0, 0, color.NRGBA{A: 128})
	for _, input := range []image.Image{
		image.NewGray(image.Rect(0, 0, graphics.MaxDimension+1, 1)),
		partial,
	} {
		var buf bytes.Buffer
		if err := png.Encode(&buf, input); err != nil {
			t.Fatal(err)
		}
		pic, err := png.Decode(&buf)
		if err != nil {
			t.Fatal(err)
		}
		if c, err := graphics.NewFromImage(pic); c != nil || err == nil {
			t.Fatal("accepted unsupported PNG")
		}
	}
}

func checkBoardPNG(t *testing.T, frozen, reloaded *graphics.Sprite) {
	t.Helper()
	board := canvas(t, 68, 24)
	board.Clear(graphics.Green)
	board.DrawSprite(0, 0, frozen, 1)
	board.DrawSprite(36, 0, reloaded, 1)
	want := bytes.Repeat([]byte{0, 170, 0, 255}, 68*24)
	for _, x := range []int{0, 36} {
		copy(want[4*(3*68+x+2):], []byte{0, 0, 0, 255})
		copy(want[4*(18*68+x+28):], []byte{255, 255, 85, 255})
	}
	frame := image.NewRGBA(image.Rectangle{Max: board.Size()})
	board.ReadPixels(frame.Pix)
	var buf bytes.Buffer
	if err := png.Encode(&buf, frame); err != nil {
		t.Fatal(err)
	}
	board.Clear(graphics.Blue)
	pic, err := png.Decode(&buf)
	if err != nil {
		t.Fatal(err)
	}
	got, err := graphics.NewFromImage(pic)
	if err != nil {
		t.Fatal(err)
	}
	if got.Size() != image.Pt(68, 24) || !bytes.Equal(packed(got), want) {
		t.Fatal("saved board changed stamps, holes or surrounding pixels")
	}
}

type failedOutput struct{}

func (failedOutput) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }
