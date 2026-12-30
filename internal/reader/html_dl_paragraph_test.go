package reader

import "testing"

func TestHTMLDefinitionKeepsParagraphsApart(t *testing.T) {
	tt := openHTMLText(t, "<dl>\n<dt>Term</dt>\n<dd>\n<p>one</p>\n<p>two</p>\n</dd>\n</dl>\n")
	texts := tt.Texts()
	if !containsText(texts, "one") || !containsText(texts, "two") {
		t.Fatalf("definition lost a paragraph: %q", texts)
	}
	if containsText(texts, "one two") || containsText(texts, "onetwo") {
		t.Fatalf("definition joined two paragraphs: %q", texts)
	}
}
