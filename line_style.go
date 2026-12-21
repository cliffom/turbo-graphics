package graphics

// LinePattern selects which centers along a line receive ink.
type LinePattern uint8

// LineSolid paints every center.
const LineSolid LinePattern = 0

// LineStyle controls one stroke. Its zero value draws a one-pixel solid line.
// Width is in canvas pixels, from 0 through MaxDimension. Zero means one.
// Invalid widths and unknown patterns draw nothing.
type LineStyle struct {
	Width   int
	Pattern LinePattern
}

func (s LineStyle) valid() bool {
	return s.Width >= 0 && s.Width <= MaxDimension && s.Pattern == LineSolid
}

// LineWithStyle stamps squares on the pixels of [Canvas.Line], including
// both ends. A point gets one square. For width w each square covers offsets
// -(w-1)/2 through w/2 on both axes, so even widths extend farther right
// and down. Centers outside the canvas can still contribute visible ink.
// Coordinates outside ±MaxCoordinate cancel the call.
func (c *Canvas) LineWithStyle(x0, y0, x1, y1 int, style LineStyle, ink Color) {
	if !style.valid() || !validPoint(x0, y0) || !validPoint(x1, y1) {
		return
	}
	c.styledLine(x0, y0, x1, y1, style, ink)
}

func (c *Canvas) styledLine(x0, y0, x1, y1 int, style LineStyle, ink Color) {
	w := max(1, style.Width)
	if w == 1 {
		c.line(x0, y0, x1, y1, ink)
		return
	}
	lo, hi := (w-1)/2, w/2
	if x0 == x1 || y0 == y1 {
		c.FillRectangle(min(x0, x1)-lo, min(y0, y1)-lo, max(x0, x1)+hi, max(y0, y1)+hi, ink)
		return
	}

	// As in line, interpolate on the original segment with ties rounded
	// toward the larger minor coordinate. Extend the clip by the brush reach.
	size := c.Size()
	steep := max(y1-y0, y0-y1) > max(x1-x0, x0-x1)
	limit := size.X
	if steep {
		x0, y0, x1, y1 = y0, x0, y1, x1
		limit = size.Y
	}
	if x1 < x0 {
		x0, y0, x1, y1 = x1, y1, x0, y0
	}
	n := int64(x1 - x0)
	base := (int64(y0)+MaxCoordinate)*n + n/2
	for x := max(x0, -hi); x <= min(x1, limit-1+lo); x++ {
		y := int((base+int64(x-x0)*int64(y1-y0))/n) - MaxCoordinate
		if steep {
			c.FillRectangle(y-lo, x-lo, y+hi, x+hi, ink)
		} else {
			c.FillRectangle(x-lo, y-lo, x+hi, y+hi, ink)
		}
	}
}
