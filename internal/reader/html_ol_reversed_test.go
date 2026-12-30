package reader

import "testing"

func TestHTMLReversedListCountsDown(t *testing.T) {
	tt := openHTMLText(t, "<ol reversed>\n<li>two</li>\n<li>one</li>\n</ol>\n\n<ol>\n<li>plain</li>\n</ol>\n")
	texts := tt.Texts()
	if got := markerBefore(texts, "two"); got != "2." {
		t.Fatalf("reversed list painted %q before two: %q", got, texts)
	}
	if got := markerBefore(texts, "one"); got != "1." {
		t.Fatalf("reversed list painted %q before one: %q", got, texts)
	}
	if got := markerBefore(texts, "plain"); got != "1." {
		t.Fatalf("default list painted %q before plain: %q", got, texts)
	}
}
