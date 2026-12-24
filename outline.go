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

// Curves sample both axes without a traversal order for dashes.
func (s LineStyle) contours() int {
	if !s.valid() || (s.Pattern != LineSolid && s.Pattern != CustomLinePattern(0xff)) {
		return 0
	}
	return max(1, s.Width)
}

// RoundRectangleWithStyle draws inward [Canvas.RoundRectangle] contours.
// Only solid and all-ones custom patterns draw. Clamp the radius before
// insetting, shrink it toward zero and stop when either side runs out.
func (c *Canvas) RoundRectangleWithStyle(x0, y0, x1, y1, radius int, style LineStyle, ink Color) {
	if radius < 0 || radius > MaxCoordinate {
		return
	}
	x0, x1 = min(x0, x1), max(x0, x1)
	y0, y1 = min(y0, y1), max(y0, y1)
	// Half the ordered distance fits in int even for opposite extremes.
	last := min(int((uint(x1)-uint(x0))/2), int((uint(y1)-uint(y0))/2))
	radius = min(radius, last)
	for i, n := 0, style.contours(); i < n && i <= last; i++ {
		c.RoundRectangle(x0+i, y0+i, x1-i, y1-i, max(0, radius-i), ink)
	}
}

// CircleWithStyle draws inward [Canvas.Circle] contours down to radius
// zero. Only solid and all-ones custom patterns draw.
func (c *Canvas) CircleWithStyle(x, y, radius int, style LineStyle, ink Color) {
	c.EllipseWithStyle(x, y, radius, radius, style, ink)
}

// EllipseWithStyle draws inward [Canvas.Ellipse] contours, reducing both
// radii by one per layer through the first zero radius. Only solid and
// all-ones custom patterns draw.
func (c *Canvas) EllipseWithStyle(x, y, rx, ry int, style LineStyle, ink Color) {
	if !validPoint(rx, ry) {
		return
	}
	for i, n := 0, style.contours(); i < n && i <= min(rx, ry); i++ {
		c.Ellipse(x, y, rx-i, ry-i, ink)
	}
}

// ArcWithStyle draws inward [Canvas.Arc] contours at the original angles,
// including radius zero. Only solid and all-ones custom patterns draw.
func (c *Canvas) ArcWithStyle(x, y, radius, start, end int, style LineStyle, ink Color) {
	c.EllipticalArcWithStyle(x, y, radius, radius, start, end, style, ink)
}

// EllipticalArcWithStyle draws inward [Canvas.EllipticalArc] contours at
// the original angles through the first zero radius. Only solid and
// all-ones custom patterns draw.
func (c *Canvas) EllipticalArcWithStyle(x, y, rx, ry, start, end int, style LineStyle, ink Color) {
	if !validPoint(rx, ry) {
		return
	}
	for i, n := 0, style.contours(); i < n && i <= min(rx, ry); i++ {
		c.EllipticalArc(x, y, rx-i, ry-i, start, end, ink)
	}
}
