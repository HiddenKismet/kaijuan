package reader

import "testing"

func TestHTMLNestedListKeepsTheInnerItem(t *testing.T) {
	tt := openHTMLText(t, "<ul>\n<li>one\n<ul>\n<li>nested</li>\n</ul>\n</li>\n<li>two</li>\n</ul>\n")
	texts := tt.Texts()
	if !containsText(texts, "one") || !containsText(texts, "nested") || !containsText(texts, "two") {
		t.Fatalf("nested list lost an item: %q", texts)
	}
	if containsText(texts, "one  nested") || containsText(texts, "one nested") {
		t.Fatalf("nested list stayed on the parent item: %q", texts)
	}
	if got := markerBefore(texts, "nested"); got != "◦" {
		t.Fatalf("nested item painted marker %q: %q", got, texts)
	}
}
