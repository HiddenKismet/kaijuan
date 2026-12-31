package reader

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"mdreader/internal/doc"
	"mdreader/internal/mdview"
)

const maxNavPlaces = 100

type navFile struct {
	Places []navRecord `json:"places"`
}

type navRecord struct {
	Path   string  `json:"path"`
	Anchor string  `json:"anchor,omitempty"`
	Offset float32 `json:"offset,omitempty"`
}

type navState struct {
	places     []navRecord
	live       doc.Place
	pending    *doc.Place
	from       string
	stepping   bool
	hold       bool
	deferApply int
	layoutW    float32
	layoutZ    float32
}

func (r *Reader) loadNav() {
	r.spots.places = nil
	if !r.persist {
		return
	}
	dir := ConfigDir()
	if dir == "" {
		return
	}
	b, err := os.ReadFile(filepath.Join(dir, "nav.json"))
	if err != nil {
		return
	}
	var file navFile
	if json.Unmarshal(b, &file) != nil {
		return
	}
	r.spots.places = normalizeNav(file.Places)
}

func (r *Reader) saveNav() {
	if !r.persist {
		return
	}
	dir := ConfigDir()
	if dir == "" {
		return
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return
	}
	file := navFile{Places: r.spots.places}
	b, err := json.MarshalIndent(file, "", "  ")
	if err != nil {
		return
	}
	tmp := filepath.Join(dir, "nav.json.tmp")
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return
	}
	_ = os.Rename(tmp, filepath.Join(dir, "nav.json"))
}

func normalizeNav(in []navRecord) []navRecord {
	var out []navRecord
	for _, rec := range in {
		rec.Path = cleanPath(rec.Path)
		if rec.Path == "" {
			continue
		}
		kept := make([]navRecord, 0, len(out)+1)
		for _, have := range out {
			if !samePath(have.Path, rec.Path) {
				kept = append(kept, have)
			}
		}
		out = append(kept, rec)
		if len(out) > maxNavPlaces {
			out = out[len(out)-maxNavPlaces:]
		}
	}
	return out
}

func (r *Reader) navLookup(path string) (doc.Place, bool) {
	path = cleanPath(path)
	for i := len(r.spots.places) - 1; i >= 0; i-- {
		if samePath(r.spots.places[i].Path, path) {
			rec := r.spots.places[i]
			return doc.Place{Anchor: rec.Anchor, Offset: rec.Offset}, true
		}
	}
	return doc.Place{}, false
}

func (r *Reader) navStore(path string, p doc.Place) {
	path = cleanPath(path)
	if path == "" {
		return
	}
	kept := make([]navRecord, 0, len(r.spots.places)+1)
	for _, have := range r.spots.places {
		if !samePath(have.Path, path) {
			kept = append(kept, have)
		}
	}
	r.spots.places = append(kept, navRecord{Path: path, Anchor: p.Anchor, Offset: p.Offset})
	if len(r.spots.places) > maxNavPlaces {
		r.spots.places = r.spots.places[len(r.spots.places)-maxNavPlaces:]
	}
}

func (r *Reader) navRemember() {
	if r.spots.hold || r.spots.stepping || r.spots.pending != nil || r.path.Peek() == "" {
		return
	}
	p := r.capturePlace()
	r.spots.live = p
	r.navStore(r.path.Peek(), p)
	if samePath(r.history.Current(), r.path.Peek()) {
		r.history.SetPlace(p)
		r.history.SetScroll(r.scroll.Y())
	}
}

func (r *Reader) navLeave() {
	r.spots.from = r.path.Peek()
	if r.spots.stepping {
		return
	}
	r.navRemember()
}

func (r *Reader) navArrive() {
	if r.spots.stepping {
		return
	}
	if a := r.anchor.Peek(); a != "" {
		dest := doc.Place{Anchor: a}
		if samePath(r.spots.from, r.path.Peek()) {
			r.history.PushAt(r.path.Peek(), dest)
			r.navBump()
		} else {
			r.history.SetPlace(dest)
		}
		return
	}
	p, ok := r.navLookup(r.path.Peek())
	if !ok {
		return
	}
	place := p
	r.spots.pending = &place
}

func (r *Reader) navBump() {
	if r.nav != nil {
		r.nav.Update(func(n int) int { return n + 1 })
	}
}

func (r *Reader) navLayout() {
	if r.spots.deferApply > 0 {
		r.spots.deferApply--
		return
	}
	r.navApplyPending()
	if r.spots.pending == nil && !r.spots.hold {
		r.navRemember()
	}
}

func (r *Reader) navApplyPending() {
	if r.spots.pending == nil {
		return
	}
	p := *r.spots.pending
	if y, ok := r.placeY(p); ok {
		if y < 0 {
			y = 0
		}
		r.scroll.ScrollTo(0, y)
		r.spots.pending = nil
		r.spots.hold = false
		r.spots.live = p
		return
	}
	if p.Anchor != "" && r.md != nil {
		_ = r.md.ScrollToAnchor(p.Anchor)
	}
}

func (r *Reader) navHoldPlace() {
	if r.path.Peek() == "" {
		return
	}
	p := r.capturePlace()
	r.spots.live = p
	r.spots.pending = &p
	r.spots.hold = true
}

func (r *Reader) navHoldZoom() {
	r.navHoldPlace()
	r.spots.deferApply = 1
}

func (r *Reader) navReflow() {
	if r.spots.pending == nil && r.path.Peek() != "" {
		p := r.spots.live
		if p.Anchor == "" && p.Offset == 0 {
			p = r.capturePlace()
		}
		r.spots.pending = &p
	}
	if r.post != nil {
		r.post(func() { r.navLayout() })
	}
}

func (r *Reader) navWidth(w float32) {
	if w <= 0 {
		return
	}
	if r.spots.layoutW == 0 {
		r.spots.layoutW = w
		r.spots.layoutZ = r.zoomOr1()
		return
	}
	if navAbs(w-r.spots.layoutW) < 1 && navAbs(r.zoomOr1()-r.spots.layoutZ) < 0.001 {
		return
	}
	r.spots.layoutW = w
	r.spots.layoutZ = r.zoomOr1()
	r.navHoldPlace()
	r.navReflow()
}

func (r *Reader) navHeads() []mdview.Heading {
	if r.md != nil {
		return r.md.Headings()
	}
	return r.heads.Peek()
}

func (r *Reader) capturePlace() doc.Place {
	z := r.zoomOr1()
	y := r.scroll.Y()
	heads := r.navHeads()
	if len(heads) == 0 {
		return doc.Place{Offset: y / z}
	}
	top := float32(36)
	if r.docView.Valid() {
		top = r.docView.Bounds().Y
	}
	cur := heads[0]
	var hy float32
	found := false
	limit := top + 96
	if max := r.scroll.MaxY(); max > 0 && y >= max-2 {
		limit = 1e5
	}
	for _, h := range heads {
		el, ok := r.headBox[h.Index]
		if !ok || !el.Valid() {
			continue
		}
		if el.Bounds().Y <= limit {
			cur = h
			hy = el.Bounds().Y
			found = true
		}
	}
	if !found {
		return doc.Place{Offset: y / z}
	}
	return doc.Place{Anchor: cur.Anchor, Offset: (top - hy) / z}
}

func (r *Reader) applyPlace(p doc.Place) {
	r.spots.hold = true
	r.spots.pending = &p
	if r.post != nil {
		r.post(func() { r.navApplyPending() })
	}
}

func (r *Reader) placeY(p doc.Place) (float32, bool) {
	z := r.zoomOr1()
	if p.Anchor == "" {
		return p.Offset * z, true
	}
	top := float32(36)
	if r.docView.Valid() {
		top = r.docView.Bounds().Y
	}
	for _, h := range r.navHeads() {
		if !strings.EqualFold(h.Anchor, p.Anchor) {
			continue
		}
		el, ok := r.headBox[h.Index]
		if !ok || !el.Valid() {
			return 0, false
		}
		headingDocY := r.scroll.Y() + (el.Bounds().Y - top)
		return headingDocY + p.Offset*z, true
	}
	if r.md != nil && r.md.ScrollToAnchor(p.Anchor) {
		return 0, false
	}
	return p.Offset * z, true
}

func (r *Reader) jumpOutline(anchor string) {
	r.jumpTo(anchor)
	r.rightOver.Set(false)
}

func (r *Reader) followHash(href string) bool {
	link := doc.Resolve(r.path.Peek(), href)
	if link.Kind != doc.KindAnchor || link.Anchor == "" {
		return false
	}
	return r.jumpTo(link.Anchor)
}

func (r *Reader) jumpTo(anchor string) bool {
	if anchor == "" || r.path.Peek() == "" {
		return false
	}
	r.navRemember()
	r.spots.pending = nil
	r.spots.hold = false
	r.spots.deferApply = 0
	fromY := r.scroll.Y()
	from := r.capturePlace()
	r.history.SetScroll(fromY)
	r.history.SetPlace(from)
	if r.md == nil || !r.md.ScrollToAnchor(anchor) {
		return false
	}
	r.history.PushAt(r.path.Peek(), doc.Place{Anchor: anchor})
	r.history.SetScroll(r.scroll.Y())
	r.navBump()
	return true
}

func (r *Reader) navBeginStep() { r.spots.stepping = true }

func (r *Reader) navEndStep() { r.spots.stepping = false }

func (r *Reader) navRename(old, next string) {
	old, next = cleanPath(old), cleanPath(next)
	if old == "" || next == "" {
		return
	}
	for i := range r.spots.places {
		if samePath(r.spots.places[i].Path, old) {
			r.spots.places[i].Path = next
		}
	}
	r.spots.places = normalizeNav(r.spots.places)
}

func (r *Reader) navMapPaths(fn func(string) string) {
	if fn == nil {
		return
	}
	for i := range r.spots.places {
		r.spots.places[i].Path = fn(r.spots.places[i].Path)
	}
	r.spots.places = normalizeNav(r.spots.places)
}

func navAbs(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}
