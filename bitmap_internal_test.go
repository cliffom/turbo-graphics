package graphics

import "testing"

func TestArcade5x7(t *testing.T) {
	seen := map[string]bool{}
	for i, rows := range Arcade5x7().data.rows {
		if len(rows) != 7 || rows == "\x00\x00\x00\x00\x00\x00\x00" || seen[rows] {
			t.Errorf("missing or duplicate glyph %q", '!'+rune(i))
		}
		seen[rows] = true
		for j := range rows {
			if rows[j] > 31 {
				t.Fatal("stray bits")
			}
		}
	}
}

func TestBitmapFaceCopy(t *testing.T) {
	rows := map[rune][]byte{'A': {4, 1}}
	f, err := NewBitmapFace(3, 2, 0, rows)
	if err != nil {
		t.Fatal(err)
	}
	alias := f
	rows['A'][0] = 1
	delete(rows, 'A')
	if alias.data.rows['A'-'!'] != "\x04\x01" {
		t.Fatal("caller changed glyph")
	}
}

func TestTextLayout(t *testing.T) {
	for _, dir := range []TextDirection{TextHorizontal, TextVertical} {
		for _, s := range []int{1, 2} {
			w, h := 17*s, 7*s
			if dir == TextVertical {
				w, h = 5*s, 23*s
			}
			for a, x := range []int{80, 80 - w/2, 80 - w} {
				for v, y := range []int{80, 80 - h/2, 80 - h} {
					style := TextStyle{Face: Arcade5x7(), Direction: dir, Scale: s, Align: TextAlign(a), VAlign: TextVAlign(v)}
					p, ok := style.layout("A B").origin(80, 80)
					if !ok || p.X != x || p.Y != y {
						t.Errorf("%+v origin %v, want (%d,%d)", style, p, x, y)
					}
				}
			}
		}
	}
}
