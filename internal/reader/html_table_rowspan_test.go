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
	plain := openHTMLText(t, "<table>\n<tr><th>A</th><th>B</th></tr>\n<tr><td>1</td><td>2</td></tr>\n</table>\n")
	header, ok := plain.Find("B")
	if !ok {
		t.Fatal("plain header missing")
	}
	body, ok := plain.Find("2")
	if !ok {
		t.Fatal("plain body cell missing")
	}
	wantHeader := plain.Image().RGBAAt(int(header.X+header.W)-6, int(header.Y+header.H/2))
	wantBody := plain.Image().RGBAAt(int(body.X+body.W)-6, int(body.Y+body.H/2))
	gotHeader := tt.Image().RGBAAt(int(one.X+one.W)-6, int(one.Y+one.H/2))
	gotBody := tt.Image().RGBAAt(int(two.X+two.W)-6, int(two.Y+two.H/2))
	if gotHeader != wantHeader {
		t.Fatalf("rowspan header fill %v, plain header fill %v", gotHeader, wantHeader)
	}
	if gotBody != wantBody {
		t.Fatalf("rowspan body fill %v, plain body fill %v", gotBody, wantBody)
	}
	headerRule := tt.Image().RGBAAt(int(one.X), int(one.Y+one.H/2))
	bodyRule := tt.Image().RGBAAt(int(two.X), int(two.Y+two.H/2))
	if headerRule != bodyRule {
		t.Fatalf("rowspan header lost the column rule: header=%v body=%v", headerRule, bodyRule)
	}
	if bodyRule == gotBody {
		t.Fatalf("rowspan body has no column rule: %v", bodyRule)
	}
}
