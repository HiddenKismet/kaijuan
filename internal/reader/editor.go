package reader

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/markdown/parser"

	"mdreader/internal/brand"
	"mdreader/internal/doc"
	"mdreader/internal/fonts"
	"mdreader/internal/mdview"
	"mdreader/internal/theme"
)

const previewWait = 250 * time.Millisecond

func (r *Reader) initEdit() {
	r.edit = &editSession{
		disk:          doc.Disk{Encoding: doc.UTF8, Perm: 0o644},
		tick:          ui.NewSignal(0),
		pane:          ui.NewSignal(0),
		preview:       ui.NewSignal(0),
		promptOpen:    ui.NewSignal(false),
		conflictOpen:  ui.NewSignal(false),
		compareOpen:   ui.NewSignal(false),
		recoverOpen:   ui.NewSignal(false),
		previewScroll: ui.NewScrollState(),
	}
	r.loadEditPrefs()
}

func (r *Reader) closeEdit() {
	r.writeDraft()
	r.saveEditPrefs()
}

func (r *Reader) Mode() Mode {
	if r.edit == nil {
		return ModeRead
	}
	return r.edit.mode
}

func (r *Reader) EditorState() *editor.State {
	if r.edit == nil || !r.edit.mode.showsEditor() {
		return nil
	}
	return r.edit.st
}

func (r *Reader) AddEditorBinding(b editor.Binding) {
	if r.edit == nil {
		r.initEdit()
	}
	r.edit.extraBind = append(r.edit.extraBind, b)
	if r.edit.st != nil {
		r.edit.st.Bindings = r.editorBindings()
		r.edit.st.Refresh()
	}
}

func (r *Reader) AddEditorCommand(cmd Command) {
	if r.edit == nil {
		r.initEdit()
	}
	r.edit.extraCmd = append(r.edit.extraCmd, cmd)
}

func (r *Reader) Dirty() bool {
	return r.editDirty()
}

func (r *Reader) editDirty() bool {
	if r.edit == nil {
		return false
	}
	if r.edit.st != nil && r.edit.st.Buffer != nil {
		return r.edit.st.Buffer.Modified()
	}
	return r.edit.untitled && r.source.Peek() != r.edit.saved
}

func (r *Reader) editorVisible() bool {
	return r.edit != nil && r.edit.mode.showsEditor()
}

func (r *Reader) editHoldsDoc() bool {
	return r.edit != nil && (r.edit.untitled || r.edit.mode.showsEditor())
}

func (r *Reader) holdEditLeave(act leaveAct, path string, keep bool, href string, next func()) bool {
	if r.edit == nil {
		return false
	}
	if r.edit.phase == phaseLeave {
		return true
	}
	if !r.editDirty() {
		r.leaveEditMode()
		return false
	}
	r.edit.leave = act
	r.edit.leavePath = path
	r.edit.leaveKeep = keep
	r.edit.leaveHref = href
	r.edit.pending = next
	r.edit.phase = phaseLeave
	r.edit.promptOpen.Set(true)
	r.bumpEdit()
	return true
}

func (r *Reader) bumpEdit() {
	if r.edit != nil && r.edit.tick != nil {
		r.edit.tick.Update(func(n int) int { return n + 1 })
	}
	r.gen.Update(func(n int) int { return n + 1 })
}

func (r *Reader) bumpPane() {
	if r.edit != nil && r.edit.pane != nil {
		r.edit.pane.Update(func(n int) int { return n + 1 })
	}
	r.bumpEdit()
}

func (r *Reader) editPaneGen() int {
	if r.edit == nil || r.edit.pane == nil {
		return 0
	}
	return r.edit.pane.Get()
}

func (r *Reader) editPreviewGen() int {
	if r.edit == nil || r.edit.preview == nil {
		return 0
	}
	return r.edit.preview.Get()
}

func (r *Reader) leaveEditMode() {
	if r.edit == nil {
		return
	}
	if r.edit.mode.showsEditor() {
		r.syncEditToSource()
	}
	r.edit.mode = ModeRead
	r.edit.untitled = false
	r.bumpPane()
}

func (r *Reader) editOpened() {
	if r.edit == nil {
		return
	}
	keep := r.edit.mode
	first := !r.edit.opened
	r.edit.opened = true
	r.edit.mode = ModeRead
	r.edit.untitled = false
	r.edit.st = nil
	r.edit.phase = phaseShow
	r.edit.promptOpen.Set(false)
	r.edit.conflictOpen.Set(false)
	r.edit.compareOpen.Set(false)
	r.noteDisk()
	r.edit.saved = r.source.Peek()
	r.bumpPane()
	if r.path.Peek() == "" && r.source.Peek() == "" {
		return
	}
	if first || keep == ModeEdit || keep == ModeSource {
		if !first && keep == ModeSource {
			r.setMode(ModeSource)
			return
		}
		r.setMode(ModeEdit)
		return
	}
	r.edit.mode = ModeRead
	r.clearLivePreview()
	r.bumpPane()
}

func (r *Reader) noteDisk() {
	path := r.path.Peek()
	if path == "" {
		r.edit.disk = doc.Disk{Encoding: doc.UTF8, Perm: 0o644}
		r.edit.diskRaw = [32]byte{}
		r.edit.ownHash = [32]byte{}
		return
	}
	_, disk, err := doc.LoadDisk(path)
	if err != nil {
		return
	}
	r.edit.disk = disk
	if raw, err := os.ReadFile(path); err == nil {
		r.edit.diskRaw = doc.HashBytes(raw)
	}
}

func (r *Reader) editReloaded() {
	if r.edit == nil {
		return
	}
	if r.editDirty() {
		r.raiseConflict()
		return
	}
	r.noteDisk()
	r.edit.saved = r.source.Peek()
	if r.edit.st != nil && r.edit.st.Buffer != nil {
		r.edit.st.Buffer.Reset(r.source.Peek())
	}
}

func (r *Reader) ToggleEdit() {
	r.ShowEdit()
}

func (r *Reader) ShowEdit() {
	if r.edit == nil {
		return
	}
	if r.edit.phase != phaseShow && r.edit.phase != phaseRecover {
		return
	}
	if r.edit.mode.editing() {
		r.edit.focusEdit = true
		r.bumpPane()
		return
	}
	if r.path.Peek() == "" && r.source.Peek() == "" && !r.edit.untitled {
		r.NewFile()
		return
	}
	r.setMode(ModeEdit)
}

func (r *Reader) ShowRead() {
	if r.edit == nil {
		return
	}
	if r.edit.phase != phaseShow && r.edit.phase != phaseRecover {
		return
	}
	if r.edit.mode == ModeRead {
		return
	}
	if r.edit.mode.showsEditor() {
		r.syncEditToSource()
	}
	r.setMode(ModeRead)
}

func (r *Reader) ToggleSource() {
	if r.edit == nil {
		return
	}
	if r.edit.mode == ModeSource {
		next := r.edit.beforeSource
		if next != ModeEdit && next != ModeRead {
			next = ModeEdit
		}
		r.setMode(next)
		return
	}
	r.edit.beforeSource = r.edit.mode
	if r.edit.mode.editing() {
		r.syncEditToSource()
	}
	r.setMode(ModeSource)
}

func (r *Reader) setMode(m Mode) {
	line := r.readingLine()
	r.edit.mode = m
	if m.showsEditor() {
		r.ensureEditor()
		r.edit.st.Bindings = r.editorBindings()
		r.applyEditorMode(theme.Of(theme.Parse(r.theme.Peek())), r.zoomOr1())
		r.edit.st.Refresh()
		r.edit.st.ScrollTo(line)
		r.edit.st.GoTo(editor.Pos{Line: line})
		// Refresh drops the live-preview replacements. Put them back after
		// the caret lands, or the edit view stays on raw Markdown.
		if r.edit.live != nil {
			r.edit.live.ready = false
		}
		r.applyEditorMode(theme.Of(theme.Parse(r.theme.Peek())), r.zoomOr1())
		r.edit.focusEdit = true
	} else {
		r.clearLivePreview()
		r.syncEditToSource()
		r.scrollToLine(line)
	}
	r.bumpPane()
	r.retitle()
}

func (r *Reader) readingLine() int {
	if r.edit != nil && r.edit.st != nil && r.edit.mode.showsEditor() {
		first, _ := r.edit.st.VisibleLines()
		return first
	}
	if line, ok := r.lineAtReadTop(); ok {
		return line
	}
	src := r.source.Peek()
	sec := r.section.Peek()
	if sec == "" {
		return 0
	}
	d := parseDoc(src)
	for _, h := range r.heads.Peek() {
		if h.Anchor != sec {
			continue
		}
		if h.Index > 0 && h.Index < d.Len() {
			return lineOfOffset(src, d.Block(h.Index).Start)
		}
	}
	return 0
}

// lineAtReadTop is the source line of the heading at the top of the read view.
// The outline section can lag behind the scroll position, so a mode switch
// follows the heading the reader can see.
func (r *Reader) lineAtReadTop() (int, bool) {
	heads := r.heads.Peek()
	if len(heads) == 0 {
		return 0, false
	}
	cur := heads[0]
	found := false
	limit := float32(96)
	if max := r.scroll.MaxY(); max > 0 && r.scroll.Y() >= max-2 {
		limit = 1e5
	}
	for _, h := range heads {
		el, ok := r.headBox[h.Index]
		if !ok || !el.Valid() {
			continue
		}
		found = true
		if el.Bounds().Y <= limit {
			cur = h
		}
	}
	if !found {
		return 0, false
	}
	src := r.source.Peek()
	d := parseDoc(src)
	if cur.Index <= 0 || cur.Index >= d.Len() {
		return 0, false
	}
	return lineOfOffset(src, d.Block(cur.Index).Start), true
}

func lineOfOffset(src string, off int) int {
	if off > len(src) {
		off = len(src)
	}
	n := 0
	for i := 0; i < off; i++ {
		if src[i] == '\n' {
			n++
		}
	}
	return n
}

func (r *Reader) scrollToLine(line int) {
	src := r.source.Peek()
	off := 0
	for i := 0; i < line && off < len(src); i++ {
		n := strings.IndexByte(src[off:], '\n')
		if n < 0 {
			break
		}
		off += n + 1
	}
	d := parseDoc(src)
	anchor := ""
	for i := 1; i < d.Len(); i++ {
		b := d.Block(i)
		if b.Kind == parser.Heading && b.Start <= off {
			anchor = headingAnchorAt(d, i)
		}
	}
	if anchor != "" && r.md != nil {
		r.md.ScrollToAnchor(anchor)
	}
}

func headingAnchorAt(d *parser.Document, index int) string {
	for _, h := range headingsOf(d) {
		if h.Index == index {
			return h.Anchor
		}
	}
	return ""
}

func headingsOf(d *parser.Document) []mdview.Heading {
	var out []mdview.Heading
	seen := map[string]int{}
	for i := 1; i < d.Len(); i++ {
		b := d.Block(i)
		if b.Kind != parser.Heading || b.Parent != 0 {
			continue
		}
		text := headingTextOf(d, i)
		slug := mdview.Slug(text)
		anchor := slug
		for _, taken := seen[anchor]; taken; _, taken = seen[anchor] {
			seen[slug]++
			anchor = slug + "-" + itoa(seen[slug])
		}
		seen[anchor] = 0
		out = append(out, mdview.Heading{Level: b.Level, Text: text, Anchor: anchor, Index: i})
	}
	return out
}

func headingTextOf(d *parser.Document, i int) string {
	var b strings.Builder
	ins := d.Inlines(i)
	for k := 0; k < len(ins); k++ {
		if ins[k].Text != "" {
			b.WriteString(ins[k].Text)
		}
		if ins[k].Next > k+1 {
			k = ins[k].Next - 1
		}
	}
	return strings.TrimSpace(b.String())
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [12]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}

func (r *Reader) ensureEditor() {
	if r.edit.st != nil && r.edit.st.Buffer != nil {
		return
	}
	src := r.source.Peek()
	buf := editor.NewBuffer(src)
	name := r.path.Peek()
	if name == "" {
		name = "untitled.md"
	}
	buf.SetLanguage(editor.LanguageFor(name))
	st := &editor.State{
		Buffer:          buf,
		SoftWrap:        true,
		ReadOnly:        r.edit.mode == ModeSource,
		LineNumbers:     editor.LineNumbersOn,
		Font:            editor.Font{Family: fonts.Mono, Size: theme.SizePanel},
		LineHeight:      1.5,
		NoScrollbars:    true,
		NoScrollPastEnd: true,
		Label:           "源码编辑器",
		Bindings:        r.editorBindings(),
	}
	buf.OnEdit(func(old, new editor.Snapshot, changes []editor.Change) {
		r.onEditorEdit()
	})
	r.edit.st = st
	r.edit.saved = src
}

func (r *Reader) editorBindings() []editor.Binding {
	out := []editor.Binding{
		{Mods: ui.Cmd, Key: ui.KeySlash, Command: editor.NoCommand},
		{Mods: ui.Cmd | ui.Shift, Key: ui.KeyL, Command: editor.NoCommand},
		{Mods: ui.Alt, Key: ui.KeyLeft, Command: editor.NoCommand},
		{Mods: ui.Alt, Key: ui.KeyRight, Command: editor.NoCommand},
	}
	if r.edit != nil {
		out = append(out, r.edit.extraBind...)
	}
	return out
}

func (r *Reader) onEditorEdit() {
	run := func() {
		if r.edit == nil || r.edit.st == nil {
			return
		}
		if r.edit.mode == ModeEdit {
			r.syncLivePreview(theme.Of(theme.Parse(r.theme.Peek())), r.zoomOr1())
		}
		r.bumpEdit()
		r.retitle()
		r.schedulePreview()
		r.writeDraft()
		if r.edit.autosave {
			r.autosaveNow()
		}
	}
	if r.post != nil {
		r.post(run)
		return
	}
	run()
}

func (r *Reader) currentEditSource() string {
	if r.edit != nil && r.edit.st != nil && r.edit.st.Buffer != nil {
		var buf bytes.Buffer
		_, _ = r.edit.st.Buffer.WriteTo(&buf)
		return buf.String()
	}
	return r.source.Peek()
}

func (r *Reader) syncEditToSource() {
	if r.edit == nil || r.edit.st == nil {
		return
	}
	src := r.currentEditSource()
	if src != r.source.Peek() {
		r.setSource(src)
		r.refreshHeadsFromSource()
	}
}

func (r *Reader) schedulePreview() {
	if r.edit == nil {
		return
	}
	r.edit.previewGen++
	if r.post == nil {
		r.flushPreview()
		return
	}
	if r.edit.preview != nil {
		r.edit.preview.Update(func(n int) int { return n + 1 })
	}
	r.bumpEdit()
}

func (r *Reader) flushDuePreview() {
	if r.edit == nil || r.edit.preview == nil {
		return
	}
	gen := r.edit.previewGen
	if gen == 0 {
		return
	}
	ui.Current().After(previewWait, func() {
		if r.edit != nil && r.edit.previewGen == gen {
			r.flushPreview()
		}
	})
}

func (r *Reader) flushPreview() {
	if r.edit == nil {
		return
	}
	src := r.currentEditSource()
	r.edit.previewSrc = src
	if src != r.source.Peek() {
		r.setSource(src)
		r.refreshHeadsFromSource()
	}
}

func (r *Reader) editFind() bool {
	if !r.editorVisible() || r.edit.st == nil {
		return false
	}
	r.edit.st.Run(editor.Find)
	return true
}

func (r *Reader) editCommands() []Command {
	cmds := []Command{
		{ID: "new", Label: "新建", Shortcut: "Ctrl+N", Mods: ui.Cmd, Key: ui.KeyN, Run: r.NewFile},
		{ID: "save", Label: "保存", Shortcut: "Ctrl+S", Mods: ui.Cmd, Key: ui.KeyS, Run: r.Save},
		{ID: "save-as", Label: "另存为", Shortcut: "Ctrl+Shift+S", Mods: ui.Cmd | ui.Shift, Key: ui.KeyS, Run: r.SaveAs},
		{ID: "read", Label: "只读", Run: r.ShowRead},
		{ID: "edit", Label: "编辑", Run: r.ShowEdit},
		{ID: "source", Label: "源码", Shortcut: "Ctrl+/", Mods: ui.Cmd, Key: ui.KeySlash, Run: r.ToggleSource},
		{ID: "autosave", Label: "自动保存", Run: r.ToggleAutosave},
	}
	if r.edit != nil {
		cmds = append(cmds, r.edit.extraCmd...)
	}
	return cmds
}

func (r *Reader) titleText() string {
	_ = r.editTick()
	name := brand.Name
	if r.edit != nil && r.edit.untitled {
		name = "未命名"
	} else if p := r.path.Get(); p != "" {
		name = filepath.Base(p)
	}
	if r.editDirty() {
		return "未保存 · " + name
	}
	return name
}

func (r *Reader) editTick() int {
	if r.edit == nil || r.edit.tick == nil {
		return 0
	}
	return r.edit.tick.Get()
}

func (r *Reader) NewFile() {
	if r.holdEditLeave(leaveNew, "", false, "", r.NewFile) {
		return
	}
	r.path.Set("")
	r.clearErr()
	r.dir = ""
	r.setSource("")
	r.heads.Set(nil)
	r.edit.untitled = true
	r.edit.saved = ""
	r.edit.st = nil
	r.edit.disk = doc.Disk{Encoding: doc.UTF8, Perm: 0o644}
	r.setMode(ModeEdit)
}

func (r *Reader) applyEditTitle() bool {
	if r.win == nil {
		return true
	}
	base := ""
	if r.edit != nil && r.edit.untitled {
		base = "未命名"
	} else if p := r.path.Peek(); p != "" {
		base = filepath.Base(p)
	}
	title := brand.WindowTitle(base)
	if r.editDirty() {
		title = "未保存 · " + title
	}
	r.win.SetTitle(title)
	return true
}

func (r *Reader) answerLeave(save bool, cancel bool) {
	if r.edit == nil || r.edit.phase != phaseLeave {
		return
	}
	if cancel {
		r.edit.phase = phaseShow
		r.edit.promptOpen.Set(false)
		r.edit.pending = nil
		r.edit.leave = leaveNone
		r.anchor.Set("")
		if r.tabs != nil {
			r.tabs.wantNew = false
		}
		r.bumpEdit()
		return
	}
	if save {
		if !r.saveCurrent() {
			return
		}
	} else {
		r.discardEdits()
	}
	r.finishLeave()
}

func (r *Reader) finishLeave() {
	if r.edit == nil || r.edit.phase != phaseLeave {
		return
	}
	next := r.edit.pending
	act := r.edit.leave
	r.edit.phase = phaseShow
	r.edit.promptOpen.Set(false)
	r.edit.pending = nil
	r.edit.leave = leaveNone
	r.leaveEditMode()
	r.bumpEdit()
	if act == leaveClose && r.win != nil {
		r.edit.allowClose = true
		r.win.Close()
		return
	}
	if next != nil {
		next()
	}
}

func (r *Reader) discardEdits() {
	if r.edit == nil {
		return
	}
	if r.edit.st != nil && r.edit.st.Buffer != nil {
		r.edit.st.Buffer.Reset(r.edit.saved)
	}
	r.setSource(r.edit.saved)
	r.deleteDraft()
}

func (r *Reader) RequestClose() bool {
	if r.edit != nil && r.edit.allowClose {
		r.edit.allowClose = false
		return true
	}
	if !r.editDirty() {
		r.writeDraft()
		return true
	}
	r.holdEditLeave(leaveClose, "", false, "", nil)
	return false
}

func (r *Reader) armEditClose() {
	if r.win == nil {
		return
	}
	r.win.OnClose(func(e *mygo.CloseEvent) {
		if !r.RequestClose() {
			e.PreventDefault()
		}
	})
}

func (r *Reader) refreshHeadsFromSource() {
	heads := headingsOf(parseDoc(r.source.Peek()))
	r.indexHeads(heads)
	r.heads.Set(heads)
}
