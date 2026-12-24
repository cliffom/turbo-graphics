package graphics

import "image"

// Pen draws connected lines in its own ink. Use it on the same goroutine
// as its canvas. The zero value stays at (0,0) and draws nothing.
type Pen struct {
	canvas *Canvas
	point  image.Point
	ink    Color
	style  LineStyle
	phase  uint64
}

// Pen returns an independent pen at (0,0) with the given opaque ink
// and a solid one-pixel line.
// A nil or uninitialized canvas returns an inert pen.
func (c *Canvas) Pen(ink Color) *Pen {
	if c.Size() == (image.Point{}) {
		return &Pen{}
	}
	return &Pen{canvas: c, ink: ink}
}

// Position returns the current point, even when it lies outside the canvas.
func (p *Pen) Position() image.Point { return p.point }

// MoveTo moves to (x,y) and restarts the pattern without drawing.
// If either coordinate is outside
// ±MaxCoordinate, the pen stays where it was.
func (p *Pen) MoveTo(x, y int) {
	if p.canvas != nil && validPoint(x, y) {
		p.point = image.Pt(x, y)
		p.phase = 0
	}
}

// LineTo continues the pattern to (x,y), sampling both endpoints.
// A repeated point samples without advancing. Hidden steps still count.
// A coordinate outside ±MaxCoordinate cancels the whole operation.
func (p *Pen) LineTo(x, y int) {
	if p.canvas == nil || !validPoint(x, y) {
		return
	}
	next := image.Pt(x, y)
	if p.style == (LineStyle{}) {
		p.canvas.line(p.point.X, p.point.Y, x, y, p.ink)
	} else {
		p.canvas.styledLine(p.point.X, p.point.Y, x, y, p.style, p.ink, p.phase)
		p.phase = p.style.advance(p.phase, p.point, next)
	}
	p.point = next
}

// MoveBy restarts the pattern and moves without drawing by dx pixels right and dy pixels down.
// Negative steps go left or up. A destination outside ±MaxCoordinate
// on either axis leaves the pen in place.
func (p *Pen) MoveBy(dx, dy int) {
	if p.canStep(dx, dy) {
		p.MoveTo(p.point.X+dx, p.point.Y+dy)
	}
}

// LineBy draws like [Pen.LineTo] using a step from the current point.
// Positive steps go right and down. A step of (0,0) samples the current
// point. A destination outside ±MaxCoordinate cancels the stroke.
func (p *Pen) LineBy(dx, dy int) {
	if p.canStep(dx, dy) {
		p.LineTo(p.point.X+dx, p.point.Y+dy)
	}
}

// Check both axes before adding. Even twice MaxCoordinate fits in int32.
func (p *Pen) canStep(dx, dy int) bool {
	return -MaxCoordinate-p.point.X <= dx && dx <= MaxCoordinate-p.point.X &&
		-MaxCoordinate-p.point.Y <= dy && dy <= MaxCoordinate-p.point.Y
}

// SetInk changes the opaque color of future strokes on this pen without
// moving it or restarting its pattern. The next stroke can repaint a join.
func (p *Pen) SetInk(ink Color) {
	if p.canvas != nil {
		p.ink = ink
	}
}

// SetStyle copies style and restarts its pattern, even for the same style.
// Invalid styles leave the pen unchanged. See [Canvas.LineWithStyle].
func (p *Pen) SetStyle(style LineStyle) {
	if p.canvas != nil && style.valid() {
		p.style = style
		p.phase = 0
	}
}
