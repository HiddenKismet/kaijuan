package reader

import "testing"

func TestHTMLBlockquoteKeepsANestedQuote(t *testing.T) {
	tt := openHTMLText(t, "<blockquote>\n<p>outer</p>\n<blockquote>\n<p>inner quote</p>\n</blockquote>\n</blockquote>\n")
	texts := tt.Texts()
	outer, ok := tt.Find("outer")
	if !ok {
		t.Fatalf("outer quote text missing: %q", texts)
	}
	inner, ok := tt.Find("inner quote")
	if !ok {
		t.Fatalf("nested quote text missing: %q", texts)
	}
	if inner.Y <= outer.Y {
		t.Fatalf("nested quote did not stay below the outer text: outer=%v inner=%v", outer, inner)
	}
	if inner.X <= outer.X {
		t.Fatalf("nested quote did not indent past the outer quote: outer=%v inner=%v", outer, inner)
	}
}
