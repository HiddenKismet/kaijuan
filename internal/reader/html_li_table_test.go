package reader

import "testing"

func TestHTMLListItemKeepsATable(t *testing.T) {
	tt := openHTMLText(t, "<ul>\n<li>\n<p>before</p>\n<table><tr><th>A</th><th>B</th></tr><tr><td>1</td><td>2</td></tr></table>\n<p>after</p>\n</li>\n</ul>\n")
	texts := tt.Texts()
	if containsText(texts, "AB12") {
		t.Fatalf("list item flattened the table: %q", texts)
	}
	before, ok := tt.Find("before")
	if !ok {
		t.Fatalf("list item lost the paragraph before the table: %q", texts)
	}
	a, ok := tt.Find("A")
	if !ok {
		t.Fatalf("list item lost table header A: %q", texts)
	}
	b, ok := tt.Find("B")
	if !ok {
		t.Fatalf("list item lost table header B: %q", texts)
	}
	one, ok := tt.Find("1")
	if !ok {
		t.Fatalf("list item lost table cell 1: %q", texts)
	}
	two, ok := tt.Find("2")
	if !ok {
		t.Fatalf("list item lost table cell 2: %q", texts)
	}
	after, ok := tt.Find("after")
	if !ok {
		t.Fatalf("list item lost the paragraph after the table: %q", texts)
	}
	if !(a.Y < one.Y && b.X > a.X && two.X > one.X) {
		t.Fatalf("list item did not paint a table: A=%v B=%v 1=%v 2=%v", a, b, one, two)
	}
	if !(before.Y < a.Y && one.Y < after.Y) {
		t.Fatalf("list item did not keep the table between the paragraphs: before=%v A=%v 1=%v after=%v", before, a, one, after)
	}
}
