package graphics_test

import (
	"fmt"
	"image"
	"testing"

	graphics "github.com/cliffom/turbo-graphics"
)

func TestRegionViews(t *testing.T) {
	for _, r := range []image.Rectangle{image.Rect(3, 5, 12, 14), image.Rect(2, 3, 3, 15), image.Rect(4, 3, 13, 4), image.Rect(10, 12, 17, 18)} {
		for _, nested := range []bool{false, true} {
			for _, gap := range []image.Point{{-1, -1}, {1, 4}, {7, 4}, {4, 1}, {4, 7}} {
				for _, boundary := range []bool{false, true} {
					for _, styled := range []bool{false, true} {
						name := fmt.Sprintf("%v/nested=%v/gap=%v/boundary=%v/styled=%v", r, nested, gap, boundary, styled)
						t.Run(name, func(t *testing.T) { checkRegionView(t, r, nested, gap, boundary, styled) })
					}
				}
			}
		}
	}
}

func checkRegionView(t *testing.T, r image.Rectangle, nested bool, gap image.Point, boundary, styled bool) {
	sparse := graphics.FillStyle{Pattern: graphics.FillCustom, Rows: [8]byte{0x80, 0x01}}
	root := guarded(t, 17, 18)
	if gap.X < 0 {
		root.Clear(graphics.Blue)
	}
	var panel *graphics.Canvas
	if nested && r.Max == root.Size() {
		outer := view(t, root, image.Rect(2, 2, 17, 18))
		panel = view(t, outer, r.Sub(image.Pt(2, 2)))
	} else {
		panel = panelAt(t, root, r, nested)
	}
	sibling := view(t, root, r)
	control := canvas(t, r.Dx(), r.Dy())
	for _, c := range []*graphics.Canvas{panel, control} {
		c.Clear(graphics.Blue)
		if gap.X >= 0 {
			if boundary {
				c.ClearTransparent()
			} else {
				c.Clear(graphics.Black)
			}
			c.Rectangle(1, 1, 7, 7, graphics.White)
			c.Pixel(gap.X, gap.Y, graphics.Black)
		}
	}
	parent := packed(root)
	p := r.Size().Div(2)
	var wall byte
	if boundary {
		wall = 'W'
	}
	mask := []string{"#"}
	if styled {
		mask = []string{"#.......", ".......#", ".", ".", ".", ".", ".", "."}
	}
	want := regionWant(control, p, wall, mask)
	alias := *panel
	for _, c := range []*graphics.Canvas{control, &alias} {
		switch {
		case boundary && styled:
			c.BoundaryFillWithStyle(p.X, p.Y, graphics.White, sparse, graphics.Yellow)
		case boundary:
			c.BoundaryFill(p.X, p.Y, graphics.White, graphics.Yellow)
		case styled:
			c.FloodFillWithStyle(p.X, p.Y, sparse, graphics.Yellow)
		default:
			c.FloodFill(p.X, p.Y, graphics.Yellow)
		}
		checkRegion(t, c, want)
	}
	checkRegion(t, sibling, want)
	checkPanel(t, root, control, r.Min, parent)
}

func TestRegionLarge(t *testing.T) {
	const size = 1024
	for _, winding := range []bool{false, true} {
		for _, boundary := range []bool{false, true} {
			c := canvas(t, size, size)
			c.Clear(graphics.Blue)
			if winding {
				snake(c)
				if boundary {
					for y := 1; y < size; y += 2 {
						x := 0
						if y%4 == 1 {
							x = size - 1
						}
						c.Pixel(x, y, graphics.Yellow)
					}
				}
			}
			want := packed(c)
			// Reach the next marked row across four full turns of the snake.
			style := graphics.FillStyle{Pattern: graphics.FillCustom, Rows: [8]byte{0x80}}
			for y := 0; y < size; y += 8 {
				for x := 0; x < size; x += 8 {
					v := regionColors['Y']
					copy(want[4*(y*size+x):], v[:])
				}
			}
			if boundary {
				c.BoundaryFillWithStyle(0, 0, graphics.White, style, graphics.Yellow)
			} else {
				c.FloodFillWithStyle(0, 0, style, graphics.Yellow)
			}
			checkRegion(t, c, want)
		}
	}
}
