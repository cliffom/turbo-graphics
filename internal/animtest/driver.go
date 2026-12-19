// Package animtest connects graphicstest to the private graphics frame loop.
// The factory signature uses graphics types, so importing graphics here
// would create a cycle. Only the constructor crosses this boundary at
// initialization. All frame state belongs to the returned drivers.
package animtest

import "time"

// Sample describes held controls in the public graphics types.
type Sample[K, M, B any] struct {
	Unfocused                    bool
	Keys                         []K
	MouseX, MouseY               float64
	MouseButtons                 []M
	Connected                    bool
	Buttons                      []B
	LeftX, LeftY, RightX, RightY float64
	LeftTrigger, RightTrigger    float64
}

// Driver runs one animation.
type Driver[S any] interface {
	Frame(time.Time, S) bool
	Reset(time.Time)
}

type factory[C, I, S any] func(*C, int, func(I) bool, func()) (Driver[S], error)

var newFixed any

// Register binds the graphics implementation during package initialization.
func Register[C, I, S any](f factory[C, I, S]) {
	newFixed = f
}

// NewFixed resolves the same constructor for graphicstest.
func NewFixed[C, I, S any](c *C, hz int, update func(I) bool, draw func()) (Driver[S], error) {
	return newFixed.(factory[C, I, S])(c, hz, update, draw)
}
