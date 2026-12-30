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

func TestHTMLListValueJumpKeepsTheGivenNumber(t *testing.T) {
	tt := openHTMLText(t, "<ol>\n<li>alpha</li>\n<li value=\"9\">beta</li>\n</ol>\n")
	texts := tt.Texts()
	if got := markerBefore(texts, "alpha"); got != "1." {
		t.Fatalf("list painted %q before alpha: %q", got, texts)
	}
	if got := markerBefore(texts, "beta"); got != "9." {
		t.Fatalf("list painted %q before beta: %q", got, texts)
	}
}

func TestMarkdownOrderedListRenumbersLaterItems(t *testing.T) {
	tt := openHTMLText(t, "1. alpha\n3. beta\n")
	texts := tt.Texts()
	if got := markerBefore(texts, "beta"); got != "2." {
		t.Fatalf("markdown list painted %q before beta: %q", got, texts)
	}
}
