package graphics

import (
	"image"
	"math"
	"unicode/utf8"

	"golang.org/x/image/font/basicfont"
)

// TextSize returns the width and height of one line in canvas pixels.
// Each rune occupies a scaled 7×13 cell, including spaces and the gap
// after the final glyph. Controls, non-ASCII runes and malformed bytes
// each count as one replacement cell. Lines can exceed [MaxDimension].
// Empty text, a nonpositive scale or a dimension that overflows int
// returns the zero point.
func TextSize(text string, scale int) image.Point {
	face := basicfont.Face7x13
	if text == "" || scale <= 0 || scale > math.MaxInt/face.Height || scale > math.MaxInt/face.Advance {
		return image.Point{}
	}
	advance := face.Advance * scale
	cells := utf8.RuneCountInString(text)
	if cells > math.MaxInt/advance {
		return image.Point{}
	}
	return image.Pt(cells*advance, face.Height*scale)
}
