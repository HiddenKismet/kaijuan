package reader

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"mdreader/internal/mdview"
	"mdreader/internal/theme"
)

func (r *Reader) bindEdit() {
	if r.edit == nil {
		return
	}
	_ = r.editPaneGen()
	ui.Effect(func() {
		_ = r.editPreviewGen()
		r.flushDuePreview()
		r.syncSplitScroll()
	})
	if r.edit.focusEdit && r.edit.edView.Valid() {
		r.edit.focusEdit = false
		ui.Current().After(0, func() {
			if r.edit != nil && r.edit.edView.Valid() {
				r.edit.edView.Focus()
			}
		})
	}
}

func (r *Reader) editPane() bool {
	if !r.editorVisible() {
		return false
	}
	r.ensureEditor()
	spec := theme.Of(theme.Parse(r.theme.Get()))
	if r.edit.mode == ModeSplit {
		ui.Row().Style(s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Align(s.Stretch)).Children(func() {
			r.editorColumn(spec)
			ui.Box().Style(s.Width(1), s.Background(s.Palette.Border), s.NoShrink(true))
			r.previewColumn(spec)
		})
		return true
	}
	r.editorColumn(spec)
	return true
}

func (r *Reader) editorColumn(spec theme.Spec) {
	ui.Column().Style(s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Background(spec.Page)).Children(func() {
		el := editor.View(r.edit.st).Style(s.Width(s.Fill), s.Height(s.Fill), s.Grow(1))
		if r.edit.focusEdit {
			el.AutoFocus()
			r.edit.focusEdit = false
		}
		r.edit.edView = el
	})
}

func (r *Reader) previewColumn(spec theme.Spec) {
	sv := ui.ScrollView().
		Style(s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Background(spec.Page)).
		TrackScroll(r.edit.previewScroll)
	sv.Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Align(s.Center), s.Padding(24, 24, 48, 24)).Children(func() {
			ui.Dynamic(func() {
				_ = r.theme.Get()
				_ = r.zoom.Get()
				_ = r.source.Get()
				_ = r.editTick()
				r.opts = r.makeOptions()
				r.md = mdview.View(r.source, r.opts)
			})
			ui.Effect(func() {
				_ = r.source.Get()
				if r.md != nil {
					heads := r.md.Headings()
					r.indexHeads(heads)
					r.heads.Set(heads)
				}
			})
		})
	})
}

func (r *Reader) syncSplitScroll() {
	if r.edit == nil || r.edit.mode != ModeSplit || r.edit.st == nil || r.edit.syncing {
		return
	}
	st := r.edit.st
	lines := 1
	if st.Buffer != nil {
		lines = st.Buffer.LineCount()
	}
	if lines < 1 {
		lines = 1
	}
	first, _ := st.VisibleLines()
	edFrac := float64(first) / float64(lines)
	prevMax := r.edit.previewScroll.MaxY()
	prevFrac := float64(0)
	if prevMax > 0 {
		prevFrac = float64(r.edit.previewScroll.Y()) / float64(prevMax)
	}
	if abs64(edFrac-prevFrac) < 0.02 {
		return
	}
	r.edit.syncing = true
	if r.edit.st.Focused() {
		if prevMax > 0 {
			r.edit.previewScroll.ScrollTo(0, float32(edFrac)*prevMax)
		}
	} else if lines > 1 {
		st.ScrollTo(int(prevFrac * float64(lines-1)))
	}
	ui.Current().After(30*time.Millisecond, func() {
		if r.edit != nil {
			r.edit.syncing = false
		}
	})
}

func abs64(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}

func (r *Reader) editDialogs() {
	if r.edit == nil {
		return
	}
	ui.Dialog(r.edit.promptOpen, r.leavePane)
	ui.Dialog(r.edit.conflictOpen, r.conflictPane)
	ui.Dialog(r.edit.compareOpen, r.comparePane)
	ui.Dialog(r.edit.recoverOpen, r.recoverPane)
}

func (r *Reader) leavePane(panel ui.Element) {
	panel.Style(s.Padding(16, 18), s.Gap(12), s.MinWidth(360))
	ui.Text("保存修改？").Style(s.FontWeight(s.Bold), s.FontSize(theme.SizeDialog), s.LineHeight(1.35))
	ui.Text("当前文档有未保存的修改。").Style(s.FontSize(theme.SizeUI), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.4))
	ui.Row().Style(s.Gap(8), s.Justify(s.End)).Children(func() {
		r.dialogButton("取消", func() { r.answerLeave(false, true) })
		r.dialogButton("不保存", func() { r.answerLeave(false, false) })
		r.dialogButton("保存", func() { r.answerLeave(true, false) })
	})
}

func (r *Reader) conflictPane(panel ui.Element) {
	panel.Style(s.Padding(16, 18), s.Gap(12), s.MinWidth(380))
	ui.Text("文件已更改").Style(s.FontWeight(s.Bold), s.FontSize(theme.SizeDialog), s.LineHeight(1.35))
	msg := "磁盘上的文件已被修改。请比较后选择保留哪一版。"
	if r.edit.diskGone {
		msg = "磁盘上的文件已被删除。未保存的修改仍在。"
	}
	ui.Text(msg).Style(s.FontSize(theme.SizeUI), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.4))
	ui.Row().Style(s.Gap(8), s.Justify(s.End)).Children(func() {
		r.dialogButton("比较", r.showCompare)
		r.dialogButton("使用磁盘版本", r.useDisk)
		r.dialogButton("保留我的修改", r.keepMine)
	})
}

func (r *Reader) comparePane(panel ui.Element) {
	panel.Style(s.Padding(16, 18), s.Gap(12), s.MinWidth(520), s.MaxWidth(720))
	ui.Text("比较").Style(s.FontWeight(s.Bold), s.FontSize(theme.SizeDialog), s.LineHeight(1.35))
	ui.Row().Style(s.Gap(12), s.Align(s.Stretch), s.MinHeight(180)).Children(func() {
		r.compareCol("我的修改", r.currentEditSource())
		disk := r.edit.diskText
		if r.edit.diskGone {
			disk = "（文件已删除）"
		}
		r.compareCol("磁盘版本", disk)
	})
	ui.Row().Style(s.Gap(8), s.Justify(s.End)).Children(func() {
		r.dialogButton("返回", r.hideCompare)
		r.dialogButton("使用磁盘版本", r.useDisk)
		r.dialogButton("保留我的修改", r.keepMine)
	})
}

func (r *Reader) compareCol(title, body string) {
	ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(6), s.Padding(8), s.Radius(8), s.Background(s.Palette.SurfaceHover)).Children(func() {
		ui.Text(title).Style(s.FontSize(theme.SizeCaption), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.35))
		ui.Text(body).Style(s.FontSize(theme.SizeUI), s.LineHeight(1.4))
	})
}

func (r *Reader) recoverPane(panel ui.Element) {
	panel.Style(s.Padding(16, 18), s.Gap(12), s.MinWidth(380))
	ui.Text("恢复未保存的草稿").Style(s.FontWeight(s.Bold), s.FontSize(theme.SizeDialog), s.LineHeight(1.35))
	name := "未命名"
	if r.edit.draft.Path != "" {
		name = r.edit.draft.Path
	}
	ui.Text("发现上次未保存的草稿："+name).Style(s.FontSize(theme.SizeUI), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.4))
	ui.Row().Style(s.Gap(8), s.Justify(s.End)).Children(func() {
		r.dialogButton("丢弃", r.discardDraft)
		r.dialogButton("恢复", r.restoreDraft)
	})
}

func (r *Reader) dialogButton(label string, click func()) {
	ui.Box().
		Style(s.Padding(6, 10), s.Radius(6), s.Cursor(s.CursorPointer), s.Hover(s.Background(s.Palette.SurfaceHover))).
		OnClick(click).
		Label(label).
		Children(func() {
			ui.Text(label).Style(s.FontSize(theme.SizeUI), s.LineHeight(1.35))
		})
}

func (r *Reader) fillEditMenu(m *ui.Menu) {
	byID := map[string]Command{}
	for _, c := range r.commands() {
		byID[c.ID] = c
	}
	item := func(id string) {
		c := byID[id]
		m.Item(c.Label).Trailing(c.Shortcut).OnClick(c.Run)
	}
	item("new")
	item("save")
	item("save-as")
	m.Separator()
	item("edit")
	item("source")
	item("split")
	auto := "自动保存：关"
	if r.Autosave() {
		auto = "自动保存：开"
	}
	m.Item(auto).OnClick(r.ToggleAutosave)
	m.Separator()
}
