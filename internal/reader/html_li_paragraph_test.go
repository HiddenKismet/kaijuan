package reader

import "testing"

func TestHTMLListItemKeepsParagraphsApart(t *testing.T) {
	tt := openHTMLText(t, "<ul>\n<li>one</li>\n<li>\n<p>two</p>\n<p>more</p>\n</li>\n</ul>\n")
	texts := tt.Texts()
	if !containsText(texts, "two") || !containsText(texts, "more") {
		t.Fatalf("list item lost a paragraph: %q", texts)
	}
	if containsText(texts, "two more") {
		t.Fatalf("list item joined two paragraphs: %q", texts)
	}
}
