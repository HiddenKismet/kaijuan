package reader

import "testing"

func TestHTMLTableColspanSpansTheHeader(t *testing.T) {
	tt := openHTMLText(t, "<table>\n<tr><th colspan=\"2\">Head</th></tr>\n<tr><td>1</td><td>2</td></tr>\n</table>\n")
	head, ok := tt.Find("Head")
	if !ok {
		t.Fatal("colspan header missing")
	}
	one, ok := tt.Find("1")
	if !ok {
		t.Fatal("first body cell missing")
	}
	two, ok := tt.Find("2")
	if !ok {
		t.Fatal("second body cell missing")
	}
	if head.X > one.X+1 {
		t.Fatalf("colspan header starts after the first column: head=%v one=%v", head, one)
	}
	if head.X+head.W < two.X+two.W-2 {
		t.Fatalf("colspan header does not cover the second column: head=%v two=%v", head, two)
	}
	plain := openHTMLText(t, "<table>\n<tr><th>A</th><th>B</th></tr>\n<tr><td>1</td><td>2</td></tr>\n</table>\n")
	a, ok := plain.Find("A")
	if !ok {
		t.Fatal("plain header missing")
	}
	b, ok := plain.Find("B")
	if !ok {
		t.Fatal("second plain header missing")
	}
	if a.X+a.W > b.X+1 {
		t.Fatalf("plain headers overlap: a=%v b=%v", a, b)
	}
}
