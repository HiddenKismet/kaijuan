package reader

import "testing"

func TestHTMLTableRowspanKeepsTheNextCellInItsColumn(t *testing.T) {
	tt := openHTMLText(t, "<table>\n<tr><td rowspan=\"2\">Side</td><td>1</td></tr>\n<tr><td>2</td></tr>\n</table>\n")
	side, ok := tt.Find("Side")
	if !ok {
		t.Fatal("rowspan cell missing")
	}
	one, ok := tt.Find("1")
	if !ok {
		t.Fatal("first row cell missing")
	}
	two, ok := tt.Find("2")
	if !ok {
		t.Fatal("second row cell missing")
	}
	if two.X < one.X-2 {
		t.Fatalf("rowspan moved the next cell left: side=%v one=%v two=%v", side, one, two)
	}
	if side.Y+side.H < two.Y+two.H-2 {
		t.Fatalf("rowspan cell does not cover the next row: side=%v two=%v", side, two)
	}
}
