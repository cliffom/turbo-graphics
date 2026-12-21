package graphics

import "math"

// Arc draws the curved part of a circle using the angles and limits of
// EllipticalArc. Radius zero draws a point for any nonempty sweep.
func (c *Canvas) Arc(x, y, radius, start, end int, ink Color) {
	c.EllipticalArc(x, y, radius, radius, start, end, ink)
}

// EllipticalArc draws an ellipse from start to end, including both ends.
// Degrees increase counterclockwise from the right (90 is up), following
// (x + rx*cos(angle), y - ry*sin(angle)). Equal angles draw nothing.
// Otherwise the sweep wraps at 360 and equivalent angles draw a full turn.
// Ellipse limits apply. A zero radius projects the curve onto the other
// axis. Two zero radii give a point.
func (c *Canvas) EllipticalArc(x, y, rx, ry, start, end int, ink Color) {
	if start == end || rx < 0 || ry < 0 || !validPoint(x, y) || !validPoint(rx, ry) {
		return
	}
	// Reduce before subtracting to handle even MinInt and MaxInt.
	start = (start%360 + 360) % 360
	end = (end%360 + 360) % 360
	if start == end {
		c.Ellipse(x, y, rx, ry, ink)
		return
	}
	if end < start {
		end += 360
	}
	// Within each quadrant both coordinates vary monotonically. Reflect
	// into the upper right so each piece runs from right to top.
	for start < end {
		q := start / 90
		stop := min(end, (q+1)*90)
		a, b := start-q*90, stop-q*90
		sx, sy := 1, -1
		if q%4 == 1 || q%4 == 2 {
			sx = -1
		}
		if q%4 >= 2 {
			sy = 1
		}
		if q%2 != 0 {
			a, b = 90-b, 90-a
		}
		c.arcQuadrant(x, y, rx, ry, sx, sy, a, b, ink)
		start = stop
	}
}

func arcOffset(radius, degrees int) int {
	// Avoid rounding an exact half down due to floating-point error.
	if degrees == 30 {
		return (radius + 1) / 2
	}
	return int(math.Round(float64(radius) * math.Sin(float64(degrees)*math.Pi/180)))
}

func (c *Canvas) arcQuadrant(x, y, rx, ry, sx, sy, a, b int, ink Color) {
	right, top := arcOffset(rx, 90-a), arcOffset(ry, b)
	left, bottom := arcOffset(rx, 90-b), arcOffset(ry, a)
	x0, x1 := x+sx*right, x+sx*left
	y0, y1 := y+sy*bottom, y+sy*top
	if rx == 0 || ry == 0 {
		c.FillRectangle(x0, y0, x1, y1, ink)
		return
	}
	c.Pixel(x0, y0, ink)
	c.Pixel(x1, y1, ink)
	// Sample both axes as Ellipse does, keeping only the part between
	// the endpoints. Clip before iterating, even for very large radii.
	size := c.Size()
	for row := max(0, min(y0, y1)); row <= min(size.Y-1, max(y0, y1)); row++ {
		dx := extent(row-y, ry, rx)
		if dx >= left && dx <= right {
			c.Pixel(x+sx*dx, row, ink)
		}
	}
	for col := max(0, min(x0, x1)); col <= min(size.X-1, max(x0, x1)); col++ {
		dy := extent(col-x, rx, ry)
		if dy >= bottom && dy <= top {
			c.Pixel(col, y+sy*dy, ink)
		}
	}
}
