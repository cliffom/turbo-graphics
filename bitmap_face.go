package graphics

import "fmt"

// BitmapFace is an immutable, fixed-cell font. Copies share the lettering.
// Its zero value selects the 7×13 face used by [Canvas.Text].
type BitmapFace struct{ data *bitmapData }

type bitmapData struct {
	width, height, spacing int
	rows                   ['~' - '!' + 1]string
	fallback               string
}

// NewBitmapFace copies a nonempty set of glyphs keyed by '!' through '~'.
// Width is 1 to 8, height 1 to [MaxDimension] and spacing 0 to MaxDimension.
// Spacing separates adjacent cells along the writing direction.
// Each glyph has height bytes from top to bottom. Bit width-1 is on the
// left, bit 0 on the right. Higher bits must be zero. Blank rows are valid.
// Space is always blank. Missing characters use '?' if present, else a blank.
// Invalid input returns the zero face and an error.
func NewBitmapFace(width, height, spacing int, glyphs map[rune][]byte) (BitmapFace, error) {
	if width < 1 || width > 8 {
		return BitmapFace{}, fmt.Errorf("graphics: bitmap width must be 1 to 8, got %d", width)
	}
	if height < 1 || height > MaxDimension {
		return BitmapFace{}, fmt.Errorf("graphics: bitmap height must be 1 to %d, got %d", MaxDimension, height)
	}
	if spacing < 0 || spacing > MaxDimension {
		return BitmapFace{}, fmt.Errorf("graphics: bitmap spacing must be 0 to %d, got %d", MaxDimension, spacing)
	}
	if len(glyphs) == 0 {
		return BitmapFace{}, fmt.Errorf("graphics: bitmap face needs at least one glyph")
	}
	for r, rows := range glyphs {
		if r < '!' || r > '~' {
			return BitmapFace{}, fmt.Errorf("graphics: bitmap key %q outside '!' through '~'", r)
		}
		if len(rows) != height {
			return BitmapFace{}, fmt.Errorf("graphics: %q has %d rows, want %d", r, len(rows), height)
		}
		for i, row := range rows {
			if row>>width != 0 {
				return BitmapFace{}, fmt.Errorf("graphics: %q row %d exceeds width %d", r, i+1, width)
			}
		}
	}
	d := &bitmapData{width: width, height: height, spacing: spacing}
	for r, rows := range glyphs {
		d.rows[r-'!'] = string(rows)
	}
	d.fallback = d.rows['?'-'!']
	return BitmapFace{d}, nil
}
