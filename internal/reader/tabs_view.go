package reader

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"mdreader/internal/theme"
)

func (r *Reader) tabBar() {
	ui.Show(r.showTabBar, func() {
		ui.Row().Style(s.Height(32), s.Padding(0, 8), s.Gap(2), s.Align(s.Center),
			s.Background(s.Palette.Surface), s.NoShrink(true)).Children(func() {
			ui.For(r.tabRows, func(row tabRow) string {
				cur := "0"
				if row.Current {
					cur = "1"
				}
				return strconv.Itoa(row.Index) + ":" + row.Name + ":" + cur + ":" + row.Path
			}, func(row tabRow) {
				r.tabChip(row)
			})
		})
	})
}

func (r *Reader) tabChip(row tabRow) {
	i := row.Index
	ui.Row().
		Style(s.Height(26), s.Padding(0, 4, 0, 8), s.Gap(4), s.Align(s.Center), s.Radius(6),
			s.Cursor(s.CursorPointer), s.MaxWidth(180),
			s.Dynamic(func() s.Attr {
				spec := theme.Of(theme.Parse(r.theme.Get()))
				if row.Current {
					return s.Background(spec.Selected)
				}
				return s.Background(s.Transparent)
			}), s.Hover(s.Background(s.Palette.SurfaceHover)), hoverMotion()).
		OnClick(func() { r.switchTab(i) }).
		OnPointer(func(ev ui.PointerEvent) {
			if ev.Kind == ui.PointerRelease && ev.Button == 2 {
				r.closeTabAt(i)
			}
		}).
		Label(row.Name).
		Tooltip(row.Path).
		Children(func() {
			ui.Text(row.Name).Style(s.FontSize(theme.SizeUI), s.SingleLine(true), s.Grow(1), s.MinWidth(0), s.LineHeight(1.35),
				s.Dynamic(func() s.Attr {
					spec := theme.Of(theme.Parse(r.theme.Get()))
					if row.Current {
						return s.TextColor(spec.Text)
					}
					return s.TextColor(spec.Muted)
				}))
			ui.Box().
				Style(s.Width(18), s.Height(18), s.Radius(4), s.Align(s.Center), s.Justify(s.Center),
					s.Cursor(s.CursorPointer), s.Hover(s.Background(s.Palette.SurfaceHover)), s.NoShrink(true)).
				OnClick(func() { r.closeTabAt(i) }).
				Label("关闭 " + row.Name).
				Tooltip("关闭标签页").
				Children(func() {
					ui.Icon(iconClose).Style(s.Width(12), s.Height(12), s.TextColor(s.Palette.TextMuted))
				})
		})
}

func (r *Reader) fillTabMenu(m *ui.Menu) {
	byID := map[string]Command{}
	for _, c := range r.commands() {
		byID[c.ID] = c
	}
	item := func(id string) {
		c := byID[id]
		m.Item(c.Label).Trailing(c.Shortcut).OnClick(c.Run)
	}
	item("tab-close")
	item("tab-next")
	item("tab-prev")
}
