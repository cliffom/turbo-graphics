package graphics

import "image"

// BoundaryFill paints every pixel reachable from (x,y) by horizontal or
// vertical steps without crossing the exact opaque border color. Existing
// ink and transparent pixels allow passage unless they match the border.
// Ink may equal border. An opening can let paint reach the canvas edges.
// A seed on the border or outside the canvas has no effect.
func (c *Canvas) BoundaryFill(x, y int, border, ink Color) {
	c.fillRegion(image.Pt(x, y), border, ink)
}

func (c *Canvas) fillRegion(seed image.Point, border, ink Color) {
	bounds := image.Rectangle{Max: c.Size()}
	if !seed.In(bounds) {
		return
	}
	stop := border.rgba()
	if c.pixels.RGBAAt(seed.X, seed.Y) == stop {
		return
	}

	// Mark discovery before painting. Only undiscovered pixels need a
	// color test, so every comparison reads the original picture.
	width := bounds.Dx()
	seen := make([]byte, (width*bounds.Dy()+7)/8)
	mark := func(p image.Point) bool {
		i := p.Y*width + p.X
		bit := byte(1 << (i % 8))
		if seen[i/8]&bit != 0 {
			return false
		}
		seen[i/8] |= bit
		return true
	}
	mark(seed)
	front := []image.Point{seed}
	var next []image.Point
	for len(front) > 0 {
		for _, p := range front {
			c.Pixel(p.X, p.Y, ink)
			for _, q := range [...]image.Point{{p.X - 1, p.Y}, {p.X + 1, p.Y}, {p.X, p.Y - 1}, {p.X, p.Y + 1}} {
				if q.In(bounds) && mark(q) && c.pixels.RGBAAt(q.X, q.Y) != stop {
					next = append(next, q)
				}
			}
		}
		front, next = next, front[:0]
	}
}
