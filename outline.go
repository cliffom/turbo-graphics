package graphics

// RectangleWithStyle draws inward from inclusive corners in either order.
// Each horizontal side restarts at the left and each vertical side at the
// top, even when clipped. Width extends only across a side. Overlapping
// bands combine their marks. A row or column uses only its long axis,
// and a single point samples step zero.
func (c *Canvas) RectangleWithStyle(x0, y0, x1, y1 int, style LineStyle, ink Color) {
	if !style.valid() {
		return
	}
	w := max(1, style.Width)
	if w == 1 && style.Pattern == LineSolid {
		c.Rectangle(x0, y0, x1, y1, ink)
		return
	}
	x0, x1 = min(x0, x1), max(x0, x1)
	y0, y1 = min(y0, y1), max(y0, y1)
	size := c.Size()
	left, right := max(0, x0), min(size.X-1, x1)
	top, bottom := max(0, y0), min(size.Y-1, y1)
	if left > right || top > bottom {
		return
	}

	// Ordered unsigned differences cover even MinInt through MaxInt.
	// Cap the inset before adding and reduce distances before converting.
	period := uint(8 * w)
	if x0 != x1 || y0 == y1 {
		dy := int(min(uint(w-1), uint(y1)-uint(y0)))
		for x := left; x <= right; x++ {
			if style.Pattern.selected(int64((uint(x)-uint(x0))%period), w) {
				c.FillRectangle(x, y0, x, y0+dy, ink)
				c.FillRectangle(x, y1-dy, x, y1, ink)
			}
		}
	}
	if y0 != y1 {
		dx := int(min(uint(w-1), uint(x1)-uint(x0)))
		for y := top; y <= bottom; y++ {
			if style.Pattern.selected(int64((uint(y)-uint(y0))%period), w) {
				c.FillRectangle(x0, y, x0+dx, y, ink)
				c.FillRectangle(x1-dx, y, x1, y, ink)
			}
		}
	}
}
