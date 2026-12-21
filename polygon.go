package graphics

import "image"

// Polyline joins consecutive points with Line. Fewer than two points or
// any coordinate outside ±MaxCoordinate leave the canvas unchanged.
// The points are neither modified nor retained.
func (c *Canvas) Polyline(points []image.Point, ink Color) {
	if validPath(points, 2) {
		c.path(points, ink, false)
	}
}

// Polygon draws a closed Polyline, joining the last point to the first.
// It requires at least three entries and accepts repeated points.
func (c *Canvas) Polygon(points []image.Point, ink Color) {
	if validPath(points, 3) {
		c.path(points, ink, true)
	}
}

func validPath(points []image.Point, minimum int) bool {
	if len(points) < minimum {
		return false
	}
	for _, p := range points {
		if !validPoint(p.X, p.Y) {
			return false
		}
	}
	return true
}

func (c *Canvas) path(points []image.Point, ink Color, closed bool) {
	prev := points[0]
	for _, p := range points[1:] {
		c.Line(prev.X, prev.Y, p.X, p.Y, ink)
		prev = p
	}
	if closed {
		c.Line(prev.X, prev.Y, points[0].X, points[0].Y, ink)
	}
}
