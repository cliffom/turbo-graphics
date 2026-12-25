package graphics

import (
	"fmt"
	"image"
	"reflect"
)

// NewFromImage copies src into an independent, editable canvas. The source
// bounds' minimum becomes (0, 0). Each side must be in [1, MaxDimension].
// Later changes to either picture leave the other unchanged.
//
// Fully transparent pixels become transparent black. Opaque pixels keep the
// high byte of each 16-bit RGB channel. NewFromImage returns nil and an error
// for a nil image (including a typed nil), invalid bounds or partial alpha.
// Pixel errors use source coordinates. The source must be a valid image.Image.
//
// To export, allocate an image.NewRGBA with zero origin and the canvas size,
// then call [Canvas.ReadPixels] with its Pix slice.
func NewFromImage(src image.Image) (*Canvas, error) {
	if nilImage(src) {
		return nil, fmt.Errorf("graphics: cannot import a nil image")
	}
	bounds := src.Bounds()
	w, h := bounds.Dx(), bounds.Dy()
	// Empty catches inverted bounds. A positive span that overflows int
	// wraps negative, so check each difference before allocating.
	if bounds.Empty() || w <= 0 || h <= 0 || w > MaxDimension || h > MaxDimension {
		return nil, fmt.Errorf("graphics: image sides must be 1 to %d, got bounds %v", MaxDimension, bounds)
	}
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	// Standard Go images provide a concrete color without boxing each pixel.
	direct, _ := src.(image.RGBA64Image)
	i := 0
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			var r, g, b, a uint32
			if direct != nil {
				r, g, b, a = direct.RGBA64At(x, y).RGBA()
			} else {
				r, g, b, a = src.At(x, y).RGBA()
			}
			switch a {
			case 0: // The destination is already transparent black.
			case 0xffff:
				p := dst.Pix[i : i+pixelBytes]
				p[0], p[1], p[2], p[3] = byte(r>>8), byte(g>>8), byte(b>>8), 255
			default:
				return nil, fmt.Errorf("graphics: partial alpha %d at %v, expected transparent or opaque", a, image.Pt(x, y))
			}
			i += pixelBytes
		}
	}
	return &Canvas{pixels: dst, state: &canvasState{dirty: true}}, nil
}

func nilImage(src image.Image) bool {
	v := reflect.ValueOf(src)
	switch v.Kind() {
	case reflect.Invalid:
		return true
	case reflect.Chan, reflect.Func, reflect.Map, reflect.Pointer, reflect.Slice:
		return v.IsNil()
	}
	return false
}
