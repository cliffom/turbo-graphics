package graphics

import (
	"bytes"
	"image"
	"math"
	"sync/atomic"
	"testing"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/cliffom/turbo-graphics/internal/animation"
)

// Count the actual synchronization calls without starting a graphics driver.
func TestAnimationUploads(t *testing.T) {
	c, err := New(12, 8)
	if err != nil {
		t.Fatal(err)
	}
	alias := *c
	s, err := NewSprite([]string{" *"}, map[rune]Color{'*': Black})
	if err != nil {
		t.Fatal(err)
	}
	var started atomic.Bool
	var draw func()
	callbacks := 0
	next := func(Input) bool {
		callbacks++
		if draw != nil {
			draw()
		}
		return true
	}
	err = (WindowOptions{}).show(c, animation.Loop{Update: wrapUpdate(next)}, &started, func(w *window) error {
		creates, uploads := 0, 0
		create := func(src image.Image) *ebiten.Image {
			creates++
			if src != c.pixels {
				t.Fatal("created texture from a different canvas")
			}
			return new(ebiten.Image)
		}
		upload := func(dst *ebiten.Image, pix []byte) {
			uploads++
			if dst != w.frame || len(pix) != len(c.pixels.Pix) || &pix[0] != &c.pixels.Pix[0] {
				t.Fatal("wrong texture or pixel buffer")
			}
		}
		present := func(wantCreates, wantUploads int) {
			t.Helper()
			w.syncFrame(create, upload)
			if creates != wantCreates || uploads != wantUploads {
				t.Fatalf("after %d callbacks got %d creations and %d uploads, want %d and %d",
					callbacks, creates, uploads, wantCreates, wantUploads)
			}
		}
		update := func(f func()) {
			t.Helper()
			draw = f
			if err := w.advance(time.Time{}, true, animation.Sample{}); err != nil {
				t.Fatal(err)
			}
		}

		present(1, 0)
		update(nil)
		present(1, 0)
		update(func() { c.Pixel(1, 1, White) })
		present(1, 1)
		update(nil)
		present(1, 1)
		update(func() {
			alias.Clear(Blue)
			alias.FillRectangle(0, 0, 3, 3, Red)
		})
		update(nil)
		if err := w.advance(time.Time{}, false, animation.Sample{}); err != nil {
			t.Fatal(err)
		}
		update(nil)
		present(1, 2)
		present(1, 2)

		lateCopy := *c
		update(func() { lateCopy.Pixel(0, 0, Yellow) })
		present(1, 3)
		w.frame = nil
		present(2, 3)
		present(2, 3)
		update(func() { alias.DrawSprite(11, 0, s, 2) }) // Only the space is visible.
		present(2, 3)
		update(func() { alias.DrawSprite(9, 0, s, 2) })
		present(2, 4)
		var blank *Sprite
		update(func() {
			alias.ClearTransparent()
			blank = c.Sprite()
		})
		present(2, 5)
		update(func() { c.DrawSprite(0, 0, alias.Sprite(), 1) })
		present(2, 5)
		update(func() { alias.DrawSprite(1, 1, blank, 2) })
		present(2, 5)
		art := artCanvas(t, 2, 1)
		art.ClearTransparent()
		art.Pixel(1, 0, Black)
		update(func() { alias.DrawCanvas(11, 0, art, 2) })
		present(2, 5)
		update(func() { alias.DrawCanvas(9, 0, art, 2) })
		present(2, 6)
		child := mustChild(t, mustChild(t, &alias, image.Rect(1, 1, 10, 7)), image.Rect(2, 1, 6, 5))
		copyChild := *child
		update(func() { copyChild.Pixel(0, 0, Yellow) })
		update(func() { child.Pixel(3, 3, Red) })
		present(2, 7)
		update(nil)
		present(2, 7)
		if c.GetPixel(3, 2) != Yellow || c.GetPixel(6, 5) != Red {
			t.Fatal("missing nested writes")
		}
		update(func() {
			copyChild.BoundaryFillWithStyle(1, 1, White, FillStyle{Pattern: FillVertical}, Blue)
			copyChild.FloodFill(3, 3, Yellow)
		})
		present(2, 8)
		update(nil)
		present(2, 8)
		if c.GetPixel(3, 2) != Blue || c.GetPixel(6, 5) != Yellow || c.state.dirty {
			t.Fatal("nested fill synchronization")
		}
		update(func() {
			copyChild.RectangleWithStyle(0, 0, 3, 3, LineStyle{Pattern: CustomLinePattern(0x80)}, White)
			child.CircleWithStyle(2, 2, 1, LineStyle{Width: 2}, Red)
		})
		present(2, 9)
		update(nil)
		present(2, 9)
		if c.GetPixel(3, 2) != White || c.GetPixel(5, 4) != Red || c.state.dirty {
			t.Fatal("nested stroke synchronization")
		}
		update(func() {
			copyChild.TextWithStyle(-3, -2, "!", TextStyle{}, LightGreen)
			child.TextWithStyle(0, 0, "A", TextStyle{Face: Arcade5x7(), Direction: TextVertical}, LightRed)
		})
		present(2, 10)
		update(nil)
		present(2, 10)
		if c.GetPixel(3, 2) != LightGreen || c.GetPixel(4, 2) != LightRed || c.state.dirty {
			t.Fatal("nested text synchronization")
		}
		if callbacks != 23 {
			t.Fatalf("got %d callbacks, want 23", callbacks)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// Exercise every public writer through a copy made before the first draw.
func TestCanvasWrites(t *testing.T) {
	face, err := NewBitmapFace(1, 2, 0, map[rune][]byte{'X': {0, 1}, 'Z': {0, 0}})
	if err != nil {
		t.Fatal(err)
	}
	style := TextStyle{Face: face, Scale: 3}
	s, err := NewSprite([]string{" *"}, map[rune]Color{'*': Black})
	if err != nil {
		t.Fatal(err)
	}
	blank, err := NewSprite([]string{" "}, nil)
	if err != nil {
		t.Fatal(err)
	}
	other, err := New(1, 1)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name  string
		draw  func(*Canvas)
		dirty bool
	}{
		{"clear", func(c *Canvas) { c.Clear(Blue) }, true},
		{"clear transparent", (*Canvas).ClearTransparent, true},
		{"read pixels", func(c *Canvas) { c.ReadPixels(make([]byte, 16*16*4)) }, false},
		{"snapshot", func(c *Canvas) { c.Sprite() }, false},
		{"new pen", func(c *Canvas) { c.Pen(Black) }, false},
		{"position", func(c *Canvas) { c.Pen(Black).Position() }, false},
		{"move", func(c *Canvas) { c.Pen(Black).MoveTo(1, 2) }, false},
		{"invalid move", func(c *Canvas) { c.Pen(Black).MoveTo(MaxCoordinate+1, 2) }, false},
		{"invalid stroke", func(c *Canvas) { c.Pen(Black).LineTo(1, MaxCoordinate+1) }, false},
		{"hidden stroke", func(c *Canvas) { p := c.Pen(Black); p.MoveTo(-2, 1); p.LineTo(-1, 2) }, false},
		{"same ink", func(c *Canvas) { c.Pen(Black).LineTo(1, 2) }, true},
		{"relative move", func(c *Canvas) { c.Pen(Black).MoveBy(1, 2) }, false},
		{"invalid relative move", func(c *Canvas) { c.Pen(Black).MoveBy(1, MaxCoordinate+1) }, false},
		{"invalid relative stroke", func(c *Canvas) { c.Pen(Black).LineBy(MaxCoordinate+1, 1) }, false},
		{"hidden relative stroke", func(c *Canvas) { p := c.Pen(Black); p.MoveBy(-2, 1); p.LineBy(1, 1) }, false},
		{"relative same ink", func(c *Canvas) { c.Pen(Black).LineBy(0, 0) }, true},
		{"change ink", func(c *Canvas) { c.Pen(Black).SetInk(White) }, false},
		{"stroke after ink change", func(c *Canvas) { p := c.Pen(White); p.SetInk(Black); p.LineTo(2, 1) }, true},
		{"pixel", func(c *Canvas) { c.Pixel(0, 0, Black) }, true},
		{"Polyline", func(c *Canvas) { c.Polyline([]image.Point{{1, 1}, {6, 2}, {3, 4}}, Black) }, true},
		{"invalid Polyline", func(c *Canvas) { c.Polyline([]image.Point{{1, 1}, {6, 2}, {MaxCoordinate + 1, 4}}, Black) }, false},
		{"clipped Polyline", func(c *Canvas) { c.Polyline([]image.Point{{-2, 1}, {-3, 4}, {-5, 0}}, Black) }, false},
		{"Polygon", func(c *Canvas) { c.Polygon([]image.Point{{1, 1}, {6, 2}, {3, 4}}, Black) }, true},
		{"invalid Polygon", func(c *Canvas) { c.Polygon([]image.Point{{1, 1}, {6, 2}, {MaxCoordinate + 1, 4}}, Black) }, false},
		{"clipped Polygon", func(c *Canvas) { c.Polygon([]image.Point{{-2, 1}, {-3, 4}, {-5, 0}}, Black) }, false},
		{"FillPolygon", func(c *Canvas) { c.FillPolygon([]image.Point{{1, 1}, {6, 2}, {3, 4}}, Black) }, true},
		{"invalid FillPolygon", func(c *Canvas) { c.FillPolygon([]image.Point{{1, 1}, {6, 2}, {MaxCoordinate + 1, 4}}, Black) }, false},
		{"clipped FillPolygon", func(c *Canvas) { c.FillPolygon([]image.Point{{-2, 1}, {-3, 4}, {-5, 0}}, Black) }, false},
		{"Arc", func(c *Canvas) { c.Arc(4, 4, 3, 0, 90, Black) }, true},
		{"invalid Arc", func(c *Canvas) { c.Arc(4, 4, -1, 0, 90, Black) }, false},
		{"clipped Arc", func(c *Canvas) { c.Arc(-8, 4, 3, 0, 90, Black) }, false},
		{"EllipticalArc", func(c *Canvas) { c.EllipticalArc(4, 4, 3, 2, 0, 90, Black) }, true},
		{"invalid EllipticalArc", func(c *Canvas) { c.EllipticalArc(4, 4, 3, -2, 0, 90, Black) }, false},
		{"clipped EllipticalArc", func(c *Canvas) { c.EllipticalArc(-8, 4, 3, 2, 0, 90, Black) }, false},
		{"PieSlice", func(c *Canvas) { c.PieSlice(4, 4, 3, 0, 90, Black) }, true},
		{"invalid PieSlice", func(c *Canvas) { c.PieSlice(4, 4, -1, 0, 90, Black) }, false},
		{"clipped PieSlice", func(c *Canvas) { c.PieSlice(-8, 4, 3, 0, 90, Black) }, false},
		{"Sector", func(c *Canvas) { c.Sector(4, 4, 3, 2, 0, 90, Black) }, true},
		{"invalid Sector", func(c *Canvas) { c.Sector(4, 4, 3, -2, 0, 90, Black) }, false},
		{"clipped Sector", func(c *Canvas) { c.Sector(-8, 4, 3, 2, 0, 90, Black) }, false},
		{"RoundRectangle", func(c *Canvas) { c.RoundRectangle(1, 1, 10, 8, 2, Black) }, true},
		{"invalid RoundRectangle", func(c *Canvas) { c.RoundRectangle(1, 1, 10, 8, -1, Black) }, false},
		{"clipped RoundRectangle", func(c *Canvas) { c.RoundRectangle(-9, -9, -2, -2, 2, Black) }, false},
		{"FillRoundRectangle", func(c *Canvas) { c.FillRoundRectangle(1, 1, 10, 8, 2, Black) }, true},
		{"invalid FillRoundRectangle", func(c *Canvas) { c.FillRoundRectangle(1, 1, 10, 8, -1, Black) }, false},
		{"clipped FillRoundRectangle", func(c *Canvas) { c.FillRoundRectangle(-9, -9, -2, -2, 2, Black) }, false},
		{"styled bend", func(c *Canvas) {
			c.PolylineWithStyle([]image.Point{{0, 0}, {3, 0}, {3, 4}}, LineStyle{Pattern: LineDashed}, Black)
		}, true},
		{"path gap", func(c *Canvas) {
			c.PolylineWithStyle([]image.Point{{-4, 0}, {0, 0}, {0, 0}, {0, 3}}, LineStyle{Pattern: LineDashed}, Black)
		}, false},
		{"hidden styled path", func(c *Canvas) { c.PolylineWithStyle([]image.Point{{-4, 0}, {-2, 2}}, LineStyle{Width: 3}, Black) }, false},
		{"invalid styled path", func(c *Canvas) {
			c.PolylineWithStyle([]image.Point{{0, 0}, {3, 0}, {MaxCoordinate + 1, 1}}, LineStyle{Width: 3}, Black)
		}, false},
		{"dot", func(c *Canvas) { c.LineWithStyle(-1, 0, 4, 0, LineStyle{Pattern: LineDotted}, Black) }, true},
		{"dash gap", func(c *Canvas) { c.LineWithStyle(-4, 0, 3, 0, LineStyle{Pattern: LineDashed}, Black) }, false},
		{"unknown pattern", func(c *Canvas) { c.LineWithStyle(0, 0, 3, 0, LineStyle{Pattern: 255}, Black) }, false},
		{"wide line", func(c *Canvas) { c.LineWithStyle(0, -1, 5, -1, LineStyle{Width: 3}, Black) }, true},
		{"invalid width", func(c *Canvas) { c.LineWithStyle(0, 0, 5, 0, LineStyle{Width: -1}, Black) }, false},
		{"clipped wide line", func(c *Canvas) { c.LineWithStyle(0, -2, 5, -2, LineStyle{Width: 3}, Black) }, false},
		{"line", func(c *Canvas) { c.Line(-2, 1, 12, 5, White) }, true},
		{"rectangle", func(c *Canvas) { c.Rectangle(6, 8, 1, 0, White) }, true},
		{"FillRectangle same color", func(c *Canvas) { c.FillRectangleWithStyle(4, 1, 4, 6, FillStyle{Pattern: FillVertical}, Black) }, true},
		{"FillRectangle gap", func(c *Canvas) { c.FillRectangleWithStyle(5, 1, 5, 6, FillStyle{Pattern: FillVertical}, Black) }, false},
		{"FillRectangle clipped", func(c *Canvas) { c.FillRectangleWithStyle(-12, 1, -12, 6, FillStyle{Pattern: FillVertical}, Black) }, false},
		{"FillRectangle blank", func(c *Canvas) { c.FillRectangleWithStyle(4, 1, 4, 6, FillStyle{Pattern: FillCustom}, Black) }, false},
		{"FillRectangle unknown", func(c *Canvas) { c.FillRectangleWithStyle(4, 1, 4, 6, FillStyle{Pattern: 255}, Black) }, false},
		{"FillCircle same color", func(c *Canvas) { c.FillCircleWithStyle(4, 4, 0, FillStyle{Pattern: FillVertical}, Black) }, true},
		{"FillCircle gap", func(c *Canvas) { c.FillCircleWithStyle(5, 4, 0, FillStyle{Pattern: FillVertical}, Black) }, false},
		{"FillCircle clipped", func(c *Canvas) { c.FillCircleWithStyle(-12, 4, 0, FillStyle{Pattern: FillVertical}, Black) }, false},
		{"FillCircle blank", func(c *Canvas) { c.FillCircleWithStyle(4, 4, 0, FillStyle{Pattern: FillCustom}, Black) }, false},
		{"FillCircle unknown", func(c *Canvas) { c.FillCircleWithStyle(4, 4, 0, FillStyle{Pattern: 255}, Black) }, false},
		{"FillCircle invalid", func(c *Canvas) { c.FillCircleWithStyle(4, 4, -1, FillStyle{Pattern: FillVertical}, Black) }, false},
		{"FillEllipse same color", func(c *Canvas) { c.FillEllipseWithStyle(4, 4, 0, 2, FillStyle{Pattern: FillVertical}, Black) }, true},
		{"FillEllipse gap", func(c *Canvas) { c.FillEllipseWithStyle(5, 4, 0, 2, FillStyle{Pattern: FillVertical}, Black) }, false},
		{"FillEllipse clipped", func(c *Canvas) { c.FillEllipseWithStyle(-12, 4, 0, 2, FillStyle{Pattern: FillVertical}, Black) }, false},
		{"FillEllipse blank", func(c *Canvas) { c.FillEllipseWithStyle(4, 4, 0, 2, FillStyle{Pattern: FillCustom}, Black) }, false},
		{"FillEllipse unknown", func(c *Canvas) { c.FillEllipseWithStyle(4, 4, 0, 2, FillStyle{Pattern: 255}, Black) }, false},
		{"FillEllipse invalid", func(c *Canvas) { c.FillEllipseWithStyle(4, 4, 2, -1, FillStyle{Pattern: FillVertical}, Black) }, false},
		{"FillRoundRectangle same color", func(c *Canvas) {
			c.FillRoundRectangleWithStyle(4, 1, 4+1, 5, 1, FillStyle{Pattern: FillVertical}, Black)
		}, true},
		{"FillRoundRectangle gap", func(c *Canvas) {
			c.FillRoundRectangleWithStyle(5, 1, 5+1, 5, 1, FillStyle{Pattern: FillVertical}, Black)
		}, false},
		{"FillRoundRectangle clipped", func(c *Canvas) {
			c.FillRoundRectangleWithStyle(-12, 1, -12+1, 5, 1, FillStyle{Pattern: FillVertical}, Black)
		}, false},
		{"FillRoundRectangle blank", func(c *Canvas) { c.FillRoundRectangleWithStyle(4, 1, 4+1, 5, 1, FillStyle{Pattern: FillCustom}, Black) }, false},
		{"FillRoundRectangle unknown", func(c *Canvas) { c.FillRoundRectangleWithStyle(4, 1, 4+1, 5, 1, FillStyle{Pattern: 255}, Black) }, false},
		{"FillRoundRectangle invalid", func(c *Canvas) {
			c.FillRoundRectangleWithStyle(4, 1, 8, 5, -1, FillStyle{Pattern: FillVertical}, Black)
		}, false},
		{"FillPolygon same color", func(c *Canvas) {
			c.FillPolygonWithStyle([]image.Point{{4, 1}, {4, 3}, {4, 6}}, FillStyle{Pattern: FillVertical}, Black)
		}, true},
		{"FillPolygon gap", func(c *Canvas) {
			c.FillPolygonWithStyle([]image.Point{{5, 1}, {5, 3}, {5, 6}}, FillStyle{Pattern: FillVertical}, Black)
		}, false},
		{"FillPolygon clipped", func(c *Canvas) {
			c.FillPolygonWithStyle([]image.Point{{-12, 1}, {-12, 3}, {-12, 6}}, FillStyle{Pattern: FillVertical}, Black)
		}, false},
		{"FillPolygon blank", func(c *Canvas) {
			c.FillPolygonWithStyle([]image.Point{{4, 1}, {4, 3}, {4, 6}}, FillStyle{Pattern: FillCustom}, Black)
		}, false},
		{"FillPolygon unknown", func(c *Canvas) {
			c.FillPolygonWithStyle([]image.Point{{4, 1}, {4, 3}, {4, 6}}, FillStyle{Pattern: 255}, Black)
		}, false},
		{"FillPolygon invalid", func(c *Canvas) {
			c.FillPolygonWithStyle([]image.Point{{4, 1}, {4, 3}, {4, 6}, {MaxCoordinate + 1, 4}}, FillStyle{Pattern: FillVertical}, Black)
		}, false},
		{"PieSlice same color", func(c *Canvas) { c.PieSliceWithStyle(4, 4, 1, 0, 90, FillStyle{Pattern: FillVertical}, Black) }, true},
		{"PieSlice gap", func(c *Canvas) { c.PieSliceWithStyle(5, 4, 1, 0, 90, FillStyle{Pattern: FillVertical}, Black) }, false},
		{"PieSlice clipped", func(c *Canvas) { c.PieSliceWithStyle(-12, 4, 1, 0, 90, FillStyle{Pattern: FillVertical}, Black) }, false},
		{"PieSlice blank", func(c *Canvas) { c.PieSliceWithStyle(4, 4, 1, 0, 90, FillStyle{Pattern: FillCustom}, Black) }, false},
		{"PieSlice unknown", func(c *Canvas) { c.PieSliceWithStyle(4, 4, 1, 0, 90, FillStyle{Pattern: 255}, Black) }, false},
		{"PieSlice invalid", func(c *Canvas) { c.PieSliceWithStyle(4, 4, -1, 0, 90, FillStyle{Pattern: FillVertical}, Black) }, false},
		{"Sector same color", func(c *Canvas) { c.SectorWithStyle(4, 4, 1, 2, 0, 90, FillStyle{Pattern: FillVertical}, Black) }, true},
		{"Sector gap", func(c *Canvas) { c.SectorWithStyle(5, 4, 1, 2, 0, 90, FillStyle{Pattern: FillVertical}, Black) }, false},
		{"Sector clipped", func(c *Canvas) { c.SectorWithStyle(-12, 4, 1, 2, 0, 90, FillStyle{Pattern: FillVertical}, Black) }, false},
		{"Sector blank", func(c *Canvas) { c.SectorWithStyle(4, 4, 1, 2, 0, 90, FillStyle{Pattern: FillCustom}, Black) }, false},
		{"Sector unknown", func(c *Canvas) { c.SectorWithStyle(4, 4, 1, 2, 0, 90, FillStyle{Pattern: 255}, Black) }, false},
		{"Sector invalid", func(c *Canvas) { c.SectorWithStyle(4, 4, 1, -1, 0, 90, FillStyle{Pattern: FillVertical}, Black) }, false},
		{"empty sweep", func(c *Canvas) { c.SectorWithStyle(4, 4, 4, 2, 90, 90, FillStyle{Pattern: FillHatch}, Black) }, false},
		{"fill rectangle", func(c *Canvas) { c.FillRectangle(7, 7, -1, -1, White) }, true},
		{"circle", func(c *Canvas) { c.Circle(4, 4, 3, White) }, true},
		{"fill circle", func(c *Canvas) { c.FillCircle(4, 4, 0, White) }, true},
		{"ellipse", func(c *Canvas) { c.Ellipse(4, 4, 2, 4, White) }, true},
		{"fill ellipse", func(c *Canvas) { c.FillEllipse(4, 4, 3, 2, White) }, true},
		{"flood fill", func(c *Canvas) { c.FloodFill(0, 0, White) }, true},
		{"text", func(c *Canvas) { c.Text(-2, 0, "Go", White) }, true},
		{"legacy space", func(c *Canvas) { c.Text(0, 0, " ", White) }, true},
		{"styled same color", func(c *Canvas) { c.TextWithStyle(0, 0, "!", TextStyle{}, Black) }, true},
		{"styled blank glyph", func(c *Canvas) { c.TextWithStyle(13, 10, "Z", style, White) }, false},
		{"styled last pixel", func(c *Canvas) { c.TextWithStyle(13, 10, "X", style, Black) }, true},
		{"styled spaces", func(c *Canvas) { c.TextWithStyle(0, 0, "  ", TextStyle{}, White) }, false},
		{"styled gap", func(c *Canvas) { c.TextWithStyle(-5, 0, "A ", TextStyle{Face: Arcade5x7()}, White) }, false},
		{"styled empty", func(c *Canvas) { c.TextWithStyle(0, 0, "", TextStyle{}, White) }, false},
		{"styled invalid", func(c *Canvas) { c.TextWithStyle(0, 0, "!", TextStyle{Direction: 3}, White) }, false},
		{"styled clipped ink", func(c *Canvas) { c.TextWithStyle(-4, 0, "!", TextStyle{}, White) }, false},
		{"scaled same color", func(c *Canvas) { c.TextScaled(0, 0, "!", 2, Black) }, true},
		{"scaled spaces", func(c *Canvas) { c.TextScaled(0, 0, "  ", 1, White) }, false},
		{"scaled clipped ink", func(c *Canvas) { c.TextScaled(-8, 0, "!", 2, White) }, false},
		{"scaled empty", func(c *Canvas) { c.TextScaled(0, 0, "", 1, White) }, false},
		{"scaled invalid", func(c *Canvas) { c.TextScaled(0, 0, "!", 0, White) }, false},
		{"scaled overflow", func(c *Canvas) { const s = math.MaxInt / 13; c.TextScaled(-3*s, -2*s, "!!", s, White) }, false},
		{"opaque black sprite", func(c *Canvas) { c.DrawSprite(0, 0, s, 1) }, true},
		{"transparent sprite", func(c *Canvas) { c.DrawSprite(0, 0, blank, 1) }, false},
		{"scaled black sprite", func(c *Canvas) { c.DrawSprite(8, 12, s, 4) }, true},
		{"scaled transparent sprite", func(c *Canvas) { c.DrawSprite(1, 1, blank, 2) }, false},
		{"clipped ink", func(c *Canvas) { c.DrawSprite(15, 0, s, 2) }, false},
		{"offscreen sprite", func(c *Canvas) { c.DrawSprite(math.MinInt, 0, s, 1) }, false},
		{"far sprite", func(c *Canvas) { c.DrawSprite(0, math.MaxInt, s, math.MaxInt) }, false},
		{"nil sprite", func(c *Canvas) { c.DrawSprite(0, 0, nil, 1) }, false},
		{"empty sprite", func(c *Canvas) { c.DrawSprite(0, 0, &Sprite{}, 1) }, false},
		{"zero scale", func(c *Canvas) { c.DrawSprite(0, 0, s, 0) }, false},
		{"negative scale", func(c *Canvas) { c.DrawSprite(0, 0, s, -1) }, false},
		{"read", func(c *Canvas) { c.GetPixel(0, 0) }, false},
		{"independent canvas", func(*Canvas) { other.Clear(White) }, false},
		{"clipped pixel", func(c *Canvas) { c.Pixel(-1, 0, White) }, false},
		{"clipped line", func(c *Canvas) { c.Line(0, -1, 10, -1, White) }, false},
		{"clipped rectangle", func(c *Canvas) { c.FillRectangle(-5, 0, -1, 2, White) }, false},
		{"invalid radius", func(c *Canvas) { c.Circle(4, 4, -1, White) }, false},
		{"outside seed", func(c *Canvas) { c.FloodFill(16, 0, White) }, false},
		{"same fill", func(c *Canvas) { c.FloodFill(0, 0, Black) }, false},
		{"empty text", func(c *Canvas) { c.Text(0, 0, "", White) }, false},
		{"clipped text", func(c *Canvas) { c.Text(-20, 0, "Go", White) }, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, nested := range []bool{false, true} {
				root := artCanvas(t, 16, 16)
				c := root
				if nested {
					root = artCanvas(t, 23, 21)
					c = mustChild(t, mustChild(t, root, image.Rect(1, 1, 22, 20)), image.Rect(2, 1, 18, 17))
				}
				alias := *c
				for _, pending := range []bool{false, true} {
					if pending {
						c.Pixel(0, 0, White)
					} else {
						root.state.dirty = false
					}
					tc.draw(&alias)
					if root.state.dirty != (pending || tc.dirty) {
						t.Fatalf("nested=%t pending=%t dirty=%t, write=%t", nested, pending, root.state.dirty, tc.dirty)
					}
				}
			}
		})
	}
}

func TestPixelAndSyncAllocations(t *testing.T) {
	c, err := New(2, 2)
	if err != nil {
		t.Fatal(err)
	}
	w := window{canvas: *c, frame: new(ebiten.Image)}
	upload := func(*ebiten.Image, []byte) {}
	allocs := testing.AllocsPerRun(1000, func() {
		c.Pixel(1, 1, White)
		c.Pixel(1, 0, Blue)
		w.syncFrame(nil, upload)
		w.syncFrame(nil, upload)
	})
	if allocs != 0 {
		t.Fatalf("pixel writes and synchronization allocated %v objects, want zero", allocs)
	}
}

func mustChild(t *testing.T, root *Canvas, r image.Rectangle) *Canvas {
	t.Helper()
	c, err := root.View(r)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestViewBackingWrites(t *testing.T) {
	root := artCanvas(t, 15, 8)
	for y := range 8 {
		for x := range 15 {
			root.Pixel(x, y, RGB(byte(x), byte(y), 17))
		}
	}
	a := mustChild(t, root, image.Rect(1, 1, 7, 6))
	alias := *a
	overlap := mustChild(t, root, image.Rect(4, 2, 9, 6))
	separate := mustChild(t, root, image.Rect(8, 1, 14, 6))
	child := mustChild(t, a, image.Rect(1, 1, 4, 4))
	handles := []*Canvas{root, a, &alias, overlap, separate, child}
	before := bytes.Clone(root.pixels.Pix)
	for _, pending := range []bool{false, true} {
		root.state.dirty = pending
		mustChild(t, child, image.Rect(0, 0, 1, 1))
		if root.state.dirty != pending {
			t.Fatal("view creation changed pending state")
		}
		if _, err := child.View(image.Rect(0, 0, 4, 4)); err == nil || root.state.dirty != pending {
			t.Fatal("invalid view accepted or changed pending state")
		}
		for i, dst := range handles {
			for j, src := range handles {
				dst.DrawCanvas(1, 0, src, 2)
				if root.state.dirty != pending || !bytes.Equal(before, root.pixels.Pix) {
					t.Fatalf("alias %d to %d changed root", j, i)
				}
			}
		}
		other := artCanvas(t, 10, 8)
		other.DrawCanvas(0, 0, child, 2)
		if root.state.dirty != pending || !bytes.Equal(before, root.pixels.Pix) {
			t.Fatal("unrelated draw changed source")
		}
	}
}

func TestRegionWrites(t *testing.T) {
	root := artCanvas(t, 12, 8)
	child := *mustChild(t, mustChild(t, root, image.Rect(1, 1, 10, 7)), image.Rect(2, 1, 6, 5))
	stripes := FillStyle{Pattern: FillHorizontal}
	for _, pending := range []bool{false, true} {
		child.Clear(Blue)
		child.Pixel(1, 1, Red)
		root.state.dirty = pending
		before := bytes.Clone(root.pixels.Pix)
		child.BoundaryFill(-1, 0, White, Yellow)
		child.BoundaryFill(0, 0, Blue, Yellow)
		child.BoundaryFillWithStyle(0, 0, Blue, stripes, Yellow)
		child.FloodFillWithStyle(0, 0, stripes, Blue)
		child.FloodFillWithStyle(1, 1, stripes, Yellow)
		child.BoundaryFillWithStyle(1, 1, Blue, stripes, Yellow)
		for _, style := range []FillStyle{{Pattern: 255}, {Pattern: FillCustom}} {
			child.FloodFillWithStyle(0, 0, style, Yellow)
			child.BoundaryFillWithStyle(0, 0, White, style, Yellow)
		}
		if root.state.dirty != pending || !bytes.Equal(before, root.pixels.Pix) {
			t.Fatal("visit without write changed root")
		}
		for _, s := range []FillStyle{{}, stripes, {Pattern: FillCustom, Rows: [8]byte{255, 255, 255, 255, 255, 255, 255, 255}}} {
			root.state.dirty = pending
			child.BoundaryFillWithStyle(0, 0, Red, s, Blue)
			if !root.state.dirty {
				t.Fatal("same-ink boundary write was lost")
			}
			root.state.dirty = pending
			child.FloodFillWithStyle(0, 0, s, Blue)
			if root.state.dirty != pending {
				t.Fatal("same-ink flood changed pending state")
			}
		}
		root.state.dirty = pending
		child.BoundaryFill(0, 0, Red, Blue)
		if !root.state.dirty {
			t.Fatal("same-ink plain write was lost")
		}
	}
}

func TestStrokeWrites(t *testing.T) {
	for name, draw := range map[string]func(*Canvas, int, LineStyle){
		"line": func(c *Canvas, x int, s LineStyle) { c.LineWithStyle(x, 0, x, 0, s, Black) },
		"path": func(c *Canvas, x int, s LineStyle) { c.PolylineWithStyle([]image.Point{{x, 0}, {x, 0}}, s, Black) },
		"pen":  func(c *Canvas, x int, s LineStyle) { p := c.Pen(Black); p.MoveTo(x, 0); p.SetStyle(s); p.LineBy(0, 0) },
		"polygon": func(c *Canvas, x int, s LineStyle) {
			c.PolygonWithStyle([]image.Point{{x, 0}, {x, 0}, {x, 0}}, s, Black)
		},
		"box":      func(c *Canvas, x int, s LineStyle) { c.RectangleWithStyle(x, 0, x, 0, s, Black) },
		"rounded":  func(c *Canvas, x int, s LineStyle) { c.RoundRectangleWithStyle(x, 0, x, 0, 0, s, Black) },
		"circle":   func(c *Canvas, x int, s LineStyle) { c.CircleWithStyle(x, 0, 0, s, Black) },
		"ellipse":  func(c *Canvas, x int, s LineStyle) { c.EllipseWithStyle(x, 0, 0, 0, s, Black) },
		"arc":      func(c *Canvas, x int, s LineStyle) { c.ArcWithStyle(x, 0, 0, 0, 90, s, Black) },
		"oval arc": func(c *Canvas, x int, s LineStyle) { c.EllipticalArcWithStyle(x, 0, 0, 0, 0, 90, s, Black) },
	} {
		t.Run(name, func(t *testing.T) {
			root := artCanvas(t, 27, 24)
			child := mustChild(t, mustChild(t, root, image.Rect(1, 1, 26, 23)), image.Rect(2, 4, 19, 17))
			for _, pending := range []bool{false, true} {
				for _, tc := range []struct {
					x     int
					s     LineStyle
					write bool
				}{
					{0, LineStyle{Pattern: CustomLinePattern(255)}, true},
					{-10, LineStyle{Width: 3}, false},
					{0, LineStyle{Pattern: CustomLinePattern(0)}, false},
					{0, LineStyle{Pattern: CustomLinePattern(1)}, false},
					{0, LineStyle{Pattern: 512}, name == "pen"}, // Invalid setter retains solid.
				} {
					root.state.dirty = pending
					draw(child, tc.x, tc.s)
					if root.state.dirty != (pending || tc.write) {
						t.Fatalf("pending=%t case=%+v", pending, tc)
					}
				}
				root.state.dirty = pending
				p := child.Pen(White)
				p.SetStyle(LineStyle{Pattern: CustomLinePattern(0x01)})
				p.SetInk(Black)
				p.MoveBy(0, 0)
				p.LineTo(6, 0)
				child.PolygonWithStyle([]image.Point{{0, 0}, {1, 0}, {math.MaxInt, 1}}, LineStyle{}, Black)
				child.CircleWithStyle(0, 0, -1, LineStyle{}, Black)
				if root.state.dirty != pending || p.Position() != image.Pt(6, 0) {
					t.Fatal("gap or invalid geometry")
				}
				p.LineBy(1, 0)
				if !root.state.dirty {
					t.Fatal("lost phase")
				}
			}
		})
	}
}

func TestVerticalGlyphWrites(t *testing.T) {
	face, err := NewBitmapFace(2, 2, 1, map[rune][]byte{'X': {2, 1}, 'Z': {0, 0}})
	if err != nil {
		t.Fatal(err)
	}
	for _, scale := range []int{3, 4} {
		style := TextStyle{Face: face, Scale: scale, Direction: TextVertical}
		root := artCanvas(t, 8*scale, 8*scale)
		root.ClearTransparent()
		outer, err := root.View(image.Rect(1, 1, 7*scale, 7*scale))
		if err != nil {
			t.Fatal(err)
		}
		panel, err := outer.View(image.Rect(2, 2, 2+2*scale, 2+5*scale))
		if err != nil {
			t.Fatal(err)
		}
		root.state.dirty = false
		panel.TextWithStyle(0, 0, "ZZ", style, Black)
		panel.TextWithStyle(-scale, 4*scale, "X", style, Black)
		if root.state.dirty {
			t.Fatal("blank glyph dirtied parent")
		}
		want := artCanvas(t, 8*scale, 8*scale)
		want.ClearTransparent()
		for _, offset := range []int{0, scale} {
			for y := range scale {
				for x := range scale {
					want.Pixel(3+offset+x, 3+3*scale+offset+y, Black)
				}
			}
		}
		for range 2 {
			root.state.dirty = false
			panel.TextWithStyle(0, 0, "ZX", style, Black)
			if !root.state.dirty || !bytes.Equal(root.pixels.Pix, want.pixels.Pix) {
				t.Fatalf("incorrect vertical glyph or dirty flag at scale %d", scale)
			}
		}
	}
}
