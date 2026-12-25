package graphics

import (
	"image"
	"testing"
)

func TestImportDirty(t *testing.T) {
	c, err := NewFromImage(image.NewRGBA(image.Rect(0, 0, 9, 6)))
	if err != nil {
		t.Fatal(err)
	}
	if !c.state.dirty || c.view {
		t.Fatal("first upload needs a dirty root")
	}
	v, err := c.View(image.Rect(1, 1, 3, 3))
	if err != nil {
		t.Fatal(err)
	}
	c.state.dirty = false
	snap := v.Sprite()
	v.ReadPixels(make([]byte, 16))
	if c.state.dirty || len(snap.pixels) != 16 || cap(snap.pixels) > 32 {
		t.Fatal("capture dirtied root or retained excess pixels")
	}
	v.Pixel(0, 0, Black)
	if !c.state.dirty || snap.pixels[3] != 0 {
		t.Fatal("view write did not update root independently")
	}
}
