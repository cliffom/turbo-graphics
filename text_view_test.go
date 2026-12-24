package graphics_test

import (
	"fmt"
	"image"
	"testing"

	graphics "github.com/cliffom/turbo-graphics"
)

func TestTextWithStyleViews(t *testing.T) {
	bounds := image.Rect(3, 5, 20, 18)
	for _, tc := range []struct {
		face       graphics.BitmapFace
		width, gap int
		rows       []byte
	}{
		{graphics.Arcade5x7(), 5, 1, []byte{14, 25, 25, 31, 25, 25, 25}},
		{bitmap(t, 5, 7, 3, gotrisRows), 5, 3, gotrisRows['A']},
	} {
		for _, vertical := range []bool{false, true} {
			for _, s := range []int{1, 2} {
				style := graphics.TextStyle{Face: tc.face, Scale: s, Align: graphics.TextCenter, VAlign: graphics.TextBottom}
				dx, dy := (tc.width+tc.gap)*s, 0
				if vertical {
					style.Direction = graphics.TextVertical
					style.Align, style.VAlign = graphics.TextRight, graphics.TextMiddle
					dx, dy = 0, (7+tc.gap)*s
				}
				w, h := tc.width*s+dx, 7*s+dy
				for _, p := range []image.Point{{-3, 1}, {12, 1}, {1, -3}, {1, 9}, {-4, -4}, {-4, 10}, {14, -3}, {14, 10}, {-w, 0}, {17, 0}, {0, -h}, {0, 13}, {17 - w, 13 - h}} {
					x, y := p.X+w/2, p.Y+h
					if vertical {
						x, y = p.X+w, p.Y+h/2
					}
					for _, ink := range []graphics.Color{ivory, graphics.Black} {
						crop := textBackground(t, 17, 13, ink)
						paintRows(crop, p.X, p.Y, tc.width, s, tc.rows, ink)
						paintRows(crop, p.X+dx, p.Y+dy, tc.width, s, tc.rows, ink)
						want := canvas(t, 27, 24)
						want.Clear(graphics.Red)
						if ink == graphics.Black {
							view(t, want, bounds).ClearTransparent()
						}
						want.DrawCanvas(3, 5, crop, 1)
						for _, nested := range []bool{false, true} {
							root := canvas(t, 27, 24)
							root.Clear(graphics.Red)
							alias := view(t, root, bounds)
							if ink == graphics.Black {
								alias.ClearTransparent()
							} else {
								alias.Clear(graphics.Blue)
							}
							panelAt(t, root, bounds, nested).TextWithStyle(x, y, "AA", style, ink)
							samePixels(t, alias, crop)
							samePixels(t, root, want)
						}
					}
				}
			}
		}
	}
}

func TestTextWithStyleCellEdges(t *testing.T) {
	rows := []byte{0x81, 0, 0xc2, 0xff}
	face := bitmap(t, 8, len(rows), 0, map[rune][]byte{'X': rows, 'Z': make([]byte, len(rows))})
	ink := graphics.RGB(17, 93, 201)
	for scale := 1; scale <= 4; scale++ {
		style := graphics.TextStyle{Face: face, Scale: scale}
		w, h := 8*scale, len(rows)*scale
		// Exact fit ends at the last byte of the backing slice.
		got, want := canvas(t, w, h), canvas(t, w, h)
		got.ClearTransparent()
		want.ClearTransparent()
		got.TextWithStyle(0, 0, "X", style, ink)
		paintRows(want, 0, 0, 8, scale, rows, ink)
		samePixels(t, got, want)

		// Compare the entire parent, including the border outside the view.
		r := image.Rect(3, 2, 3+w, 2+h)
		for _, p := range []image.Point{{}, {-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
			root, control := canvas(t, w+6, h+4), canvas(t, w+6, h+4)
			root.Clear(graphics.Red)
			control.Clear(graphics.Red)
			panel := panelAt(t, root, r, true)
			panel.TextWithStyle(0, 0, "Z", style, ink)
			samePixels(t, root, control)
			panel.TextWithStyle(p.X, p.Y, "X", style, ink)
			paintRows(view(t, control, r), p.X, p.Y, 8, scale, rows, ink)
			samePixels(t, root, control)
		}
	}
}

func BenchmarkTypography(b *testing.B) {
	for _, tc := range []struct {
		name string
		face graphics.BitmapFace
	}{
		{"Default", graphics.BitmapFace{}}, {"Arcade", graphics.Arcade5x7()}, {"Custom", bitmap(b, 5, 7, 1, gotrisRows)},
	} {
		b.Run(tc.name+"/Measure", func(b *testing.B) {
			style := graphics.TextStyle{Face: tc.face, Scale: 2}
			for b.Loop() {
				graphics.TextSizeWithStyle("A B", style)
			}
		})
		for _, job := range []struct {
			name, line string
			x, scale   int
			dir        graphics.TextDirection
		}{
			{"HUD", "A B", 8, 2, graphics.TextHorizontal},
			{"Column", "AB", 8, 2, graphics.TextVertical},
			{"Crop", "AB", -7, 2, graphics.TextHorizontal},
			{"Heading", "AB AB", 8, 4, graphics.TextHorizontal},
			{"Score", "", 80, 1, graphics.TextHorizontal},
		} {
			style := graphics.TextStyle{Face: tc.face, Scale: job.scale, Direction: job.dir}
			for _, target := range []string{"Root", "View"} {
				b.Run(tc.name+"/"+target+"/"+job.name, func(b *testing.B) {
					c := canvas(b, 160, 64)
					if target == "View" {
						c = panelAt(b, canvas(b, 170, 74), image.Rect(3, 5, 163, 69), true)
					}
					i := 0
					for b.Loop() {
						line, s := job.line, style
						if line == "" {
							line = scoreSequence[i]
							s = fitScore(tc.face, line, 50, 3)
							i = (i + 1) % len(scoreSequence)
						}
						c.TextWithStyle(job.x, 4, line, s, ivory)
					}
					want := canvas(b, 160, 64)
					if job.line == "" {
						for _, line := range scoreSequence[:min(b.N, len(scoreSequence))] {
							s := fitScore(tc.face, line, 50, 3)
							s.Align = graphics.TextLeft
							want.TextWithStyle(80-graphics.TextSizeWithStyle(line, s).X/2, 4, line, s, ivory)
						}
					} else {
						want.TextWithStyle(job.x, 4, job.line, style, ivory)
					}
					samePixels(b, c, want)
				})
			}
		}
	}
}

// Both glyphs touch a view edge, leaving only their spacing inside.
func TestTextViewGap(t *testing.T) {
	for _, nested := range []bool{false, true} {
		root, want := canvas(t, 27, 24), canvas(t, 27, 24)
		panel := panelAt(t, root, image.Rect(3, 5, 20, 18), nested)
		for dir, gap := range []int{17, 13} {
			face := bitmap(t, 8, 1, gap, map[rune][]byte{'X': {255}})
			style := graphics.TextStyle{Face: face, Direction: graphics.TextDirection(dir)}
			if dir == 0 {
				panel.TextWithStyle(-8, 0, "XX", style, ivory)
			} else {
				panel.TextWithStyle(0, -1, "XX", style, ivory)
			}
			samePixels(t, root, want)
		}
	}
}

func BenchmarkGlyphScale(b *testing.B) {
	for _, face := range []struct {
		name string
		font graphics.BitmapFace
	}{
		{"Arcade", graphics.Arcade5x7()},
		{"Custom", bitmap(b, 5, 7, 1, gotrisRows)},
	} {
		for _, scale := range []int{1, 2, 3, 4, 5} {
			style := graphics.TextStyle{Face: face.font, Scale: scale}
			for _, tc := range []struct {
				name, text string
				x          int
			}{
				{"Score", "019910", 0},
				{"Label", "AB 10", 0},
				{"Sparse", "1", 0},
				{"Line", "AB 0199 AB 0199 AB 0199 AB 0199", 0},
				{"Clipped", "B", -1},
			} {
				b.Run(fmt.Sprintf("%s/%dx/%s", face.name, scale, tc.name), func(b *testing.B) {
					c := canvas(b, 960, 64)
					for b.Loop() {
						c.TextWithStyle(tc.x, 0, tc.text, style, graphics.White)
					}
				})
			}
		}
	}
}
