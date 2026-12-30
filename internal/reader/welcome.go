package reader

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"mdreader/internal/brand"
	"mdreader/internal/theme"
)

var welcomeIcon, _ = ui.DecodeBitmap(brand.IconPNG)

func (r *Reader) welcomePane() {
	spec := theme.Of(theme.Parse(r.theme.Get()))
	ui.Column().Style(s.Width(s.Fill), s.MaxWidth(spec.FontSize*theme.Measure), s.Gap(10), s.Align(s.Start)).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(12)).Children(func() {
			if welcomeIcon != nil {
				ui.Image(welcomeIcon).Fit(ui.Contain).Style(s.Width(40), s.Height(40))
			}
			ui.Text(brand.Name).Style(
				s.FontSize(theme.SizeBody), s.FontWeight(s.Bold), s.TextColor(spec.Heading),
				s.LineHeight(1.25), s.Font(spec.Font),
			)
		})
		ui.Text("打开一份 Markdown").Style(
			s.FontSize(theme.SizeBody), s.FontWeight(s.Bold), s.TextColor(spec.Heading),
			s.LineHeight(1.25), s.Font(spec.Font),
		)
		ui.Text("把文件拖进窗口，或按 Ctrl+O").Style(
			s.FontSize(theme.SizeUI), s.TextColor(spec.Muted), s.LineHeight(1.5), s.Font(spec.Font),
		)
		ui.Row().Style(s.Gap(16), s.Align(s.Center)).Children(func() {
			ui.Box().
				Style(s.Padding(4, 0), s.Cursor(s.CursorPointer), s.Hover(s.Opacity(0.75)), hoverMotion()).
				OnClick(r.OpenDialog).
				Label("打开文件").
				Children(func() {
					ui.Text("打开文件").Style(s.FontSize(theme.SizeUI), s.TextColor(spec.Link), s.LineHeight(1.35), s.Font(spec.Font))
				})
			ui.Box().
				Style(s.Padding(4, 0), s.Cursor(s.CursorPointer), s.Hover(s.Opacity(0.75)), hoverMotion()).
				OnClick(r.OpenFolderDialog).
				Label("打开文件夹").
				Children(func() {
					ui.Text("打开文件夹").Style(s.FontSize(theme.SizeUI), s.TextColor(spec.Link), s.LineHeight(1.35), s.Font(spec.Font))
				})
		})
		ui.Show(func() bool { return len(r.recent.Get()) > 0 }, func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(1), s.Padding(18, 0, 0, 0)).Children(func() {
				ui.Text("最近打开").Style(
					s.Padding(0, 0, 6, 0), s.FontSize(theme.SizeCaption), s.TextColor(spec.Muted),
					s.LineHeight(1.35), s.Font(spec.Font),
				)
				ui.For(r.recent, func(p string) string { return p }, func(p string) {
					r.recentRow(p)
				})
			})
		})
	})
}
