package graphics_test

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"math"
	"strings"
	"testing"

	graphics "github.com/cliffom/turbo-graphics"
)

func ExampleNewFromImage() {
	src := image.NewNRGBA(image.Rect(-2, 3, 0, 4))
	src.SetNRGBA(-2, 3, color.NRGBA{R: 255, A: 255})
	c, err := graphics.NewFromImage(src)
	if err != nil {
		panic(err)
	}
	c.Pixel(1, 0, graphics.Black)
	out := image.NewRGBA(image.Rectangle{Max: c.Size()})
	c.ReadPixels(out.Pix)
	fmt.Printf("%d\n", out.Pix)
	// Output: [255 0 0 255 0 0 0 255]
}

type genericImage struct{ image.Image }

func TestImportImages(t *testing.T) {
	bounds := image.Rect(-3, 7, -1, 8)
	pal := image.NewPaletted(bounds, color.Palette{color.Black, color.Transparent})
	pal.SetColorIndex(-2, 7, 1)
	gray := image.NewGray(bounds)
	gray.SetGray(-2, 7, color.Gray{Y: 39})
	deep := image.NewNRGBA64(bounds)
	deep.SetNRGBA64(-3, 7, color.NRGBA64{R: 0x12ff, G: 0x3480, B: 0x5600, A: 65535})
	for _, tc := range []struct {
		src  image.Image
		want []byte
	}{
		{pal, []byte{0, 0, 0, 255, 0, 0, 0, 0}},
		{gray, []byte{0, 0, 0, 255, 39, 39, 39, 255}},
		{deep, []byte{18, 52, 86, 255, 0, 0, 0, 0}},
	} {
		for _, src := range []image.Image{tc.src, genericImage{tc.src}} {
			c, err := graphics.NewFromImage(src)
			if err != nil {
				t.Fatal(err)
			}
			if c.Size() != image.Pt(2, 1) || !bytes.Equal(packed(c), tc.want) {
				t.Fatalf("%T: %v", src, packed(c))
			}
		}
	}
}

func TestImportOwnership(t *testing.T) {
	for _, parent := range []interface {
		image.Image
		Set(int, int, color.Color)
		SubImage(image.Rectangle) image.Image
	}{
		image.NewRGBA(image.Rect(-10, -10, 12, 10)), image.NewNRGBA(image.Rect(-10, -10, 12, 10)),
	} {
		src := parent.SubImage(image.Rect(-2, -4, 0, -2))
		parent.Set(-2, -4, color.Black)
		parent.Set(-1, -3, color.NRGBA{R: 128, G: 77, B: 23, A: 255})
		if p, ok := parent.(*image.NRGBA); ok {
			p.SetNRGBA(-2, -3, color.NRGBA{R: 254})
		}
		c, err := graphics.NewFromImage(src)
		if err != nil {
			t.Fatal(err)
		}
		parent.Set(-2, -4, color.White)
		want := []byte{0, 0, 0, 255, 0, 0, 0, 0, 0, 0, 0, 0, 128, 77, 23, 255}
		if !bytes.Equal(packed(c), want) {
			t.Fatalf("%T: %v", src, packed(c))
		}
		v := view(t, c, image.Rect(0, 1, 2, 2))
		child := view(t, v, image.Rect(1, 0, 2, 1))
		saved := packed(child)
		child.Pixel(0, 0, graphics.Blue)
		if !bytes.Equal(saved, want[12:]) || c.GetPixel(1, 1) != graphics.Blue || color.RGBAModel.Convert(src.At(-1, -3)) != (color.RGBA{128, 77, 23, 255}) {
			t.Fatal("aliased import or export")
		}
		saved[0] = 255
		if c.GetPixel(1, 1) != graphics.Blue {
			t.Fatal("export writes through")
		}
	}
}

type boundsOnly struct {
	image.Image
	rect image.Rectangle
}

func (b boundsOnly) Bounds() image.Rectangle { return b.rect }

func TestImportErrors(t *testing.T) {
	var typed *image.RGBA
	for _, src := range []image.Image{nil, typed, boundsOnly{},
		boundsOnly{rect: image.Rectangle{Min: image.Pt(math.MaxInt, 0), Max: image.Pt(math.MinInt, 1)}},
		boundsOnly{rect: image.Rect(math.MinInt, 0, math.MaxInt, 1)},
		boundsOnly{rect: image.Rect(0, 0, 1, graphics.MaxDimension+1)},
		boundsOnly{rect: image.Rect(0, 0, graphics.MaxDimension+1, 1)},
	} {
		if c, err := graphics.NewFromImage(src); c != nil || err == nil {
			t.Fatalf("accepted %T", src)
		}
	}
	for _, alpha := range []uint16{1, 32768, 65534} {
		for _, point := range []image.Point{{-4, 2}, {-1, 5}} {
			p := image.NewNRGBA64(image.Rect(-4, 2, 0, 6))
			p.SetNRGBA64(point.X, point.Y, color.NRGBA64{A: alpha})
			for _, src := range []image.Image{p, genericImage{p}} {
				c, err := graphics.NewFromImage(src)
				if c != nil || err == nil || !strings.Contains(err.Error(), point.String()) {
					t.Fatalf("alpha %d: %v", alpha, err)
				}
			}
		}
	}
	for _, w := range []int{1, graphics.MaxDimension} {
		if _, err := graphics.NewFromImage(image.NewRGBA(image.Rect(0, 0, w, 1))); err != nil {
			t.Fatal(err)
		}
	}
}

var importedCanvas *graphics.Canvas

func BenchmarkNewFromImage(b *testing.B) {
	for _, s := range []image.Point{{16, 16}, {320, 180}, {1024, 1024}} {
		bounds := image.Rectangle{Max: s}
		root := image.NewRGBA(bounds.Inset(-3))
		for i := range root.Pix {
			root.Pix[i] = 255
		}
		packed := image.NewRGBA(bounds)
		straight := image.NewNRGBA(bounds)
		for i := range packed.Pix {
			packed.Pix[i] = 255
			straight.Pix[i] = 255
		}
		for _, tc := range []struct {
			name string
			src  image.Image
		}{
			{"RGBA", packed}, {"Offset", root.SubImage(bounds.Add(image.Pt(-1, 2)))}, {"NRGBA", straight}, {"Generic", genericImage{packed}},
		} {
			b.Run(fmt.Sprintf("%dx%d/%s", s.X, s.Y, tc.name), func(b *testing.B) {
				b.SetBytes(int64(s.X * s.Y * 4))
				for b.Loop() {
					var err error
					importedCanvas, err = graphics.NewFromImage(tc.src)
					if err != nil {
						b.Fatal(err)
					}
				}
			})
		}
	}
}
