package reader

import "testing"

func TestHTMLBlockquoteKeepsListMarkers(t *testing.T) {
	html := openHTMLText(t, "<blockquote>\n<ul>\n<li>quoted item</li>\n</ul>\n</blockquote>\n\n<blockquote>\n<ol start=\"3\">\n<li>third</li>\n</ol>\n</blockquote>\n")
	md := openHTMLText(t, "> - quoted item\n")
	texts := html.Texts()
	want := markerBefore(md.Texts(), "quoted item")
	if want == "" {
		t.Fatalf("markdown quote painted no list marker: %q", md.Texts())
	}
	if got := markerBefore(texts, "quoted item"); got != want {
		t.Fatalf("HTML quote painted marker %q before quoted item, markdown quote painted %q: %q", got, want, texts)
	}
	if got := markerBefore(texts, "third"); got != "3." {
		t.Fatalf("HTML quote painted marker %q before third: %q", got, texts)
	}
}
