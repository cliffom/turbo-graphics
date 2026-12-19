package graphics

import (
	"time"

	"github.com/cliffom/turbo-graphics/internal/animtest"
)

type fixedSample = animtest.Sample[Key, MouseButton, GamepadButton]

type fixedDriver struct {
	w   window
	now time.Time
}

func init() {
	animtest.Register(newFixedDriver)
}

func newFixedDriver(c *Canvas, hz int, update func(Input) bool, draw func()) (animtest.Driver[fixedSample], error) {
	if err := validateFixed(hz, update, draw); err != nil {
		return nil, err
	}
	if err := c.validateDisplay(); err != nil {
		return nil, err
	}
	d := &fixedDriver{}
	d.w = window{canvas: *c, next: update, fixed: &fixedAnimation{
		hz: int64(hz), draw: draw, now: func() time.Time { return d.now },
	}}
	return d, nil
}

func (d *fixedDriver) Reset(start time.Time) {
	f := d.w.fixed
	*f = fixedAnimation{hz: f.hz, draw: f.draw, now: f.now, last: start, started: true}
	d.w.input = inputState{sampled: true}
	d.w.stopped = false
}

func (d *fixedDriver) Frame(now time.Time, s fixedSample) bool {
	d.now = now
	raw := sample{x: s.MouseX, y: s.MouseY, pad: gamepadSample{
		connected: s.Connected, left: stick{s.LeftX, s.LeftY}, right: stick{s.RightX, s.RightY},
		leftTrigger: s.LeftTrigger, rightTrigger: s.RightTrigger,
	}}
	for _, k := range s.Keys {
		if k != keyEscape {
			raw.down |= keyBit(k)
		}
	}
	for _, b := range s.MouseButtons {
		raw.down |= mouseBit(b)
	}
	for _, b := range s.Buttons {
		raw.pad.down |= buttonBit(b)
	}
	return d.w.advance(!s.Unfocused, raw) == nil
}
