package reader

import "testing"

func TestHTMLDefinitionKeepsANestedList(t *testing.T) {
	plain := openHTMLText(t, "<ul><li>inner</li></ul>\n")
	want := markerBefore(plain.Texts(), "inner")
	if want == "" {
		t.Fatalf("plain list painted no marker: %q", plain.Texts())
	}
	tt := openHTMLText(t, "<dl>\n<dt>Term</dt>\n<dd>\n<p>before</p>\n<ul><li>inner</li></ul>\n<p>after</p>\n</dd>\n</dl>\n")
	texts := tt.Texts()
	if got := markerBefore(texts, "inner"); got != want {
		t.Fatalf("definition nested list painted marker %q, plain list painted %q: %q", got, want, texts)
	}
	before, ok := tt.Find("before")
	if !ok {
		t.Fatalf("definition lost the paragraph before the list: %q", texts)
	}
	inner, ok := tt.Find("inner")
	if !ok {
		t.Fatalf("definition lost the nested list item: %q", texts)
	}
	after, ok := tt.Find("after")
	if !ok {
		t.Fatalf("definition lost the paragraph after the list: %q", texts)
	}
	if !(before.Y < inner.Y && inner.Y < after.Y) {
		t.Fatalf("definition did not keep the nested list between the paragraphs: before=%v inner=%v after=%v", before, inner, after)
	}
}
