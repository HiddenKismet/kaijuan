package reader

import "github.com/egoist/mygo/ui"

// Lucide icons, ISC License. See LICENSE-LUCIDE.txt.

func lucide(body string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">` + body + `</svg>`))
}

var (
	iconMenu       = lucide(`<path d="M4 5h16"/><path d="M4 12h16"/><path d="M4 19h16"/>`)
	iconBack       = lucide(`<path d="m15 18-6-6 6-6"/>`)
	iconForward    = lucide(`<path d="m9 18 6-6-6-6"/>`)
	iconPanelLeft  = lucide(`<rect width="18" height="18" x="3" y="3" rx="2"/><path d="M9 3v18"/>`)
	iconPanelRight = lucide(`<rect width="18" height="18" x="3" y="3" rx="2"/><path d="M15 3v18"/>`)
	iconFile       = lucide(`<path d="M15 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7Z"/><path d="M14 2v4a2 2 0 0 0 2 2h4"/>`)
	iconFolder     = lucide(`<path d="M20 20a2 2 0 0 0 2-2V8a2 2 0 0 0-2-2h-7.9a2 2 0 0 1-1.69-.9L9.6 3.9A2 2 0 0 0 7.93 3H4a2 2 0 0 0-2 2v13a2 2 0 0 0 2 2Z"/>`)
	iconChevron    = lucide(`<path d="m9 18 6-6-6-6"/>`)
	iconChevronDn  = lucide(`<path d="m6 9 6 6 6-6"/>`)
	iconSearch     = lucide(`<circle cx="11" cy="11" r="8"/><path d="m21 21-4.3-4.3"/>`)
	iconClose      = lucide(`<path d="M18 6 6 18"/><path d="m6 6 12 12"/>`)
	iconChevronUp  = lucide(`<path d="m18 15-6-6-6 6"/>`)
	iconInfo       = lucide(`<circle cx="12" cy="12" r="10"/><path d="M12 16v-4"/><path d="M12 8h.01"/>`)
	iconOutline    = lucide(`<path d="M8 6h13"/><path d="M8 12h13"/><path d="M8 18h13"/><path d="M3 6h.01"/><path d="M3 12h.01"/><path d="M3 18h.01"/>`)
)
