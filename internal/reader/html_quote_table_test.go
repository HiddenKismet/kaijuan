package reader

import "testing"

func TestHTMLBlockquoteKeepsATable(t *testing.T) {
	tt := openHTMLText(t, "<blockquote>\n<p>before</p>\n<table><tr><th>A</th><th>B</th></tr><tr><td>1</td><td>2</td></tr></table>\n<p>after</p>\n</blockquote>\n")
	texts := tt.Texts()
	if containsText(texts, "AB12") || containsText(texts, "AB12 after") {
		t.Fatalf("quoted table flattened: %q", texts)
	}
	before, ok := tt.Find("before")
	if !ok {
		t.Fatalf("quote lost the paragraph before the table: %q", texts)
	}
	a, ok := tt.Find("A")
	if !ok {
		t.Fatalf("quote lost table header A: %q", texts)
	}
	b, ok := tt.Find("B")
	if !ok {
		t.Fatalf("quote lost table header B: %q", texts)
	}
	one, ok := tt.Find("1")
	if !ok {
		t.Fatalf("quote lost table cell 1: %q", texts)
	}
	two, ok := tt.Find("2")
	if !ok {
		t.Fatalf("quote lost table cell 2: %q", texts)
	}
	after, ok := tt.Find("after")
	if !ok {
		t.Fatalf("quote lost the paragraph after the table: %q", texts)
	}
	if !(a.Y < one.Y && b.X > a.X && two.X > one.X) {
		t.Fatalf("quote did not paint a table: A=%v B=%v 1=%v 2=%v", a, b, one, two)
	}
	if !(before.Y < a.Y && one.Y < after.Y) {
		t.Fatalf("quote did not keep the table between the paragraphs: before=%v A=%v 1=%v after=%v", before, a, one, after)
	}
}
