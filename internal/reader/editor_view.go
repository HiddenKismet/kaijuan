package reader

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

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
	zoom := r.zoom.Get()
	if zoom <= 0 {
		zoom = 1
	}
	r.applyEditorMode(spec, zoom)
	r.editorColumn(spec, zoom)
	return true
}

func (r *Reader) editorColumn(spec theme.Spec, zoom float32) {
	if r.edit.mode == ModeEdit {
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Background(spec.Page), s.Dynamic(func() s.Attr {
			pad := documentPad()
			// The editor keeps its own inset. Pull the column left so the
			// text starts where the read-only page starts.
			side := pad - 32
			if side < 8 {
				side = 8
			}
			return s.Padding(pad, side, 0, side)
		})).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
				el := editor.View(r.edit.st).Style(s.Width(s.Fill), s.Height(s.Fill), s.Grow(1))
				if r.edit.focusEdit {
					el.AutoFocus()
					r.edit.focusEdit = false
				}
				r.edit.edView = el
			})
		})
		return
	}
	ui.Column().Style(s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Background(spec.Page)).Children(func() {
		el := editor.View(r.edit.st).Style(s.Width(s.Fill), s.Height(s.Fill), s.Grow(1))
		if r.edit.focusEdit {
			el.AutoFocus()
			r.edit.focusEdit = false
		}
		r.edit.edView = el
	})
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
	item("read")
	item("edit")
	item("source")
	auto := "自动保存：关"
	if r.Autosave() {
		auto = "自动保存：开"
	}
	m.Item(auto).OnClick(r.ToggleAutosave)
	m.Separator()
}
