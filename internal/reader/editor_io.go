package reader

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"github.com/egoist/mygo"

	"mdreader/internal/doc"
)

type editPrefs struct {
	Autosave bool `json:"autosave"`
}

func (r *Reader) loadEditPrefs() {
	if r.edit == nil || !r.persist {
		return
	}
	dir := ConfigDir()
	if dir == "" {
		return
	}
	b, err := os.ReadFile(filepath.Join(dir, "editor.json"))
	if err != nil {
		return
	}
	var p editPrefs
	if json.Unmarshal(b, &p) == nil {
		r.edit.autosave = p.Autosave
	}
}

func (r *Reader) saveEditPrefs() {
	if r.edit == nil || !r.persist {
		return
	}
	dir := ConfigDir()
	if dir == "" {
		return
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return
	}
	b, err := json.MarshalIndent(editPrefs{Autosave: r.edit.autosave}, "", "  ")
	if err != nil {
		return
	}
	_ = doc.WriteReplace(filepath.Join(dir, "editor.json"), b, 0o644)
}

func (r *Reader) ToggleAutosave() {
	if r.edit == nil {
		return
	}
	r.edit.autosave = !r.edit.autosave
	r.saveEditPrefs()
	r.bumpEdit()
}

func (r *Reader) Autosave() bool {
	return r.edit != nil && r.edit.autosave
}

func (r *Reader) Save() {
	r.saveCurrent()
}

func (r *Reader) SaveAs() {
	if r.edit != nil && r.edit.pickSaveAs != nil {
		path, ok := r.edit.pickSaveAs()
		r.finishSaveAs(path, ok)
		return
	}
	go func() {
		path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
			Parent:  r.win,
			Title:   "另存为",
			Filters: []mygo.FileFilter{{Name: "Markdown", Extensions: []string{"md", "markdown", "mdown"}}},
		})
		ok := err == nil && path != ""
		run := func() { r.finishSaveAs(path, ok) }
		if r.post != nil {
			r.post(run)
			return
		}
		run()
	}()
}

func (r *Reader) finishSaveAs(path string, ok bool) {
	if !ok || path == "" {
		return
	}
	if !r.SaveTo(path) {
		return
	}
	if r.edit != nil && r.edit.phase == phaseLeave {
		r.finishLeave()
	}
}

func (r *Reader) SaveTo(path string) bool {
	if r.edit == nil {
		return false
	}
	if r.edit.st == nil {
		r.ensureEditor()
	}
	if r.edit.phase == phaseConflict || r.edit.phase == phaseCompare {
		r.raiseConflict()
		return false
	}
	if !r.diskStillOurs(path) {
		return false
	}
	src := r.currentEditSource()
	disk := r.edit.disk
	if disk.Encoding == "" {
		disk.Encoding = doc.UTF8
	}
	if disk.Perm == 0 {
		disk.Perm = 0o644
	}
	if err := doc.Save(path, src, disk); err != nil {
		if errors.Is(err, doc.ErrUnencodable) {
			r.setErr("无法保存：当前编码无法表示部分字符")
		} else {
			r.setErr("无法保存：" + err.Error())
		}
		return false
	}
	r.clearErr()
	if raw, err := os.ReadFile(path); err == nil {
		r.edit.ownHash = doc.HashBytes(raw)
		r.edit.diskRaw = r.edit.ownHash
	}
	if info, err := os.Stat(path); err == nil {
		r.modTime, r.modSize = info.ModTime(), info.Size()
	}
	if r.edit.st != nil && r.edit.st.Buffer != nil {
		r.edit.st.Buffer.MarkSaved()
	}
	r.edit.saved = src
	r.setSource(src)
	opened := r.path.Peek() == "" || !samePath(r.path.Peek(), path)
	r.path.Set(path)
	r.dir = filepath.Dir(path)
	r.edit.untitled = false
	r.edit.diskGone = false
	r.edit.diskGoneKept = false
	r.noteDisk()
	r.noteFileID(path)
	r.last = path
	if r.persist {
		r.recent.Set(ExistingRecent(PushRecent(r.recent.Peek(), path)))
		r.save()
	}
	if opened {
		r.history.Push(path)
		r.nav.Update(func(n int) int { return n + 1 })
		if r.rootDir == "" || !insideRoot(r.rootDir, path) {
			r.setRoot(r.dir)
		}
		r.rebuildFiles()
	}
	r.deleteDraft()
	r.editStamp()
	r.bumpEdit()
	r.retitle()
	if r.refresh != nil {
		r.refresh()
	}
	return true
}

func (r *Reader) saveCurrent() bool {
	if r.edit == nil {
		return false
	}
	if r.path.Peek() == "" {
		if r.win == nil && (r.edit.pickSaveAs == nil) {
			r.setErr("请先另存为")
			return false
		}
		r.SaveAs()
		return false
	}
	return r.SaveTo(r.path.Peek())
}

func (r *Reader) autosaveNow() {
	if r.edit == nil || !r.edit.autosave || !r.editDirty() {
		return
	}
	if r.edit.phase == phaseConflict || r.edit.phase == phaseCompare {
		return
	}
	if r.path.Peek() == "" {
		return
	}
	r.SaveTo(r.path.Peek())
}

func draftDir() string {
	dir := ConfigDir()
	if dir == "" {
		return ""
	}
	return filepath.Join(dir, "drafts")
}

func draftPath(docPath string) string {
	dir := draftDir()
	if dir == "" {
		return ""
	}
	name := "untitled.json"
	if docPath != "" {
		sum := doc.HashBytes([]byte(cleanPath(docPath)))
		name = filepath.Base(docPath) + "-" + hex.EncodeToString(sum[:8]) + ".json"
	}
	return filepath.Join(dir, name)
}

func (r *Reader) writeDraft() {
	if r.edit == nil || !r.persist || !r.editDirty() {
		return
	}
	path := draftPath(r.path.Peek())
	if path == "" {
		return
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return
	}
	d := draft{
		Path:     r.path.Peek(),
		Source:   r.currentEditSource(),
		Encoding: string(r.edit.disk.Encoding),
		BOM:      r.edit.disk.BOM,
	}
	b, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		return
	}
	_ = doc.WriteReplace(path, b, 0o644)
}

func (r *Reader) deleteDraft() {
	if r.edit == nil || !r.persist {
		return
	}
	path := draftPath(r.path.Peek())
	if path != "" {
		_ = os.Remove(path)
	}
	if r.edit.untitled {
		_ = os.Remove(draftPath(""))
	}
}

func (r *Reader) offerDrafts() {
	if r.edit == nil || !r.persist {
		return
	}
	dir := draftDir()
	if dir == "" {
		return
	}
	ents, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	var drafts []draft
	for _, e := range ents {
		if e.IsDir() {
			continue
		}
		b, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			continue
		}
		var d draft
		if json.Unmarshal(b, &d) != nil {
			continue
		}
		if d.Path == "" && d.Source == "" && d.Encoding == "" {
			continue
		}
		drafts = append(drafts, d)
	}
	if len(drafts) == 0 {
		return
	}
	r.edit.drafts = drafts
	r.edit.draft = drafts[0]
	r.edit.phase = phaseRecover
	r.edit.recoverOpen.Set(true)
	r.bumpEdit()
}

func (r *Reader) restoreDraft() {
	if r.edit == nil || r.edit.phase != phaseRecover {
		return
	}
	d := r.edit.draft
	if len(r.edit.drafts) > 0 {
		r.edit.drafts = r.edit.drafts[1:]
	}
	r.edit.recoverOpen.Set(false)
	r.edit.phase = phaseShow
	r.discardEdits()
	saved := ""
	if d.Path != "" {
		if _, err := os.Stat(d.Path); err == nil {
			r.Open(d.Path, false)
			saved = r.edit.saved
		} else {
			r.path.Set(d.Path)
			r.dir = filepath.Dir(d.Path)
			r.edit.untitled = false
		}
	} else {
		r.edit.untitled = true
		r.path.Set("")
	}
	r.edit.st = nil
	r.setSource(d.Source)
	if d.Encoding != "" {
		r.edit.disk.Encoding = doc.Encoding(d.Encoding)
		r.edit.disk.BOM = d.BOM
	}
	r.setMode(ModeEdit)
	r.edit.saved = saved
	if r.edit.st != nil && r.edit.st.Buffer != nil {
		r.edit.st.Buffer.Reset(saved)
		r.edit.st.Buffer.Set(d.Source)
	}
	r.bumpEdit()
}

func (r *Reader) discardDraft() {
	if r.edit == nil {
		return
	}
	if r.persist {
		_ = os.Remove(draftPath(r.edit.draft.Path))
	}
	if len(r.edit.drafts) > 0 {
		r.edit.drafts = r.edit.drafts[1:]
	}
	if len(r.edit.drafts) > 0 {
		r.edit.draft = r.edit.drafts[0]
		r.bumpEdit()
		return
	}
	r.edit.recoverOpen.Set(false)
	r.edit.phase = phaseShow
	r.bumpEdit()
}

func (r *Reader) editBeforeDisk() bool {
	if r.edit == nil {
		return false
	}
	if r.edit.autosave {
		r.autosaveNow()
	}
	if r.editDirty() {
		r.writeDraft()
	}
	if !r.editDirty() && r.edit.phase != phaseConflict && r.edit.phase != phaseCompare {
		return false
	}
	r.rebuildFiles()
	r.dropMissingRecent()
	path := r.path.Peek()
	if path == "" {
		return true
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		if r.edit.diskGoneKept {
			return true
		}
		r.edit.diskGone = true
		r.edit.diskText = ""
		r.raiseConflict()
		return true
	}
	sum := doc.HashBytes(raw)
	if sum == r.edit.ownHash || sum == r.edit.diskRaw {
		r.edit.diskGoneKept = false
		return true
	}
	src, _, _, err := doc.DecodeBOM(raw)
	if err != nil {
		r.raiseConflict()
		return true
	}
	if src == r.currentEditSource() || src == r.edit.saved {
		r.edit.diskRaw = sum
		r.edit.diskGoneKept = false
		return true
	}
	r.edit.diskGone = false
	r.edit.diskGoneKept = false
	r.edit.diskText = src
	r.edit.diskRaw = sum
	r.raiseConflict()
	return true
}

func (r *Reader) raiseConflict() {
	if r.edit == nil {
		return
	}
	r.edit.phase = phaseConflict
	r.edit.conflictOpen.Set(true)
	r.setErr("文件已在外部更改，未保存的修改仍在")
	r.bumpEdit()
}

func (r *Reader) keepMine() {
	if r.edit == nil {
		return
	}
	r.edit.phase = phaseShow
	r.edit.conflictOpen.Set(false)
	r.edit.compareOpen.Set(false)
	if path := r.path.Peek(); path != "" {
		if raw, err := os.ReadFile(path); err == nil {
			r.edit.diskRaw = doc.HashBytes(raw)
			r.edit.diskGone = false
			r.edit.diskGoneKept = false
		} else if os.IsNotExist(err) {
			r.edit.diskGone = true
			r.edit.diskGoneKept = true
		}
	}
	r.clearErr()
	r.bumpEdit()
}

func (r *Reader) useDisk() {
	if r.edit == nil {
		return
	}
	r.edit.phase = phaseShow
	r.edit.conflictOpen.Set(false)
	r.edit.compareOpen.Set(false)
	if r.edit.diskGone {
		r.discardEdits()
		r.setDiskErr(os.ErrNotExist)
		r.bumpEdit()
		return
	}
	if r.edit.st != nil && r.edit.st.Buffer != nil {
		r.edit.st.Buffer.MarkSaved()
	}
	r.edit.st = nil
	r.Reload(true)
	r.edit.saved = r.source.Peek()
	r.noteDisk()
	r.deleteDraft()
	r.clearErr()
	r.bumpEdit()
}

func (r *Reader) diskStillOurs(path string) bool {
	if r.edit == nil || path == "" || r.path.Peek() == "" || !samePath(path, r.path.Peek()) {
		return true
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) && r.editDirty() {
			if r.edit.diskGoneKept {
				return true
			}
			r.edit.diskGone = true
			r.edit.diskText = ""
			r.raiseConflict()
			return false
		}
		return true
	}
	sum := doc.HashBytes(raw)
	if sum == r.edit.ownHash || sum == r.edit.diskRaw {
		return true
	}
	src, _, _, err := doc.DecodeBOM(raw)
	if err != nil {
		r.raiseConflict()
		return false
	}
	if src == r.currentEditSource() || src == r.edit.saved {
		r.edit.diskRaw = sum
		return true
	}
	r.edit.diskGone = false
	r.edit.diskText = src
	r.edit.diskRaw = sum
	r.raiseConflict()
	return false
}

func (r *Reader) showCompare() {
	if r.edit == nil {
		return
	}
	r.edit.phase = phaseCompare
	r.edit.compareOpen.Set(true)
	r.bumpEdit()
}

func (r *Reader) hideCompare() {
	if r.edit == nil {
		return
	}
	r.edit.compareOpen.Set(false)
	r.edit.phase = phaseConflict
	r.bumpEdit()
}

func (r *Reader) editStamp() {
	path := r.path.Peek()
	if path == "" {
		return
	}
	if info, err := os.Stat(path); err == nil {
		r.modTime, r.modSize = info.ModTime(), info.Size()
	}
}
