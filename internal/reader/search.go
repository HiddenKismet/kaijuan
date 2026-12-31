package reader

import (
	"fmt"
	"slices"
	"strings"
	"sync/atomic"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"mdreader/internal/search"
	"mdreader/internal/theme"
)

type searchMode int

const (
	searchOff searchMode = iota
	searchQuick
	searchFolder
)

type quickItem struct {
	Kind   string
	Title  string
	Detail string
	Path   string
	Anchor string
}

type searchState struct {
	mode      *ui.Signal[searchMode]
	quickQ    *ui.Signal[string]
	folderQ   *ui.Signal[string]
	cursor    *ui.Signal[int]
	items     *ui.Signal[[]quickItem]
	groups    *ui.Signal[[]search.Group]
	busy      *ui.Signal[bool]
	capped    *ui.Signal[bool]
	status    *ui.Signal[string]
	gen       atomic.Uint64
	quickIn   *ui.TextInputElement
	folderIn  *ui.TextInputElement
	pending   int
	landQuery string
}

func (r *Reader) initSearch() {
	r.search = &searchState{
		mode:    ui.NewSignal(searchOff),
		quickQ:  ui.NewSignal(""),
		folderQ: ui.NewSignal(""),
		cursor:  ui.NewSignal(0),
		items:   ui.NewSignalFunc([]quickItem{}, slices.Equal),
		groups:  ui.NewSignalFunc([]search.Group{}, searchGroupsEqual),
		busy:    ui.NewSignal(false),
		capped:  ui.NewSignal(false),
		status:  ui.NewSignal(""),
		pending: -1,
	}
}

func (r *Reader) stopSearch() {
	if r.search == nil {
		return
	}
	r.search.gen.Add(1)
}

func (r *Reader) searchCommands() []Command {
	return []Command{
		{ID: "quick-open", Label: "快速打开", Shortcut: "Ctrl+P", Mods: ui.Cmd, Key: ui.KeyP, Run: r.OpenQuick},
		{ID: "folder-search", Label: "在文件夹中查找", Shortcut: "Ctrl+Shift+F", Mods: ui.Cmd | ui.Shift, Key: ui.KeyF, Run: r.OpenFolderSearch},
	}
}

func (r *Reader) searchMenu(m *ui.Menu) {
	for _, c := range r.searchCommands() {
		cmd := c
		m.Item(cmd.Label).Trailing(cmd.Shortcut).OnClick(cmd.Run)
	}
}

func (r *Reader) searchFolderOn() bool {
	return r.search != nil && r.search.mode.Get() == searchFolder
}

func (r *Reader) closeSearch() bool {
	if r.search == nil {
		return false
	}
	switch r.search.mode.Peek() {
	case searchQuick:
		r.closeQuick()
		return true
	case searchFolder:
		r.closeFolderSearch()
		return true
	default:
		return false
	}
}

func (r *Reader) OpenQuick() {
	if r.search == nil {
		r.initSearch()
	}
	if r.search.mode.Peek() == searchFolder {
		r.closeFolderSearch()
	}
	r.search.quickQ.Set("")
	r.search.cursor.Set(0)
	r.refreshQuick()
	r.search.mode.Set(searchQuick)
}

func (r *Reader) closeQuick() {
	if r.search == nil {
		return
	}
	r.search.mode.Set(searchOff)
	r.search.quickQ.Set("")
	if r.docView.Valid() {
		r.docView.Focus()
	}
}

func (r *Reader) OpenFolderSearch() {
	if r.search == nil {
		r.initSearch()
	}
	if r.search.mode.Peek() == searchQuick {
		r.closeQuick()
	}
	r.left.Set(true)
	if w := r.windowWidth(); w > 0 && w < 720 {
		r.leftOver.Set(true)
	}
	r.search.mode.Set(searchFolder)
	r.startFolderSearch()
}

func (r *Reader) closeFolderSearch() {
	if r.search == nil {
		return
	}
	r.search.gen.Add(1)
	r.search.busy.Set(false)
	r.search.mode.Set(searchOff)
}

func (r *Reader) refreshQuick() {
	if r.search == nil {
		return
	}
	q := strings.TrimSpace(r.search.quickQ.Peek())
	headsOnly := strings.HasPrefix(q, "#")
	var items []quickItem
	if !headsOnly {
		files := search.ListMarkdown(r.rootDir)
		for _, rf := range search.RankFiles(q, files, r.recent.Peek()) {
			detail := rf.File.Rel
			if detail == rf.File.Name {
				detail = ""
			}
			items = append(items, quickItem{
				Kind:   "file",
				Title:  rf.File.Name,
				Detail: detail,
				Path:   rf.File.Path,
			})
		}
	}
	if headsOnly || q != "" {
		var heads []search.Heading
		for _, h := range r.heads.Peek() {
			heads = append(heads, search.Heading{Text: h.Text, Anchor: h.Anchor, Level: h.Level})
		}
		for _, rh := range search.RankHeadings(q, heads) {
			items = append(items, quickItem{
				Kind:   "heading",
				Title:  rh.Heading.Text,
				Detail: "当前文档标题",
				Anchor: rh.Heading.Anchor,
			})
		}
	}
	r.search.items.Set(items)
	if n := len(items); n == 0 {
		r.search.cursor.Set(0)
	} else if r.search.cursor.Peek() >= n {
		r.search.cursor.Set(n - 1)
	}
}

func (r *Reader) moveQuick(d int) {
	n := len(r.search.items.Peek())
	if n == 0 {
		return
	}
	i := r.search.cursor.Peek() + d
	if i < 0 {
		i = n - 1
	}
	if i >= n {
		i = 0
	}
	r.search.cursor.Set(i)
}

func (r *Reader) acceptQuick() {
	items := r.search.items.Peek()
	if len(items) == 0 {
		return
	}
	i := r.search.cursor.Peek()
	if i < 0 || i >= len(items) {
		i = 0
	}
	r.openQuickItem(items[i])
}

func (r *Reader) openQuickItem(it quickItem) {
	r.closeQuick()
	if it.Kind == "heading" {
		if r.md != nil {
			r.md.ScrollToAnchor(it.Anchor)
		}
		return
	}
	if it.Path != "" {
		r.Open(it.Path, false)
	}
}

func (r *Reader) startFolderSearch() {
	if r.search == nil {
		return
	}
	q := strings.TrimSpace(r.search.folderQ.Peek())
	root := r.rootDir
	gen := r.search.gen.Add(1)
	if root == "" {
		r.search.groups.Set(nil)
		r.search.busy.Set(false)
		r.search.capped.Set(false)
		r.search.status.Set("先打开文件夹")
		return
	}
	if q == "" {
		r.search.groups.Set(nil)
		r.search.busy.Set(false)
		r.search.capped.Set(false)
		r.search.status.Set("输入要查找的文字")
		return
	}
	r.search.busy.Set(true)
	r.search.status.Set("正在搜索…")
	run := func() {
		groups, capped := search.Scan(root, q, search.ScanOpt{
			Cap: search.DefaultCap,
			Cancel: func() bool {
				return r.search.gen.Load() != gen
			},
		})
		apply := func() {
			if r.search.gen.Load() != gen {
				return
			}
			r.search.groups.Set(groups)
			r.search.capped.Set(capped)
			r.search.busy.Set(false)
			n := 0
			for _, g := range groups {
				n += len(g.Hits)
			}
			switch {
			case n == 0:
				r.search.status.Set("没有找到")
			case capped:
				r.search.status.Set(fmt.Sprintf("%d 处命中，已截断", n))
			default:
				r.search.status.Set(fmt.Sprintf("%d 处命中", n))
			}
		}
		if r.post != nil {
			r.post(apply)
			return
		}
		apply()
	}
	go run()
}

func (r *Reader) openSearchHit(hit search.Hit) {
	q := strings.TrimSpace(r.search.folderQ.Peek())
	r.Open(hit.Path, false)
	r.finding.Set(true)
	r.query.Set(q)
	r.search.pending = hit.Occurrence
	r.search.landQuery = q
	r.landPending()
}

func (r *Reader) landPending() {
	if r.search == nil || r.search.pending < 0 {
		return
	}
	if r.query.Peek() != r.search.landQuery {
		return
	}
	n := 0
	if r.found != nil {
		n = r.found.Count()
	}
	if n <= 0 {
		return
	}
	i := r.search.pending
	if i >= n {
		i = n - 1
	}
	r.match.Set(i)
	r.search.pending = -1
}

func (r *Reader) searchOverlay() {
	if r.search == nil {
		return
	}
	ui.Watch(r.search.mode.Get, func(mode, _ searchMode) {
		if mode == searchQuick {
			ui.Current().After(0, func() {
				if r.search.quickIn != nil {
					r.search.quickIn.Focus()
				}
			})
		}
		if mode == searchFolder {
			ui.Current().After(0, func() {
				if r.search.folderIn != nil {
					r.search.folderIn.Focus()
				}
			})
		}
	})
	ui.Watch(r.search.quickQ.Get, func(string, string) {
		if r.search.mode.Peek() == searchQuick {
			r.search.cursor.Set(0)
			r.refreshQuick()
		}
	})
	ui.Watch(r.search.folderQ.Get, func(string, string) {
		if r.search.mode.Peek() == searchFolder {
			r.startFolderSearch()
		}
	})
	ui.Effect(func() {
		_ = r.foundRev.Get()
		_ = r.gen.Get()
		_ = r.query.Get()
		if r.found != nil {
			_ = r.found.Count()
		}
		r.landPending()
	})
	ui.Show(func() bool { return r.search.mode.Get() == searchQuick }, func() {
		ui.Overlay(func() {
			r.quickPane()
		})
	})
}

func (r *Reader) quickPane() {
	ui.Box().Style(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0),
		s.Background(s.RGBA(0, 0, 0, 0.18))).
		OnClick(r.closeQuick)
	ui.Box().
		Style(s.Position(s.Absolute), s.Top(72), s.Width(520), s.Height(360), s.MaxWidth(s.Fill),
			s.Dynamic(func() s.Attr {
				w := ui.Current().Size().Get().Width
				left := (w - 520) / 2
				if left < 16 {
					left = 16
				}
				return s.Left(left)
			})).
		Children(func() {
			ui.Column().
				Style(s.Width(s.Fill), s.Height(s.Fill), s.Radius(10), s.Background(s.Palette.Surface), s.BorderWidth(1),
					s.BorderColor(s.Palette.Border), s.Overflow(s.Clip),
					s.Shadow(s.BoxShadow{Y: 10, Blur: 28, Color: s.RGBA(0, 0, 0, 0.16)})).
				OnKey(func(k ui.KeyEvent) bool {
					switch k.Key {
					case ui.KeyEscape:
						r.closeQuick()
						return true
					case ui.KeyDown:
						r.moveQuick(1)
						return true
					case ui.KeyUp:
						r.moveQuick(-1)
						return true
					case ui.KeyEnter:
						r.acceptQuick()
						return true
					}
					return false
				}).
				Children(func() {
					in := ui.TextInputBase(r.search.quickQ)
					r.search.quickIn = in
					in.Placeholder("搜索文件，或输入 # 跳到标题").Label("快速打开")
					in.Style(s.Width(s.Fill), s.Height(40), s.Padding(0, 14), s.BorderWidth(0), s.Background(s.Transparent),
						s.FontSize(theme.SizeUI), s.Align(s.Center), s.LineHeight(1.35), s.NoShrink(true))
					in.OnSubmit(r.acceptQuick)
					in.OnTextKey(func(k ui.TextKey) bool {
						switch k.Key {
						case ui.KeyEscape:
							r.closeQuick()
							return true
						case ui.KeyDown:
							r.moveQuick(1)
							return true
						case ui.KeyUp:
							r.moveQuick(-1)
							return true
						case ui.KeyEnter:
							r.acceptQuick()
							return true
						}
						return false
					})
					ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(s.Palette.Border), s.NoShrink(true))
					ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(360), s.Padding(6, 6), s.Gap(1)).Children(func() {
						ui.Show(func() bool { return len(r.search.items.Get()) == 0 }, func() {
							ui.Text("没有匹配的文件或标题").
								Style(s.Padding(10, 8), s.FontSize(theme.SizeUI), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.4))
						})
						ui.For(r.search.items, func(it quickItem) string {
							return it.Kind + ":" + it.Path + ":" + it.Anchor + ":" + it.Title
						}, func(it quickItem) {
							r.quickRow(it)
						})
					})
				})
		})
}

func (r *Reader) quickRow(it quickItem) {
	ui.Box().
		Style(s.Width(s.Fill), s.Padding(6, 8), s.Radius(6), s.Cursor(s.CursorPointer), s.Dynamic(func() s.Attr {
			items := r.search.items.Get()
			i := r.search.cursor.Get()
			if i >= 0 && i < len(items) && items[i].Kind == it.Kind && items[i].Path == it.Path && items[i].Anchor == it.Anchor && items[i].Title == it.Title {
				return s.Background(theme.Of(theme.Parse(r.theme.Get())).Selected)
			}
			return s.Background(s.Transparent)
		}), s.Hover(s.Background(s.Palette.SurfaceHover)), hoverMotion()).
		OnClick(func() { r.openQuickItem(it) }).
		Label(it.Title).
		Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(8), s.Width(s.Fill)).Children(func() {
				icon := iconFile
				if it.Kind == "heading" {
					icon = iconOutline
				}
				ui.Icon(icon).Style(s.Width(14), s.Height(14), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
					ui.Text(it.Title).Style(s.FontSize(theme.SizeUI), s.SingleLine(true), s.LineHeight(1.35),
						s.TextColor(theme.Of(theme.Parse(r.theme.Get())).Text))
					if it.Detail != "" {
						ui.Text(it.Detail).Style(s.FontSize(theme.SizeCaption), s.SingleLine(true), s.LineHeight(1.35),
							s.TextColor(s.Palette.TextMuted))
					}
				})
			})
		})
}

func (r *Reader) searchFolderPane() {
	ui.Column().Style(s.Width(240), s.MinHeight(0), s.Grow(1), s.Dynamic(func() s.Attr {
		return s.Background(theme.Of(theme.Parse(r.theme.Get())).Sidebar)
	})).Children(func() {
		ui.Row().Style(s.Padding(8, 10), s.Align(s.Center), s.Gap(6), s.NoShrink(true)).Children(func() {
			ui.Text("在文件夹中查找").Style(s.FontSize(theme.SizePanel), s.FontWeight(s.Bold), s.Grow(1), s.SingleLine(true), s.LineHeight(1.35))
			ui.Box().Style(s.Width(24), s.Height(24), s.Radius(6), s.Align(s.Center), s.Justify(s.Center),
				s.Cursor(s.CursorPointer), s.Hover(s.Background(s.Palette.SurfaceHover))).
				OnClick(r.closeFolderSearch).
				Label("关闭文件夹查找").
				Children(func() {
					ui.Icon(iconClose).Style(s.Width(14), s.Height(14), s.TextColor(s.Palette.TextMuted))
				})
		})
		ui.Row().Style(s.Margin(0, 8, 6, 8), s.Height(28), s.Padding(0, 8), s.Radius(6), s.Align(s.Center),
			s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Surface), s.NoShrink(true)).
			Children(func() {
				in := ui.TextInputBase(r.search.folderQ)
				r.search.folderIn = in
				in.Placeholder("查找文字").Label("在文件夹中查找")
				in.Style(s.Grow(1), s.Height(26), s.BorderWidth(0), s.Background(s.Transparent),
					s.FontSize(theme.SizeUI), s.Align(s.Center), s.LineHeight(1))
				in.OnTextKey(func(k ui.TextKey) bool {
					if k.Key == ui.KeyEscape {
						r.closeFolderSearch()
						return true
					}
					return false
				})
			})
		ui.Text(func() string { return r.search.status.Get() }).
			Style(s.Padding(0, 12, 6, 12), s.FontSize(theme.SizeCaption), s.TextColor(s.Palette.TextMuted),
				s.FontFeatures("tnum"), s.LineHeight(1.35), s.NoShrink(true))
		ui.ScrollView().Style(s.Grow(1), s.Padding(4, 8), s.Gap(8)).Children(func() {
			ui.For(r.search.groups, func(g search.Group) string { return g.Path }, func(g search.Group) {
				r.searchGroup(g)
			})
		})
	})
}

func (r *Reader) searchGroup(g search.Group) {
	ui.Column().Style(s.Gap(2), s.Width(s.Fill)).Children(func() {
		ui.Text(g.Rel).Style(s.FontSize(theme.SizeCaption), s.FontWeight(s.Bold), s.SingleLine(true),
			s.TextColor(theme.Of(theme.Parse(r.theme.Get())).Text), s.LineHeight(1.35), s.Padding(2, 4))
		for _, hit := range g.Hits {
			h := hit
			r.searchHitRow(h)
		}
	})
}

func searchGroupsEqual(a, b []search.Group) bool {
	return slices.EqualFunc(a, b, func(x, y search.Group) bool {
		return x.Path == y.Path && x.Rel == y.Rel && slices.Equal(x.Hits, y.Hits)
	})
}

func (r *Reader) searchHitRow(hit search.Hit) {
	label := hit.Preview
	if label == "" {
		label = fmt.Sprintf("第 %d 行", hit.Line)
	}
	ui.Box().
		Style(s.Width(s.Fill), s.Padding(5, 8), s.Radius(6), s.Cursor(s.CursorPointer),
			s.Hover(s.Background(s.Palette.SurfaceHover)), hoverMotion()).
		OnClick(func() { r.openSearchHit(hit) }).
		Label(label).
		Tooltip(fmt.Sprintf("%s:%d", hit.Rel, hit.Line)).
		Children(func() {
			ui.Text(label).Style(s.FontSize(theme.SizeUI), s.SingleLine(true), s.Width(s.Fill), s.LineHeight(1.35),
				s.TextColor(theme.Of(theme.Parse(r.theme.Get())).Text))
		})
}
