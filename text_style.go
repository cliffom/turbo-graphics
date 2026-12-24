package graphics

import (
	"image"
	"math"
	"unicode/utf8"

	"golang.org/x/image/font/basicfont"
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
	along, across, gap := basicfont.Face7x13.Advance, basicfont.Face7x13.Height, 0
	if d := s.Face.data; d != nil {
		along, across, gap = d.width, d.height, d.spacing
	}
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
