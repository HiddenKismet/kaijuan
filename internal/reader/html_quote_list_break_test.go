package reader

import "testing"

func TestHTMLBlockquoteKeepsAParagraphAfterAList(t *testing.T) {
	tt := openHTMLText(t, "<blockquote>\n<p>before</p>\n<ul><li>inner</li></ul>\n<p>after</p>\n</blockquote>\n")
	texts := tt.Texts()
	if containsText(texts, "inner after") {
		t.Fatalf("quoted list joined the following paragraph: %q", texts)
	}
	inner, ok := tt.Find("inner")
	if !ok {
		t.Fatalf("quoted list item missing: %q", texts)
	}
	after, ok := tt.Find("after")
	if !ok {
		t.Fatalf("paragraph after the quoted list missing: %q", texts)
	}
	if after.Y <= inner.Y {
		t.Fatalf("paragraph after the quoted list did not stay below it: inner=%v after=%v", inner, after)
	}
}
