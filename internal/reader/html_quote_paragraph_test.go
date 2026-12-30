package reader

import "testing"

func TestHTMLBlockquoteKeepsParagraphsApart(t *testing.T) {
	tt := openHTMLText(t, "<blockquote>\n<p>two</p>\n<p>more</p>\n</blockquote>\n")
	texts := tt.Texts()
	if !containsText(texts, "two") || !containsText(texts, "more") {
		t.Fatalf("blockquote lost a paragraph: %q", texts)
	}
	if containsText(texts, "two more") {
		t.Fatalf("blockquote joined two paragraphs: %q", texts)
	}
}
