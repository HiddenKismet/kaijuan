package reader

import (
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"mdreader/internal/doc"
	"mdreader/internal/theme"
)

func (r *Reader) filesSortButton() {
	if r.filesUI != nil && r.filesUI.sort != nil {
		_ = r.filesUI.sort.Get()
	}
	label := "名称"
	if r.fileSortMode() == sortByMtime {
		label = "时间"
	}
	ui.Box().
		Style(s.Padding(2, 6), s.Radius(6), s.Cursor(s.CursorPointer), s.Hover(s.Background(s.Palette.SurfaceHover)), s.NoShrink(true)).
		Menu(func(m *ui.Menu) {
			mode := r.fileSortMode()
			m.Item("按名称排序").Radio(mode == sortByName).OnClick(func() { r.setFileSort(sortByName) })
			m.Item("按修改时间排序").Radio(mode == sortByMtime).OnClick(func() { r.setFileSort(sortByMtime) })
		}).
		Label("排序").
		Tooltip("排序").
		Children(func() {
			ui.Text(label).Style(s.FontSize(theme.SizeCaption), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.35))
		})
}

func (r *Reader) fillFileRowMenu(m *ui.Menu, f FileEntry) {
	c := ui.Current()
	path := f.Path
	m.Item("在资源管理器中显示").OnClick(func() { r.revealPath(path) })
	m.Item("复制路径").OnClick(func() { c.WriteClipboard(path) })
}

func (r *Reader) fillLinkMenu(m *ui.Menu, href string) {
	c := ui.Current()
	m.EditItems()
	m.Item("在新标签页打开").OnClick(func() { r.followNewTab(href) })
	m.Item("复制链接地址").OnClick(func() { c.WriteClipboard(href) })
	link := doc.Resolve(r.path.Peek(), href)
	if link.Kind == doc.KindLocalDoc && link.Path != "" {
		path := link.Path
		m.Item("在资源管理器中显示").OnClick(func() { r.revealPath(path) })
	}
}

func (r *Reader) fillDocMenu(m *ui.Menu, selection string) {
	sel := strings.TrimSpace(selection)
	if sel != "" {
		m.Item("查找所选内容").OnClick(func() { r.findSelected(sel) })
		r.addExportMenu(m, sel)
	}
	m.Item("查找").Trailing("Ctrl+F").OnClick(r.OpenFind)
	r.fillMarkDocMenu(m, sel)
	if p := r.path.Peek(); p != "" {
		c := ui.Current()
		m.Separator()
		m.Item("在资源管理器中显示").OnClick(func() { r.revealPath(p) })
		m.Item("复制路径").OnClick(func() { c.WriteClipboard(p) })
	}
}

func (r *Reader) findSelected(sel string) {
	sel = strings.TrimSpace(sel)
	if sel == "" {
		r.OpenFind()
		return
	}
	if i := strings.IndexAny(sel, "\r\n"); i >= 0 {
		sel = strings.TrimSpace(sel[:i])
	}
	if sel == "" {
		r.OpenFind()
		return
	}
	r.query.Set(sel)
	r.match.Set(0)
	r.OpenFind()
}

func (r *Reader) docSelection() string {
	if r.md != nil {
		if parts := r.md.SelectedTexts(); len(parts) > 0 {
			return selectedPlain(parts)
		}
	}
	if r.docView.Valid() {
		if parts := r.docView.SelectedTexts(); len(parts) > 0 {
			return selectedPlain(parts)
		}
	}
	return ""
}

func selectedPlain(parts []ui.SelectedText) string {
	var b strings.Builder
	for i, p := range parts {
		if i > 0 {
			b.WriteByte('\n')
		}
		rs := []rune(p.Text)
		start, end := p.Start, p.End
		if start < 0 {
			start = 0
		}
		if end > len(rs) {
			end = len(rs)
		}
		if start < end {
			b.WriteString(string(rs[start:end]))
		}
	}
	return b.String()
}

func (r *Reader) revealPath(path string) {
	path = cleanPath(path)
	if path == "" {
		return
	}
	if r.filesUI == nil {
		r.filesUI = &filesUI{sort: ui.NewSignal(sortByName)}
	}
	r.filesUI.lastReveal = path
	if r.win == nil {
		return
	}
	_ = mygo.Shell.RevealItem(path)
}
