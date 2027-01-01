package reader

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"mdreader/internal/doc"
	"mdreader/internal/mdview"
	"mdreader/internal/theme"
)

// The page grows with the window, as Typora's does in steps: whole up to
// pageMin, then a share of the pane, up to pageMax. All but the share are in
// ems, so that zooming keeps the characters of a line.
const (
	pageMin   float32 = 44
	pageShare float32 = 0.58
	pageMax   float32 = 72
)

func (r *Reader) wideWanted() bool { return r.look != nil && r.look.wide.Get() }

// pageWidth returns how wide the text of a page is in a pane.
func pageWidth(pane, pad, zoom float32, wide bool) float32 {
	em := theme.SizeBody * zoom
	width := max(pane-2*pad, em*8)
	if wide {
		return width
	}
	return min(width, max(em*pageMin, pane*pageShare), em*pageMax)
}

// pageColumn returns the margin and the width of the text in a pane, and the
// width in columns, as the editor wraps at. Both views use it, so that
// switching between them moves nothing.
func (r *Reader) pageColumn(c *ui.Context, pane, zoom float32, wide bool) (side, width float32, cols int) {
	em := theme.SizeBody * zoom
	width = pageWidth(pane, documentPad(), zoom, wide)
	col := c.ShapeText("0", s.Of(s.Font(r.spec().Font), s.FontSize(em)), 0).Width
	if col <= 0 {
		col = em * 0.6
	}
	cols = max(8, int(width/col))
	width = float32(math.Floor(float64(float32(cols) * col)))
	return max(0, (pane-width)/2), width, cols
}

// paneWidth returns the width of the pane, or while a view just made has none
// yet, that of the view it took over from, so that its first frame is as wide
// as the next.
func (r *Reader) paneWidth(now float32) float32 {
	if now > 0 {
		r.paneW = now
	}
	return r.paneW
}

// The place of the page on screen, whichever view shows it.

func (r *Reader) liveEditor() bool {
	return r.editorVisible() && r.edit.st != nil
}

func (r *Reader) viewY() float32 {
	if r.liveEditor() {
		return float32(r.edit.st.ScrollY())
	}
	return r.scroll.Y()
}

func (r *Reader) viewTo(y float32) {
	if r.liveEditor() {
		r.edit.st.SetScrollY(float64(y))
		return
	}
	r.scroll.ScrollTo(0, y)
}

func (r *Reader) viewAtEnd() bool {
	if r.liveEditor() {
		st := r.edit.st
		h := st.LineTop(st.Buffer.LineCount())
		// Blocks measured on the way down leave the end a little further.
		return st.ScrollY() > 0 && st.ScrollY()+st.ViewportHeight() >= h-float64(pageBottom)/2
	}
	limit := r.scroll.MaxY()
	return limit > 0 && r.scroll.Y() >= limit-2
}

func (r *Reader) viewTop() float32 {
	if r.liveEditor() {
		if r.edit.edView.Valid() {
			return r.edit.edView.Bounds().Y
		}
	} else if r.docView.Valid() {
		return r.docView.Bounds().Y
	}
	return 36
}

// headTop returns where a heading is in the window.
func (r *Reader) headTop(h mdview.Heading) (float32, bool) {
	if r.liveEditor() {
		if r.edit.st.ViewportHeight() <= 0 {
			return 0, false
		}
		off, ok := r.edit.heads[h.Anchor]
		if !ok {
			return 0, false
		}
		rc, ok := r.edit.st.Rect(off)
		if !ok {
			return 0, false
		}
		return r.viewTop() + rc.Y, true
	}
	el, ok := r.headBox[h.Index]
	if !ok || !el.Valid() {
		return 0, false
	}
	box := el.Bounds()
	return box.Y, box.H > 0
}

func (r *Reader) showAnchor(anchor string) bool {
	if !r.liveEditor() {
		return r.md != nil && r.md.ScrollToAnchor(anchor)
	}
	y, ok := r.placeY(doc.Place{Anchor: anchor, Offset: -24})
	if !ok {
		return false
	}
	r.viewTo(max(0, y))
	return true
}
