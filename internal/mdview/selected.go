package mdview

// SelectedMarkdown returns the Markdown of the current selection, or an
// empty string when nothing is selected.
func (v *ViewElement) SelectedMarkdown() string {
	if v == nil || v.st == nil {
		return ""
	}
	parts := v.SelectedTexts()
	if len(parts) == 0 {
		return ""
	}
	return v.st.copyMarkdown(parts)
}
