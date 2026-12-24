package graphics

import (
	"encoding/binary"
	"math"
	"math/bits"
)

// MaxCoordinate bounds the absolute value of line endpoints, ellipse
// centers and radii. Larger values are ignored to keep arithmetic bounded.
const MaxCoordinate = 1<<30 - 1

func validPoint(x, y int) bool {
	return x >= -MaxCoordinate && x <= MaxCoordinate && y >= -MaxCoordinate && y <= MaxCoordinate
}

// Line joins two points, including both endpoints. A zero-length line
// draws one pixel. Endpoints must be within ±MaxCoordinate.
func (c *Canvas) Line(x0, y0, x1, y1 int, ink Color) {
	if !validPoint(x0, y0) || !validPoint(x1, y1) {
		return
	}
	c.line(x0, y0, x1, y1, ink)
}

func (c *Canvas) line(x0, y0, x1, y1 int, ink Color) {
	c.tileLine(x0, y0, x1, y1, solidTile, ink)
}

// tileLine also accepts radii from a validated ellipse center. In that case
// the longer distance is at most MaxCoordinate, even for a far endpoint.
func (c *Canvas) tileLine(x0, y0, x1, y1 int, tile fillTile, ink Color) {
	// Walk the longer axis, clipped before iteration. Compute each minor
	// coordinate from the original line so clipping does not change its slope.
	steep := math.Abs(float64(y1-y0)) > math.Abs(float64(x1-x0))
	limit := c.pixels.Bounds().Dx()
	if steep {
		x0, y0, x1, y1 = y0, x0, y1, x1
		limit = c.pixels.Bounds().Dy()
	}
	if x1 < x0 {
		x0, y0, x1, y1 = x1, y1, x0, y0
	}
	if x0 == x1 {
		c.fillPixel(x0, y0, tile, ink)
		return
	}
	// Shift the minor axis into nonnegative coordinates so integer
	// division rounds consistently on both sides of the canvas edge.
	width := int64(x1 - x0)
	base := (int64(y0)+MaxCoordinate)*width + width/2
	minor := func(x int) int {
		step := int64(x-x0) * int64(y1-y0)
		return int((base+step)/width) - MaxCoordinate
	}
	first, last := max(0, x0), min(limit-1, x1)
	// Keep pattern selection out of the ordinary line loop.
	if tile == solidTile {
		for x := first; x <= last; x++ {
			y := minor(x)
			if steep {
				c.Pixel(y, x, ink)
			} else {
				c.Pixel(x, y, ink)
			}
		}
		return
	}
	for x := first; x <= last; x++ {
		y := minor(x)
		if steep {
			c.fillPixel(y, x, tile, ink)
		} else {
			c.fillPixel(x, y, tile, ink)
		}
	}
}

// Rectangle outlines a box with two opposite corners, both inclusive.
func (c *Canvas) Rectangle(x0, y0, x1, y1 int, ink Color) {
	c.FillRectangle(x0, y0, x1, y0, ink)
	c.FillRectangle(x0, y1, x1, y1, ink)
	c.FillRectangle(x0, y0, x0, y1, ink)
	c.FillRectangle(x1, y0, x1, y1, ink)
}

// FillRectangle fills a box with two opposite corners, both inclusive.
func (c *Canvas) FillRectangle(x0, y0, x1, y1 int, ink Color) {
	size := c.pixels.Bounds().Max
	left, top := max(0, min(x0, x1)), max(0, min(y0, y1))
	right, bottom := min(size.X-1, max(x0, x1)), min(size.Y-1, max(y0, y1))
	if left > right || top > bottom {
		return
	}
	c.state.dirty = true

	p := c.pixels
	start := p.PixOffset(left, top)
	width := (right - left + 1) * pixelBytes
	height := bottom - top + 1
	// Only full backing rows are contiguous. Shallow bands are faster
	// with row copies in BenchmarkFillLayout, even when packed.
	const minPackedRows = 32
	if width == p.Stride && height >= minPackedRows {
		width *= height
		bottom = top
	}
	row := p.Pix[start : start+width]
	v := ink.rgba()
	row[0], row[1], row[2], row[3] = v.R, v.G, v.B, v.A
	// Double the painted prefix, then reuse the same small source
	// for large clears. copy truncates the last block to fit.
	const maxBlock = 32 << 10
	for n := pixelBytes; n < len(row); {
		n += copy(row[n:], row[:min(n, maxBlock)])
	}
	for y := top + 1; y <= bottom; y++ {
		start += p.Stride
		copy(p.Pix[start:start+len(row)], row)
	}
}

// Circle outlines a circle. Radius zero draws a pixel. See Ellipse for limits.
func (c *Canvas) Circle(x, y, radius int, ink Color) {
	c.Ellipse(x, y, radius, radius, ink)
}

// FillCircle draws a solid circle with the same boundary as Circle.
func (c *Canvas) FillCircle(x, y, radius int, ink Color) {
	c.FillEllipse(x, y, radius, radius, ink)
}

// Ellipse outlines an ellipse centered at (x,y) with horizontal and vertical
// radii rx and ry. A zero radius collapses that axis. Negative radii and
// arguments outside ±MaxCoordinate are ignored.
func (c *Canvas) Ellipse(x, y, rx, ry int, ink Color) {
	c.ellipse(x, y, rx, ry, solidTile, ink, false)
}

// FillEllipse draws a solid ellipse with the same boundary as Ellipse.
func (c *Canvas) FillEllipse(x, y, rx, ry int, ink Color) {
	c.ellipse(x, y, rx, ry, solidTile, ink, true)
}

// FillCircleWithStyle applies style to [Canvas.FillCircle], including the rim.
func (c *Canvas) FillCircleWithStyle(x, y, radius int, style FillStyle, ink Color) {
	c.FillEllipseWithStyle(x, y, radius, radius, style, ink)
}

// FillEllipseWithStyle applies style to [Canvas.FillEllipse], including
// the boundary. A collapsed axis still uses the same canvas coordinates.
func (c *Canvas) FillEllipseWithStyle(x, y, rx, ry int, style FillStyle, ink Color) {
	c.ellipse(x, y, rx, ry, style.tile(), ink, true)
}

func (c *Canvas) ellipse(x, y, rx, ry int, tile fillTile, ink Color, fill bool) {
	if tile == 0 || rx < 0 || ry < 0 || !validPoint(x, y) || !validPoint(rx, ry) {
		return
	}
	if rx == 0 || ry == 0 {
		c.fillBox(x-rx, y-ry, x+rx, y+ry, tile, ink)
		return
	}
	size := c.pixels.Bounds().Max
	// Sample along both axes to keep shallow and steep arcs connected.
	for row := max(0, y-ry); row <= min(size.Y-1, y+ry); row++ {
		dx := extent(row-y, ry, rx)
		if fill && tile == solidTile {
			c.solidSpan(x-dx, x+dx, row, ink)
		} else if fill {
			c.fillBox(x-dx, row, x+dx, row, tile, ink)
		} else {
			c.Pixel(x-dx, row, ink)
			c.Pixel(x+dx, row, ink)
		}
	}
	for col := max(0, x-rx); col <= min(size.X-1, x+rx); col++ {
		dy := extent(col-x, rx, ry)
		if tile == solidTile {
			c.Pixel(col, y-dy, ink)
			c.Pixel(col, y+dy, ink)
			continue
		}
		c.fillPixel(col, y-dy, tile, ink)
		c.fillPixel(col, y+dy, tile, ink)
	}
}

func extent(offset, radius, otherRadius int) int {
	t := float64(offset) / float64(radius)
	return int(math.Round(float64(otherRadius) * math.Sqrt(1-t*t)))
}

// solidSpan paints a short inclusive run on an already clipped row.
// Quadrants can traverse the row in either direction.
func (c *Canvas) solidSpan(x0, x1, y int, ink Color) {
	// Keep prefix doubling for long runs. BenchmarkSolidSpans covers
	// both sides of this crossover. Coordinates come from bounded radii.
	const maxSpanPixels = 256
	if max(x0, x1)-min(x0, x1) >= maxSpanPixels {
		c.FillRectangle(x0, y, x1, y, ink)
		return
	}
	p := c.pixels
	left, right := max(0, min(x0, x1)), min(p.Rect.Max.X-1, max(x0, x1))
	if left > right {
		return
	}
	c.state.dirty = true
	start := p.PixOffset(left, y)
	row := p.Pix[start : start+(right-left+1)*pixelBytes]
	word := bits.ReverseBytes32(uint32(ink)<<8 | 0xff)
	pair := uint64(word)<<32 | uint64(word)
	// Write eight pixels at a time, then pairs and a possible odd pixel.
	for len(row) >= 32 {
		binary.LittleEndian.PutUint64(row, pair)
		binary.LittleEndian.PutUint64(row[8:], pair)
		binary.LittleEndian.PutUint64(row[16:], pair)
		binary.LittleEndian.PutUint64(row[24:], pair)
		row = row[32:]
	}
	for len(row) >= 8 {
		binary.LittleEndian.PutUint64(row, pair)
		row = row[8:]
	}
	if len(row) != 0 {
		binary.LittleEndian.PutUint32(row, word)
	}
}
