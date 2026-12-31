package reader

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"mdreader/internal/theme"
)

func (r *Reader) findPane() {
	ui.Watch(func() [3]int { return [3]int{r.foundRev.Get(), r.found.Count(), r.match.Get()} }, func(ni, _ [3]int) {
		if n, i := ni[1], ni[2]; i >= n && i > 0 || i < 0 {
			r.match.Set(max(0, min(i, n-1)))
		}
	})
	step := func(d int) {
		n := r.found.Count()
		if n <= 0 {
			return
		}
		r.match.Set((r.match.Peek() + d + n) % n)
	}
	ui.Row().
		Style(s.Position(s.Absolute), s.Height(36), s.Padding(4, 8), s.Gap(6), s.Align(s.Center),
			s.Radius(999), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
			s.Shadow(s.BoxShadow{Y: 6, Blur: 18, Color: s.RGBA(0, 0, 0, 0.12)}),
			s.Dynamic(func() s.Attr {
				right := float32(16)
				if r.showRight() {
					right = 276
				}
				return s.Of(s.Top(r.chromeBottom()+12), s.Right(right), s.Width(320))
			})).
		OnKey(func(k ui.KeyEvent) bool {
			if k.Key == ui.KeyEscape && k.Mods == 0 {
				r.closeFind()
				return true
			}
			return false
		}).
		Children(func() {
			in := ui.TextInputBase(r.query)
			r.findInput = in
			in.Placeholder("查找").Label("查找")
			in.Style(s.Grow(1), s.MinWidth(120), s.Height(28), s.Padding(0, 8), s.BorderWidth(0),
				s.Background(s.Transparent), s.FontSize(theme.SizeUI), s.Align(s.Center), s.LineHeight(1))
			in.OnSubmit(func() { step(1) })
			in.OnTextKey(func(k ui.TextKey) bool {
				if k.Key == ui.KeyEnter && k.Mods&ui.Shift != 0 {
					step(-1)
					return true
				}
				if k.Key == ui.KeyEscape {
					r.closeFind()
					return true
				}
				return false
			})
			ui.Text(func() string {
				_ = r.foundRev.Get()
				n := r.found.Count()
				if r.query.Get() == "" {
					return ""
				}
				if n == 0 {
					return "0/0"
				}
				return fmt.Sprintf("%d/%d", r.match.Get()+1, n)
			}).Style(s.FontSize(theme.SizeCaption), s.TextColor(s.Palette.TextMuted), s.FontFeatures("tnum"),
				s.MinWidth(36), s.LineHeight(1.35), s.NoShrink(true))
			r.findIcon("上一个", iconChevronUp, func() { step(-1) })
			r.findIcon("下一个", iconChevronDn, func() { step(1) })
			r.findIcon("关闭", iconClose, r.closeFind)
		})
}

func (r *Reader) findIcon(label string, icon *ui.SVG, click func()) {
	ui.Box().
		Style(s.Width(24), s.Height(24), s.Radius(6), s.Align(s.Center), s.Justify(s.Center),
			s.Cursor(s.CursorPointer), s.Hover(s.Background(s.Palette.SurfaceHover)), s.NoShrink(true)).
		OnClick(click).
		Label(label).
		Tooltip(label).
		Children(func() {
			ui.Icon(icon).Style(s.Width(14), s.Height(14), s.TextColor(s.Palette.TextMuted))
		})
}
