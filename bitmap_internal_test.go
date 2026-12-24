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
