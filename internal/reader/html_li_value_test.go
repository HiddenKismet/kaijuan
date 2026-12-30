package reader

import "testing"

func TestHTMLListItemValueSetsTheNumber(t *testing.T) {
	tt := openHTMLText(t, "<ol>\n<li value=\"5\">five</li>\n<li>six</li>\n</ol>\n")
	texts := tt.Texts()
	if got := markerBefore(texts, "five"); got != "5." {
		t.Fatalf("value item painted %q before five: %q", got, texts)
	}
	if got := markerBefore(texts, "six"); got != "6." {
		t.Fatalf("item after value painted %q before six: %q", got, texts)
	}
}
