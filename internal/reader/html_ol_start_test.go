package reader

import "testing"

func TestHTMLOLStartPaintsTheGivenNumber(t *testing.T) {
	tt := openHTMLText(t, "<ol start=\"3\">\n<li>alpha</li>\n<li>beta</li>\n</ol>\n\n<ol>\n<li>plain</li>\n</ol>\n")
	texts := tt.Texts()
	if got := markerBefore(texts, "alpha"); got != "3." {
		t.Fatalf("start list painted %q before alpha: %q", got, texts)
	}
	if got := markerBefore(texts, "beta"); got != "4." {
		t.Fatalf("start list painted %q before beta: %q", got, texts)
	}
	if got := markerBefore(texts, "plain"); got != "1." {
		t.Fatalf("default list painted %q before plain: %q", got, texts)
	}
}

func markerBefore(texts []string, item string) string {
	for i, text := range texts {
		if text == item && i > 0 {
			return texts[i-1]
		}
	}
	return ""
}
