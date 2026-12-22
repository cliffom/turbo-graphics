// Package animation filters logical input samples and dispatches animation
// callbacks. Callers provide the clock, focus and device readings.
package animation

import (
	"image"
	"time"
)

// Loop owns the input history and optional fixed clock for one run.
// The zero value handles a static display. Set Update for display-paced
// animation or use NewFixed for fixed-rate animation.
type Loop struct {
	Update      func(Input) bool
	HandleClose bool
	fixed       fixedAnimation
	input       inputState
	stopped     bool
}

// Fixed reports whether the caller should supply timestamps.
func (l *Loop) Fixed() bool { return l.fixed.hz != 0 }

// Connected reports whether the last focused sample had a gamepad.
func (l *Loop) Connected() bool { return l.input.pad.connected }

// Paused reports whether the loop is waiting for focus to return.
func (l *Loop) Paused() bool { return l.input.paused }

// Frame applies one display sample in canvas coordinates. It returns
// false on unhandled Escape or callback termination and remains stopped.
func (l *Loop) Frame(now time.Time, focused bool, raw Sample, size image.Point) bool {
	// Native resizing can force extra updates before the backend exits.
	if l.stopped {
		return false
	}
	if l.HandleClose && raw.CloseRequested {
		l.input.pendingClose = true
	}
	if !focused {
		l.input.paused = true
		return true
	}

	// Check before a long frame resets held controls. On focus return
	// the filter blocks every held key until it is released.
	if !l.input.paused {
		if l.HandleClose {
			l.input.consumeCloseKeys(&raw)
		} else if raw.Down&^(l.input.blocked&^raw.Pressed)&KeyBit(Escape) != 0 {
			l.stopped = true
			return false
		}
	}

	var steps int
	if l.Fixed() {
		var interrupted bool
		steps, interrupted = l.fixed.steps(now, l.input.paused)
		if interrupted {
			l.input.paused = true
		}
	}
	in := l.input.filter(raw, size)
	in.closeRequested = l.input.pendingClose
	l.input.pendingClose = false
	switch {
	case l.Fixed():
		l.stopped = !l.fixed.advance(steps, in, l.Update)
	case l.Update != nil:
		l.stopped = !l.Update(in)
	}
	return !l.stopped
}
