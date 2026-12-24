package graphics

import (
	"encoding/binary"
	"image"
	"math"
	"math/bits"
	"unicode/utf8"

	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"
)

// TextAlign chooses the horizontal anchor of the measured rectangle.
type TextAlign uint8

// Horizontal anchors.
const (
	TextLeft   TextAlign = iota // Left edge.
	TextCenter                  // Left edge plus half the width, rounded down.
	TextRight                   // Exclusive right edge.
)

// TextVAlign chooses the vertical anchor of the measured rectangle.
type TextVAlign uint8

// Vertical anchors.
const (
	TextTop    TextVAlign = iota // Top edge.
	TextMiddle                   // Top edge plus half the height, rounded down.
	TextBottom                   // Exclusive bottom edge.
)

// TextDirection sets the order of upright glyphs.
type TextDirection uint8

// Writing directions.
const (
	TextHorizontal TextDirection = iota // Left to right.
	TextVertical                        // Top to bottom.
)

// TextStyle places one row or column of text. The zero style uses the
// default 7×13 face at 1×, left to right from the top left.
type TextStyle struct {
	Face      BitmapFace
	Scale     int // Integer magnification. Zero selects 1×.
	Align     TextAlign
	VAlign    TextVAlign
	Direction TextDirection
}

// TextSizeWithStyle measures the entire scaled line in canvas pixels,
// including spaces and spacing between cells. Every rune counts once,
// including controls and each malformed byte. Empty text, negative scale,
// unknown options or overflow of either dimension return the zero point.
func TextSizeWithStyle(text string, style TextStyle) image.Point {
	return style.layout(text).size
}

type textLayout struct {
	size, offset   image.Point
	scale, advance int
}

func (s TextStyle) layout(text string) textLayout {
	if text == "" || s.Scale < 0 || s.Align > TextRight || s.VAlign > TextBottom || s.Direction > TextVertical {
		return textLayout{}
	}
	scale := max(1, s.Scale)
	d := s.Face.metrics()
	along, across, gap := d.width, d.height, d.spacing
	if s.Direction == TextVertical {
		along, across = across, along
	}

	// The first cell fits without a gap. Only scale the stride if a
	// second cell exists, since the unused stride alone could overflow.
	limit := math.MaxInt / scale
	extra := utf8.RuneCountInString(text) - 1
	if along > limit || across > limit || extra > (limit-along)/(along+gap) {
		return textLayout{}
	}
	l := textLayout{scale: scale}
	if extra > 0 {
		l.advance = (along + gap) * scale
	}
	w, h := along*scale+extra*l.advance, across*scale
	if s.Direction == TextVertical {
		w, h = h, w
	}
	l.size = image.Pt(w, h)
	switch s.Align {
	case TextCenter:
		l.offset.X = w / 2
	case TextRight:
		l.offset.X = w
	}
	switch s.VAlign {
	case TextMiddle:
		l.offset.Y = h / 2
	case TextBottom:
		l.offset.Y = h
	}
	return l
}

// Reject lines ending before the canvas before subtracting offsets.
// A visible origin fits in int even when the opposite edge does not.
func (l textLayout) origin(x, y int) (image.Point, bool) {
	if l.size.X == 0 || x <= l.offset.X-l.size.X || y <= l.offset.Y-l.size.Y {
		return image.Point{}, false
	}
	return image.Pt(x-l.offset.X, y-l.offset.Y), true
}

// Pack basicfont once, reserving the seventh column even on the last cell.
var defaultBitmap = func() *bitmapData {
	face := basicfont.Face7x13
	d := &bitmapData{width: face.Advance, height: face.Height}
	pack := func(r rune) string {
		_, mask, p, _, _ := face.Glyph(fixed.P(0, face.Ascent), r)
		rows := make([]byte, d.height)
		for y := range rows {
			for x := range face.Width {
				if _, _, _, a := mask.At(p.X+x, p.Y+y).RGBA(); a != 0 {
					rows[y] |= 1 << (d.width - 1 - x)
				}
			}
		}
		return string(rows)
	}
	for i := range d.rows {
		d.rows[i] = pack('!' + rune(i))
	}
	d.fallback = pack('�')
	return d
}()

func (f BitmapFace) metrics() *bitmapData {
	if f.data == nil {
		return defaultBitmap
	}
	return f.data
}

func (d *bitmapData) glyph(r rune) string {
	if r == ' ' {
		return ""
	}
	if r >= '!' && r <= '~' {
		if rows := d.rows[r-'!']; rows != "" {
			return rows
		}
	}
	return d.fallback
}

// TextWithStyle anchors the [TextSizeWithStyle] rectangle at (x,y) in
// local canvas coordinates, then clips. Vertical letters remain upright.
// Only set bits paint. Invalid or empty lines leave the canvas unchanged.
func (c *Canvas) TextWithStyle(x, y int, text string, style TextStyle, ink Color) {
	l := style.layout(text)
	p, ok := l.origin(x, y)
	size := c.Size()
	if !ok || size.X == 0 {
		return
	}
	d := style.Face.metrics()
	for _, r := range text {
		if p.X >= size.X || p.Y >= size.Y {
			return
		}
		if p.X > -d.width*l.scale && p.Y > -d.height*l.scale {
			c.drawGlyph(p, size, d.glyph(r), d.width, l.scale, ink)
		}
		if style.Direction == TextVertical {
			p.Y = textStep(p.Y, l.advance, size.Y)
		} else {
			p.X = textStep(p.X, l.advance, size.X)
		}
	}
}

// Clip before addition so even a MaxInt step from a positive origin is safe.
func textStep(start, step, limit int) int {
	if start >= limit-step {
		return limit
	}
	return start + step
}

func (c *Canvas) drawGlyph(p, size image.Point, rows string, width, scale int, ink Color) {
	if len(rows) == 0 {
		return
	}
	if scale > 4 || p.X < 0 || p.Y < 0 || width*scale > size.X-p.X || len(rows)*scale > size.Y-p.Y {
		c.drawClippedGlyph(p, size, rows, width, scale, ink)
		return
	}

	// The whole cell fits. Pack opaque RGBA once and use the backing
	// stride, which can be wider than the local view.
	pix := c.pixels
	start := pix.PixOffset(p.X, p.Y)
	word := bits.ReverseBytes32(uint32(ink)<<8 | 0xff)
	pair := uint64(word)<<32 | uint64(word)
	var painted byte
	for i := 0; i < len(rows); i++ {
		mask := rows[i]
		painted |= mask
		// Bit zero is the rightmost column. Clear one lit bit per step.
		for ; mask != 0; mask &= mask - 1 {
			col := width - 1 - bits.TrailingZeros8(mask)
			at := start + col*scale*pixelBytes
			switch scale {
			case 1:
				binary.LittleEndian.PutUint32(pix.Pix[at:], word)
			case 2:
				binary.LittleEndian.PutUint64(pix.Pix[at:], pair)
				binary.LittleEndian.PutUint64(pix.Pix[at+pix.Stride:], pair)
			case 3:
				putTriple(pix.Pix, at, pair, word)
				putTriple(pix.Pix, at+pix.Stride, pair, word)
				putTriple(pix.Pix, at+2*pix.Stride, pair, word)
			default: // 4×
				putFour(pix.Pix, at, pair)
				putFour(pix.Pix, at+pix.Stride, pair)
				putFour(pix.Pix, at+2*pix.Stride, pair)
				putFour(pix.Pix, at+3*pix.Stride, pair)
			}
		}
		start += pix.Stride * scale
	}
	if painted != 0 {
		c.state.dirty = true
	}
}

func (c *Canvas) drawClippedGlyph(p, size image.Point, rows string, width, scale int, ink Color) {
	top := p.Y
	for row := 0; row < len(rows) && top < size.Y; row++ {
		bottom := textStep(top, scale, size.Y)
		if bottom > 0 && rows[row] != 0 {
			left := p.X
			for bit := byte(1 << (width - 1)); bit != 0 && left < size.X; bit >>= 1 {
				right := textStep(left, scale, size.X)
				if right > 0 && rows[row]&bit != 0 {
					c.FillRectangle(left, top, right-1, bottom-1, ink)
				}
				left = right
			}
		}
		top = bottom
	}
}

// The three pixels fit in the visible cell. Bound the row once for both writes.
func putTriple(dst []byte, at int, pair uint64, word uint32) {
	row := dst[at : at+12 : at+12]
	binary.LittleEndian.PutUint64(row, pair)
	binary.LittleEndian.PutUint32(row[8:], word)
}

func putFour(dst []byte, at int, pair uint64) {
	row := dst[at : at+16 : at+16]
	binary.LittleEndian.PutUint64(row, pair)
	binary.LittleEndian.PutUint64(row[8:], pair)
}
