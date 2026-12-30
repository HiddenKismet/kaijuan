package reader

import "testing"

func TestHTMLListItemKeepsANestedListBetweenParagraphs(t *testing.T) {
	tt := openHTMLText(t, "<ul>\n<li>\n<p>before</p>\n<ul><li>inner</li></ul>\n<p>after</p>\n</li>\n</ul>\n")
	before, ok := tt.Find("before")
	if !ok {
		t.Fatal("first paragraph missing")
	}
	inner, ok := tt.Find("inner")
	if !ok {
		t.Fatal("nested item missing")
	}
	after, ok := tt.Find("after")
	if !ok {
		t.Fatal("second paragraph missing")
	}
	if !(before.Y < inner.Y && inner.Y < after.Y) {
		t.Fatalf("nested list left its place: before=%v inner=%v after=%v", before, inner, after)
	}
}
