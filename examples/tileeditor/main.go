// Command tileeditor selects, edits and stamps artwork. Use -png board.png
// to save to a new file or load an existing board. Otherwise use memory.
package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"image"
	"image/png"
	"io"
	"log"
	"os"

	graphics "github.com/cliffom/turbo-graphics"
)

const (
	tileSize                   = 16
	boardWidth                 = 6 * tileSize
	boardHeight                = 4 * tileSize
	mint        graphics.Color = 0x69ebc8
	gold        graphics.Color = 0xffcf65
	paper       graphics.Color = 0xf7f0df
	night       graphics.Color = 0x14192e
)

var (
	sheetBox = image.Rect(20, 60, 148, 188)  // 4×
	boardBox = image.Rect(268, 60, 460, 188) // 2×
)

func main() {
	path := flag.String("png", "", "optional PNG path (save creates a new file)")
	flag.Parse()
	screen, err := graphics.New(480, 270)
	if err != nil {
		log.Fatal(err)
	}
	e, err := newEditor(*path)
	if err != nil {
		log.Fatal(err)
	}
	options := graphics.WindowOptions{Title: "Tile Editor", InitialScale: 2, IntegerScale: true}
	if err := screen.AnimateWithOptions(func(in graphics.Input) bool {
		if !e.update(in) {
			return false
		}
		e.draw(screen)
		return true
	}, options); err != nil {
		log.Fatal(err)
	}
}

type editor struct {
	sheet, board *graphics.Canvas
	selected     image.Point // top left in sheet pixels
	stamp        *graphics.Sprite
	status       string
	path         string
	frame        *image.RGBA
	saved        []byte
}

func newEditor(path string) (*editor, error) {
	sheet, err := graphics.New(32, 32)
	if err != nil {
		return nil, err
	}
	board, err := graphics.New(boardWidth, boardHeight)
	if err != nil {
		return nil, err
	}
	e := &editor{sheet: sheet, board: board, path: path, frame: image.NewRGBA(image.Rectangle{Max: board.Size()})}
	e.reset()
	return e, nil
}

func (e *editor) reset() {
	palette := map[rune]graphics.Color{'o': gold, '+': paper, 'x': 0xff7587, '*': mint, '#': 0x378494, 'b': 0x8592ff, '-': graphics.Black}
	tiles := [][]string{
		{"   xx   ", " xxxxx  ", "xx++xxx ", " xxx+xx ", "   x    ", " * # ** ", "  *#*   ", "   #    "},
		{"   oo   ", "  o++o  ", " o++++o ", "o++++++o", "ooo--ooo", "  ++++  ", "  ++++  ", "   oo   "},
		{"   *    ", "  ***   ", " *****  ", "  ***   ", " **#**  ", "**###** ", "   #    ", "  ###   "},
		{"        ", "  bbbb  ", " b+bbbb ", "b++bb##b", " bbbb## ", "  bbb#  ", "   b#   ", "        "},
	}
	e.sheet.ClearTransparent()
	for i, rows := range tiles {
		e.sheet.DrawSprite(i%2*tileSize, i/2*tileSize, graphics.MustNewSprite(rows, palette), 2)
	}
	e.board.ClearTransparent()
	e.selected = image.Point{}
	e.stamp = e.selection().Sprite()
	e.status = "Choose a tile or stamp the board"
}

func (e *editor) selection() *graphics.Canvas {
	// Mouse input snaps to one of four complete cells.
	v, err := e.sheet.View(image.Rect(0, 0, tileSize, tileSize).Add(e.selected))
	if err != nil {
		panic(err)
	}
	return v
}

func (e *editor) update(in graphics.Input) bool {
	x, y, inside := in.MousePosition()
	p := image.Pt(x, y)
	switch {
	case in.KeyPressed(graphics.KeyQ):
		return false
	case in.KeyPressed(graphics.KeyR):
		e.reset()
	case in.KeyPressed(graphics.KeyC):
		e.stamp = e.selection().Sprite()
		e.status = "Captured a new stamp"
	case in.KeyPressed(graphics.KeyE):
		e.selection().Clear(graphics.Blue)
		e.status = "Source changed / stamp kept"
	case in.KeyPressed(graphics.KeyS):
		e.result("Saved PNG", e.save())
	case in.KeyPressed(graphics.KeyL):
		e.result("Loaded PNG", e.load())
	case inside && in.MousePressed(graphics.MouseLeft):
		switch {
		case p.In(sheetBox):
			e.selected = p.Sub(sheetBox.Min).Div(4 * tileSize).Mul(tileSize)
			e.status = "Press C to capture the selection"
		case p.In(boardBox):
			at := p.Sub(boardBox.Min).Div(2 * tileSize).Mul(tileSize)
			e.board.DrawSprite(at.X, at.Y, e.stamp, 1)
			e.status = "Stamped"
		}
	case inside && p.In(sheetBox) && in.MousePressed(graphics.MouseRight):
		at := p.Sub(sheetBox.Min).Div(4)
		e.sheet.Pixel(at.X, at.Y, gold)
		e.status = "Painted one source pixel"
	}
	return true
}

func (e *editor) result(ok string, err error) {
	if err != nil {
		e.status = "PNG error / check terminal"
		log.Print(err)
	} else {
		e.status = ok
	}
}

func (e *editor) draw(screen *graphics.Canvas) {
	screen.Clear(night)
	face := graphics.TextStyle{Face: graphics.Arcade5x7(), Scale: 2}
	screen.TextWithStyle(20, 12, "TILE EDITOR", face, paper)
	face.Scale = 1
	label := func(x, y int, text string, ink graphics.Color) { screen.TextWithStyle(x, y, text, face, ink) }
	label(20, 43, "01  LIVE SHEET", mint)
	label(176, 43, "02  STAMP", gold)
	label(268, 43, "03  BOARD", mint)
	label(402, 43, "96 x 64", paper)
	preview := image.Rect(176, 60, 240, 124)
	for _, box := range []image.Rectangle{sheetBox, preview, boardBox} {
		screen.Rectangle(box.Min.X-2, box.Min.Y-2, box.Max.X+1, box.Max.Y+1, 0x556081)
		for y := box.Min.Y; y < box.Max.Y; y += 32 {
			for x := box.Min.X; x < box.Max.X; x += 32 {
				ink := graphics.Color(0x253052)
				if ((x-box.Min.X)+(y-box.Min.Y))%64 == 0 {
					ink = 0x303d60
				}
				screen.FillRectangle(x, y, x+31, y+31, ink)
			}
		}
	}
	screen.DrawCanvas(sheetBox.Min.X, sheetBox.Min.Y, e.sheet, 4)
	at := sheetBox.Min.Add(e.selected.Mul(4))
	screen.Rectangle(at.X, at.Y, at.X+63, at.Y+63, mint)
	screen.DrawSprite(preview.Min.X, preview.Min.Y, e.stamp, 4)
	screen.DrawCanvas(boardBox.Min.X, boardBox.Min.Y, e.board, 2)
	label(176, 140, "C  Capture", gold)
	label(176, 156, "E  Blue", paper)
	label(176, 172, "R  Reset", paper)
	label(20, 207, "Left click  Select / stamp     Right click  Paint gold on sheet", paper)
	label(20, 225, "S  Save PNG     L  Load PNG     Q  Quit", paper)
	screen.FillRectangle(0, 244, 479, 269, 0x253052)
	label(20, 253, e.status, mint)
	if e.path == "" {
		label(402, 253, "IN MEMORY", gold)
	} else {
		label(402, 253, "ON DISK", gold)
	}
}

// Save the board alone. A failed save leaves the previous PNG intact.
func (e *editor) save() error {
	e.board.ReadPixels(e.frame.Pix)
	var data bytes.Buffer
	if err := png.Encode(&data, e.frame); err != nil {
		return err
	}
	if e.path == "" {
		e.saved = data.Bytes()
		return nil
	}
	f, err := os.OpenFile(e.path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	_, err = data.WriteTo(f)
	return errors.Join(err, f.Close())
}

func (e *editor) load() error {
	data := e.saved
	if e.path != "" {
		f, err := os.Open(e.path)
		if err != nil {
			return err
		}
		const limit = 1 << 20
		data, err = io.ReadAll(io.LimitReader(f, limit+1))
		if err := errors.Join(err, f.Close()); err != nil {
			return err
		}
		if len(data) > limit {
			return fmt.Errorf("board PNG exceeds 1 MiB")
		}
	} else if len(data) == 0 {
		return fmt.Errorf("save a board first")
	}
	config, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return err
	}
	if image.Pt(config.Width, config.Height) != e.board.Size() {
		return fmt.Errorf("expected a %dx%d board", boardWidth, boardHeight)
	}
	src, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return err
	}
	board, err := graphics.NewFromImage(src)
	if err != nil {
		return err
	}
	e.board = board
	return nil
}
