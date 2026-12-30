package reader

import "testing"

func TestHTMLDefinitionListKeepsTermAndMeaningApart(t *testing.T) {
	tt := openHTMLText(t, "<dl>\n<dt>Term</dt>\n<dd>Meaning</dd>\n</dl>\n\n<dl><dt>Compact</dt><dd>Gloss</dd></dl>\n")
	texts := tt.Texts()
	for _, want := range []string{"Term", "Meaning", "Compact", "Gloss"} {
		if !containsText(texts, want) {
			t.Fatalf("definition list missed %q: %q", want, texts)
		}
	}
	for _, bad := range []string{"Term Meaning", "TermMeaning", "CompactGloss", "Compact Gloss"} {
		if containsText(texts, bad) {
			t.Fatalf("definition list joined %q: %q", bad, texts)
		}
	}
}

func containsText(texts []string, want string) bool {
	for _, text := range texts {
		if text == want {
			return true
		}
	}
	return false
}
