package graphics

import "image"

// LinePattern selects which centers along a line receive ink.
// Its underlying type changed from uint8 to uint16 after v0.19.0.
// Use [CustomLinePattern] to make a pattern from a byte.
type LinePattern uint16

const customTag LinePattern = 0x100

// CustomLinePattern repeats mask every eight centers at any width.
// The high bit selects the first center. Zero skips all centers and
// 0xff draws like [LineSolid].
func CustomLinePattern(mask byte) LinePattern { return customTag | LinePattern(mask) }

// Preset patterns count centers in units of the effective stroke width.
const (
	LineSolid  LinePattern = iota // Paint every center.
	LineDashed                    // Paint four widths of centers, then skip four widths.
	LineDotted                    // Paint one center every four widths.
)

// LineStyle controls one stroke. Its zero value draws a one-pixel solid line.
// Width is in canvas pixels, from 0 through MaxDimension. Zero means one.
// Invalid widths and unknown patterns draw nothing.
type LineStyle struct {
	Width   int
	Pattern LinePattern
}

func (s LineStyle) valid() bool {
	return s.Width >= 0 && s.Width <= MaxDimension && (s.Pattern <= LineDotted || s.Pattern >= customTag && s.Pattern <= customTag+255)
}

// LineWithStyle stamps squares on selected pixels of [Canvas.Line].
// Count one step per pixel on the longer axis from (x0,y0), even outside
// the canvas. Either endpoint can fall in a gap.
// Apply the pattern before widening, so squares may reach into gaps.
// A selected point gets one square. For width w each square covers offsets
// -(w-1)/2 through w/2 on both axes, so even widths extend farther right
// and down. Centers outside the canvas can still contribute visible ink.
// Coordinates outside ±MaxCoordinate cancel the call.
func (c *Canvas) LineWithStyle(x0, y0, x1, y1 int, style LineStyle, ink Color) {
	if !style.valid() || !validPoint(x0, y0) || !validPoint(x1, y1) {
		return
	}
	c.styledLine(x0, y0, x1, y1, style, ink, 0)
}

// PolylineWithStyle joins consecutive points with [Canvas.LineWithStyle].
// The pattern starts once per call and continues through square joins and
// hidden segments. Shared vertices count once and repeats add no steps.
// Fewer than two entries, an invalid style or any coordinate outside
// ±MaxCoordinate cancel the whole path. Points are neither changed nor kept.
func (c *Canvas) PolylineWithStyle(points []image.Point, style LineStyle, ink Color) {
	if !style.valid() || !validPath(points, 2) {
		return
	}
	c.strokePath(points, style, ink, false)
}

// PolygonWithStyle closes a path of at least three points using
// [Canvas.PolylineWithStyle] rules. The pattern continues back to the
// first point, where either sample can paint. Invalid paths draw nothing.
func (c *Canvas) PolygonWithStyle(points []image.Point, style LineStyle, ink Color) {
	if style.valid() && validPath(points, 3) {
		c.strokePath(points, style, ink, true)
	}
}

func (c *Canvas) strokePath(points []image.Point, style LineStyle, ink Color, closed bool) {
	var phase uint64
	a := points[0]
	for _, b := range points[1:] {
		c.styledLine(a.X, a.Y, b.X, b.Y, style, ink, phase)
		phase = style.advance(phase, a, b)
		a = b
	}
	if closed {
		c.styledLine(a.X, a.Y, points[0].X, points[0].Y, style, ink, phase)
	}
}

// Eight widths is a multiple of every period, including custom masks.
// Count hidden travel and reduce after each leg.
func (s LineStyle) advance(phase uint64, a, b image.Point) uint64 {
	d := b.Sub(a)
	return (phase + uint64(max(d.X, -d.X, d.Y, -d.Y))) % uint64(8*max(s.Width, 1))
}

func (c *Canvas) styledLine(x0, y0, x1, y1 int, style LineStyle, ink Color, phase uint64) {
	// A full mask can use the ordinary line and single-box fast paths.
	if style.Pattern == CustomLinePattern(0xff) {
		style.Pattern = LineSolid
	}
	w := max(1, style.Width)
	if style.Pattern == LineSolid && w == 1 {
		c.line(x0, y0, x1, y1, ink)
		return
	}
	lo, hi := (w-1)/2, w/2
	if x0 == x1 && y0 == y1 {
		if style.Pattern.selected(phase, w) {
			c.FillRectangle(x0-lo, y0-lo, x0+hi, y0+hi, ink)
		}
		return
	}
	if style.Pattern == LineSolid && (x0 == x1 || y0 == y1) {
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
	start := x0
	if x1 < x0 {
		x0, y0, x1, y1 = x1, y1, x0, y0
	}
	n := int64(x1 - x0)
	base := (int64(y0)+MaxCoordinate)*n + n/2
	first, last := max(x0, -hi), min(x1, limit-1+lo)
	// Jump between dots. Align the first visible center in the original
	// direction, even when walking the segment backwards.
	stride := 1
	if style.Pattern == LineDotted {
		stride = 4 * w
		offset := int((phase + uint64(max(first-start, start-first))) % uint64(stride))
		if start == x0 {
			offset = (stride - offset) % stride
		}
		first += offset
	}
	for x := first; x <= last; x += stride {
		k := phase + uint64(max(x-start, start-x))
		if stride == 1 && !style.Pattern.selected(k, w) {
			continue
		}
		y := int((base+int64(x-x0)*int64(y1-y0))/n) - MaxCoordinate
		px, py := x, y
		if steep {
			px, py = y, x
		}
		if w == 1 {
			c.Pixel(px, py, ink)
		} else {
			c.FillRectangle(px-lo, py-lo, px+hi, py+hi, ink)
		}
	}
}

func (p LinePattern) selected(k uint64, width int) bool {
	w := uint64(width)
	switch p {
	case LineDashed:
		return k%(8*w) < 4*w
	case LineDotted:
		return k%(4*w) == 0
	case LineSolid:
		return true
	default:
		return byte(p)&(0x80>>(k%8)) != 0
	}
}
