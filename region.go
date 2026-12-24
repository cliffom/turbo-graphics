package graphics

import "image"

// BoundaryFill paints every pixel reachable from (x,y) by horizontal or
// vertical steps without crossing the exact opaque border color. Existing
// ink and transparent pixels allow passage unless they match the border.
// Ink may equal border. An opening can let paint reach the canvas edges.
// A seed on the border or outside the canvas has no effect.
func (c *Canvas) BoundaryFill(x, y int, border, ink Color) {
	c.fillRegion(image.Pt(x, y), &border, solidTile, ink)
}

// FloodFillWithStyle selects pixels from the same exact RGBA region as
// [Canvas.FloodFill]. Gaps preserve their pixels and allow passage, even
// at the seed. An off-canvas seed or one already equal to ink does nothing.
func (c *Canvas) FloodFillWithStyle(x, y int, style FillStyle, ink Color) {
	tile := style.tile()
	if tile == solidTile {
		if c != nil && c.pixels != nil {
			c.FloodFill(x, y, ink)
		}
		return
	}
	c.fillRegion(image.Pt(x, y), nil, tile, ink)
}

// BoundaryFillWithStyle selects pixels from the original [Canvas.BoundaryFill]
// region. Gaps allow passage and preserve all four channels. The border
// itself is excluded, even when ink matches it.
func (c *Canvas) BoundaryFillWithStyle(x, y int, border Color, style FillStyle, ink Color) {
	c.fillRegion(image.Pt(x, y), &border, style.tile(), ink)
}

func (c *Canvas) fillRegion(seed image.Point, border *Color, tile fillTile, ink Color) {
	bounds := image.Rectangle{Max: c.Size()}
	if tile == 0 || !seed.In(bounds) {
		return
	}
	from := c.pixels.RGBAAt(seed.X, seed.Y)
	// Flood includes the seed color. Boundary excludes the border color.
	match := from
	if border != nil {
		match = border.rgba()
		if from == match {
			return
		}
	} else if from == ink.rgba() {
		return
	}

	accepts := func(p image.Point) bool {
		pixel := c.pixels.RGBAAt(p.X, p.Y)
		if border != nil {
			return pixel != match
		}
		return pixel == match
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
			c.fillPixel(p.X, p.Y, tile, ink)
			for _, q := range [...]image.Point{{p.X - 1, p.Y}, {p.X + 1, p.Y}, {p.X, p.Y - 1}, {p.X, p.Y + 1}} {
				if q.In(bounds) && mark(q) && accepts(q) {
					next = append(next, q)
				}
			}
		}
		front, next = next, front[:0]
	}
}
