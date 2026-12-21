package graphics

// RoundRectangle outlines a rectangle with circular corners. The opposite
// corners are inclusive and may be in either order. The radius must be
// between zero and MaxCoordinate. It shrinks to at most half the shorter
// corner distance, rounded down before clipping. Zero gives Rectangle.
func (c *Canvas) RoundRectangle(x0, y0, x1, y1, radius int, ink Color) {
	c.rounded(x0, y0, x1, y1, radius, ink, false)
}

// FillRoundRectangle fills a RoundRectangle, including its boundary.
// A single row or column becomes a line. A single pixel becomes a point.
func (c *Canvas) FillRoundRectangle(x0, y0, x1, y1, radius int, ink Color) {
	c.rounded(x0, y0, x1, y1, radius, ink, true)
}

func (c *Canvas) rounded(x0, y0, x1, y1, r int, ink Color, fill bool) {
	if r < 0 || r > MaxCoordinate {
		return
	}
	x0, x1 = min(x0, x1), max(x0, x1)
	y0, y1 = min(y0, y1), max(y0, y1)
	// The ordered distance fits in uint even from MinInt to MaxInt.
	r = min(r, int((uint(x1)-uint(x0))/2), int((uint(y1)-uint(y0))/2))
	if r == 0 {
		if fill {
			c.FillRectangle(x0, y0, x1, y1, ink)
		} else {
			c.Rectangle(x0, y0, x1, y1, ink)
		}
		return
	}
	// Sample rows and columns as in Ellipse. Between corner centers
	// the offset is zero, giving the straight sections.
	left, right, top, bottom := x0+r, x1-r, y0+r, y1-r
	size := c.Size()
	for y := max(0, y0); y <= min(size.Y-1, y1); y++ {
		dx := extent(y-min(max(y, top), bottom), r, r)
		if fill {
			c.FillRectangle(left-dx, y, right+dx, y, ink)
		} else {
			c.Pixel(left-dx, y, ink)
			c.Pixel(right+dx, y, ink)
		}
	}
	for x := max(0, x0); x <= min(size.X-1, x1); x++ {
		dy := extent(x-min(max(x, left), right), r, r)
		c.Pixel(x, top-dy, ink)
		c.Pixel(x, bottom+dy, ink)
	}
}
