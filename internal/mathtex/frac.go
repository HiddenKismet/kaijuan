package mathtex

import (
	"unicode"

	"github.com/caelyreth/untie/display"
	"github.com/caelyreth/untie/geometry"
)

func hasCJK(tex string) bool {
	for _, r := range tex {
		if r >= 0x2E80 || unicode.Is(unicode.Han, r) {
			return true
		}
	}
	return false
}

func openFractions(box *display.Box, size float32, tex string) {
	if box == nil || !hasCJK(tex) {
		return
	}
	if size <= 0 {
		size = 16
	}
	minGap := size * 0.18
	type frac struct {
		num, den display.Hit
		rule     int
	}
	var fracs []frac
	for i := range box.Hits {
		if box.Hits[i].Kind != display.HitFractionNumerator {
			continue
		}
		num := box.Hits[i]
		var den display.Hit
		found := false
		for j := range box.Hits {
			if box.Hits[j].Kind != display.HitFractionDenominator {
				continue
			}
			d := box.Hits[j]
			if d.Area.X+d.Area.Width < num.Area.X-2 || d.Area.X > num.Area.X+num.Area.Width+2 {
				continue
			}
			if d.Area.Y+0.5 < num.Area.Y+num.Area.Height {
				continue
			}
			if !found || d.Area.Y < den.Area.Y {
				den, found = d, true
			}
		}
		if !found {
			continue
		}
		rule := -1
		for k, it := range box.Items {
			if it.Kind != display.ItemRule {
				continue
			}
			r := it.Rect
			if r.Width < r.Height*4 || r.Height <= 0 {
				continue
			}
			if r.Y+r.Height < num.Area.Y+num.Area.Height-1 || r.Y > den.Area.Y+1 {
				continue
			}
			if r.X+r.Width < num.Area.X-2 || r.X > den.Area.X+den.Area.Width+2 {
				continue
			}
			rule = k
			break
		}
		if rule < 0 {
			continue
		}
		fracs = append(fracs, frac{num, den, rule})
	}
	for _, f := range fracs {
		rule := box.Items[f.rule].Rect
		upGap := rule.Y - (f.num.Area.Y + f.num.Area.Height)
		downGap := f.den.Area.Y - (rule.Y + rule.Height)
		if upGap < minGap {
			shiftArea(box, f.num.Area, upGap-minGap)
		}
		if downGap < minGap {
			shiftArea(box, f.den.Area, minGap-downGap)
		}
	}
	var top, bot float32
	for _, it := range box.Items {
		if it.Bound.Height <= 0 {
			continue
		}
		if it.Bound.Y < top {
			top = it.Bound.Y
		}
		if y := it.Bound.Y + it.Bound.Height; y > bot {
			bot = y
		}
	}
	if -top > box.Ascent {
		box.Ascent = -top
	}
	if bot > box.Descent {
		box.Descent = bot
	}
}

func shiftArea(box *display.Box, area geometry.Rect, dy float32) {
	if dy == 0 {
		return
	}
	for i := range box.Items {
		if inside(box.Items[i].Bound, area) {
			shiftItem(&box.Items[i], dy)
		}
	}
	for i := range box.Hits {
		if inside(box.Hits[i].Area, area) {
			box.Hits[i].Area.Y += dy
		}
	}
}

func inside(b, area geometry.Rect) bool {
	if b.Width <= 0 || b.Height <= 0 {
		return false
	}
	cx, cy := b.X+b.Width/2, b.Y+b.Height/2
	return cx >= area.X-1 && cx <= area.X+area.Width+1 && cy >= area.Y-1 && cy <= area.Y+area.Height+1
}

func shiftItem(it *display.Item, dy float32) {
	it.Bound.Y += dy
	it.Rect.Y += dy
	it.At.Y += dy
}
