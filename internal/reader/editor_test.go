package reader

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	_ "github.com/egoist/mygo/locales/zh-Hans"
	"github.com/egoist/mygo/ui"
	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/transform"

	"mdreader/internal/doc"
)

func TestEditorReadOnlyUntilToggle(t *testing.T) {
	r, tt, path := openEditorDoc(t, "# 只读\n\n正文\n")
	if r.Mode() != ModeEdit {
		t.Fatalf("mode %s", r.Mode())
	}
	if err := tt.Click("只读"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if r.Mode() != ModeRead {
		t.Fatalf("mode %s", r.Mode())
	}
	tt.Type("改")
	if r.source.Peek() != "# 只读\n\n正文\n" {
		t.Fatalf("read mode edited: %q", r.source.Peek())
	}
	enterEdit(t, tt)
	if r.Mode() != ModeEdit {
		t.Fatalf("mode %s", r.Mode())
	}
	if r.EditorState() == nil {
		t.Fatal("editor state missing")
	}
	tt.Type("改")
	if !r.Dirty() {
		t.Fatal("edit not dirty")
	}
	if !strings.Contains(r.currentEditSource(), "改") {
		t.Fatalf("typed text missing: %q", r.currentEditSource())
	}
	if !tt.HasText("未保存") {
		t.Fatalf("dirty marker missing: %q", tt.Texts())
	}
	got, err := os.ReadFile(path)
	if err != nil || string(got) != "# 只读\n\n正文\n" {
		t.Fatalf("disk changed before save: %q %v", got, err)
	}
}

func TestCtrlEDoesNotSwitchMode(t *testing.T) {
	r, tt, _ := openEditorDoc(t, "# 编辑\n\n正文\n")
	if r.Mode() != ModeEdit {
		t.Fatalf("mode %s", r.Mode())
	}
	tt.Key(ui.Cmd, ui.KeyE)
	tt.Frame()
	if r.Mode() != ModeEdit {
		t.Fatalf("Ctrl+E left edit: %s", r.Mode())
	}
	if err := tt.Click("只读"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if r.Mode() != ModeRead {
		t.Fatalf("mode %s", r.Mode())
	}
	tt.Key(ui.Cmd, ui.KeyE)
	tt.Frame()
	if r.Mode() != ModeRead {
		t.Fatalf("Ctrl+E left read: %s", r.Mode())
	}
}

func TestEditorSourceViewStaysReadOnly(t *testing.T) {
	r, tt, _ := openEditorDoc(t, "# 源码\n\n一段\n")
	tt.Key(ui.Cmd, ui.KeySlash)
	tt.Frame()
	if r.Mode() != ModeSource {
		t.Fatalf("mode %s", r.Mode())
	}
	tt.Type("x")
	if r.Dirty() || r.currentEditSource() != "# 源码\n\n一段\n" {
		t.Fatalf("source view edited: dirty=%v src=%q", r.Dirty(), r.currentEditSource())
	}
	tt.Key(ui.Cmd, ui.KeySlash)
	tt.Frame()
	if r.Mode() != ModeEdit {
		t.Fatalf("back to edit: %s", r.Mode())
	}
}

func TestEditorCaretFollowsReadingSection(t *testing.T) {
	var body strings.Builder
	body.WriteString("# 第一章\n\n")
	for i := 0; i < 30; i++ {
		body.WriteString("上文\n\n")
	}
	body.WriteString("# 第二章\n\n下文\n")
	r, tt, _ := openEditorDoc(t, body.String())
	r.ShowRead()
	tt.Frame()
	tt.Frame()
	if err := tt.Click("第二章"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Advance(20 * time.Millisecond)
	tt.Frame()
	enterEdit(t, tt)
	st := r.EditorState()
	if st == nil || st.Buffer == nil {
		t.Fatal("editor missing")
	}
	line := st.Buffer.Pos(st.Selection().Head).Line
	if line < 60 {
		t.Fatalf("caret line %d, want the second heading", line)
	}
}

func TestModeSwitchKeepsTheTopOfTheDocument(t *testing.T) {
	var body strings.Builder
	body.WriteString("# 开头\n\n")
	for i := 0; i < 24; i++ {
		body.WriteString("段落\n\n")
	}
	body.WriteString("## 中间\n\n")
	for i := 0; i < 24; i++ {
		body.WriteString("后文\n\n")
	}
	body.WriteString("## 结尾\n\n最后一段\n")
	r, tt, _ := openEditorDoc(t, body.String())
	if r.Mode() != ModeEdit {
		t.Fatalf("mode %s", r.Mode())
	}
	st := r.EditorState()
	if st == nil {
		t.Fatal("editor missing")
	}
	if first, _ := st.VisibleLines(); first > 1 {
		t.Fatalf("opened at line %d, want the top", first)
	}
	if err := tt.Click("只读"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	r.scroll.ScrollTo(0, r.scroll.MaxY())
	tt.Frame()
	tt.Frame()
	r.scroll.ScrollTo(0, 0)
	tt.Frame()
	tt.Frame()
	if sec := r.section.Peek(); sec != "开头" {
		t.Fatalf("section %q after returning to the top", sec)
	}
	enterEdit(t, tt)
	st = r.EditorState()
	if st == nil {
		t.Fatal("editor missing after switch")
	}
	first, _ := st.VisibleLines()
	if first > 1 {
		t.Fatalf("edit view jumped to line %d", first)
	}
}

func TestEditorUndoClipboardIMEAndFind(t *testing.T) {
	r, tt, _ := openEditorDoc(t, "hello\n")
	enterEdit(t, tt)
	tt.Type("A")
	if !strings.Contains(r.currentEditSource(), "A") {
		t.Fatalf("type failed: %q", r.currentEditSource())
	}
	tt.Key(ui.Cmd, ui.KeyZ)
	tt.Frame()
	if strings.Contains(r.currentEditSource(), "A") {
		t.Fatalf("undo failed: %q", r.currentEditSource())
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Key(ui.Cmd, ui.KeyC)
	if tt.Clipboard() == "" {
		t.Fatal("copy empty")
	}
	tt.Key(0, ui.KeyEnd)
	tt.Key(ui.Cmd, ui.KeyV)
	tt.Frame()
	if strings.Count(r.currentEditSource(), "hello") < 2 {
		t.Fatalf("paste failed: %q clip=%q", r.currentEditSource(), tt.Clipboard())
	}
	tt.Compose("ni", 2)
	tt.Type("你")
	if !strings.Contains(r.currentEditSource(), "你") {
		t.Fatalf("ime failed: %q", r.currentEditSource())
	}
	tt.Key(ui.Cmd, ui.KeyF)
	tt.Frame()
	if r.finding.Peek() {
		t.Fatal("reader find opened while editing")
	}
	if !tt.HasText("查找") {
		t.Fatalf("editor find missing: %q", tt.Texts())
	}
}

func TestEditorSaveKeepsCRLFAndAsksBeforeLeave(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.md")
	b := filepath.Join(dir, "b.md")
	if err := os.WriteFile(a, []byte("# A\r\n\r\nbody\r\n"), 0o640); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b, []byte("# B\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("MDREADER_CONFIG", t.TempDir())
	r := New(Options{Path: a, Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 1100, 760)
	t.Cleanup(tt.Close)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	enterEdit(t, tt)
	tt.Type("!")
	r.Open(b, false)
	tt.Frame()
	if !tt.HasText("保存修改？") {
		t.Fatalf("leave prompt missing: %q", tt.Texts())
	}
	if err := tt.Click("取消"); err != nil {
		t.Fatal(err)
	}
	if !samePath(r.path.Peek(), a) {
		t.Fatalf("cancel left the file: %q", r.path.Peek())
	}
	r.Save()
	got, err := os.ReadFile(a)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(got, []byte("\r\n")) || bytes.Contains(bytes.ReplaceAll(got, []byte("\r\n"), nil), []byte("\n")) {
		t.Fatalf("line endings changed: %q", got)
	}
	info, err := os.Stat(a)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o640 {
		t.Fatalf("perm %o", info.Mode().Perm())
	}
	if r.Dirty() {
		t.Fatal("still dirty after save")
	}
	r.Open(b, false)
	tt.Frame()
	if !samePath(r.path.Peek(), b) {
		t.Fatalf("clean open blocked: %q", r.path.Peek())
	}
}

func TestEditorDiscardLeaveAndDropPrompt(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.md")
	b := filepath.Join(dir, "b.md")
	if err := os.WriteFile(a, []byte("# A\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b, []byte("# Dropped\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("MDREADER_CONFIG", t.TempDir())
	r := New(Options{Path: a, Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 1100, 760)
	t.Cleanup(tt.Close)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	enterEdit(t, tt)
	tt.Type("x")
	if !tt.DropFiles(ui.Point{X: 500, Y: 300}, b) {
		t.Fatal("drop rejected")
	}
	tt.Frame()
	if !tt.HasText("保存修改？") {
		t.Fatalf("drop prompt missing: %q", tt.Texts())
	}
	if err := tt.Click("不保存"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !samePath(r.path.Peek(), b) || !tt.HasText("Dropped") {
		t.Fatalf("discard drop failed: path=%q texts=%q", r.path.Peek(), tt.Texts())
	}
	got, err := os.ReadFile(a)
	if err != nil || string(got) != "# A\n" {
		t.Fatalf("discard wrote disk: %q %v", got, err)
	}
}

func TestEditorCloseAndBackAskWhenDirty(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.md")
	b := filepath.Join(dir, "b.md")
	if err := os.WriteFile(a, []byte("# A\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b, []byte("# B\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("MDREADER_CONFIG", t.TempDir())
	r := New(Options{Path: a, Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 1100, 760)
	t.Cleanup(tt.Close)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	r.Open(b, false)
	tt.Frame()
	enterEdit(t, tt)
	tt.Type("z")
	r.Back()
	tt.Frame()
	if !tt.HasText("保存修改？") {
		t.Fatalf("back prompt missing: %q", tt.Texts())
	}
	if err := tt.Click("取消"); err != nil {
		t.Fatal(err)
	}
	if r.RequestClose() {
		t.Fatal("close allowed while dirty")
	}
	tt.Frame()
	if !tt.HasText("保存修改？") {
		t.Fatalf("close prompt missing: %q", tt.Texts())
	}
}

func TestEditorConflictKeepsDirtyBuffer(t *testing.T) {
	r, tt, path := openEditorDoc(t, "# 原文\n")
	enterEdit(t, tt)
	tt.Type("改")
	if err := os.WriteFile(path, []byte("# 外部\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	tt.Advance(500 * time.Millisecond)
	tt.Frame()
	if !tt.HasText("文件已更改") {
		t.Fatalf("conflict missing: %q err=%q", tt.Texts(), r.errText.Peek())
	}
	if r.SaveTo(path) {
		t.Fatal("save overwrote external change")
	}
	got, err := os.ReadFile(path)
	if err != nil || string(got) != "# 外部\n" {
		t.Fatalf("disk overwritten: %q %v", got, err)
	}
	if err := tt.Click("比较"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("我的修改") || !tt.HasText("磁盘版本") {
		t.Fatalf("compare missing: %q", tt.Texts())
	}
	if err := tt.Click("使用磁盘版本"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if r.Dirty() || !strings.Contains(r.source.Peek(), "外部") {
		t.Fatalf("disk version not loaded: dirty=%v src=%q", r.Dirty(), r.source.Peek())
	}
}

func TestEditorOwnSaveDoesNotConflict(t *testing.T) {
	r, tt, path := openEditorDoc(t, "# 自己\n")
	enterEdit(t, tt)
	tt.Type("写")
	if !r.SaveTo(path) {
		t.Fatalf("save failed: %q", r.errText.Peek())
	}
	tt.Advance(500 * time.Millisecond)
	tt.Frame()
	if tt.HasText("文件已更改") {
		t.Fatalf("own write raised conflict: %q", tt.Texts())
	}
}

func TestEditorRefusesGB18030Loss(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "gb.md")
	raw, _, err := transform.Bytes(simplifiedchinese.GB18030.NewEncoder(), []byte("你好\n"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("MDREADER_CONFIG", t.TempDir())
	r := New(Options{Path: path, Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 1100, 760)
	t.Cleanup(tt.Close)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	enterEdit(t, tt)
	st := r.EditorState()
	st.Buffer.Set("你好世界\n")
	tt.Frame()
	if !r.SaveTo(path) {
		t.Fatalf("gb18030 save failed: %q", r.errText.Peek())
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if utf8.Valid(got) {
		t.Fatalf("saved as utf-8: %q", got)
	}
	back, _, err := transform.Bytes(simplifiedchinese.GB18030.NewDecoder(), got)
	if err != nil || string(back) != "你好世界\n" {
		t.Fatalf("gb18030 roundtrip %q %v", back, err)
	}
}

func TestEditorDraftRecoveryAndAutosavePref(t *testing.T) {
	cfg := t.TempDir()
	t.Setenv("MDREADER_CONFIG", cfg)
	dir := t.TempDir()
	path := filepath.Join(dir, "draft.md")
	if err := os.WriteFile(path, []byte("# 草稿\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: path, Persist: true})
	tt := ui.NewTester(r.View, 1100, 760)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if r.Autosave() {
		t.Fatal("autosave on by default")
	}
	enterEdit(t, tt)
	tt.Type("稿")
	r.Close()
	tt.Close()

	restored := New(Options{Persist: true})
	t.Cleanup(restored.Close)
	rt := ui.NewTester(restored.View, 1100, 760)
	t.Cleanup(rt.Close)
	rt.SetLocale("zh-Hans")
	rt.Frame()
	if !rt.HasText("恢复未保存的草稿") {
		t.Fatalf("recover missing: %q", rt.Texts())
	}
	if err := rt.Click("恢复"); err != nil {
		t.Fatal(err)
	}
	rt.Frame()
	if restored.Mode() != ModeEdit || !strings.Contains(restored.currentEditSource(), "稿") {
		t.Fatalf("draft not restored: mode=%s src=%q", restored.Mode(), restored.currentEditSource())
	}

	r2, tt2, path2 := openEditorDoc(t, "# 自动\n")
	r2.ToggleAutosave()
	if !r2.Autosave() {
		t.Fatal("autosave toggle failed")
	}
	enterEdit(t, tt2)
	tt2.Type("存")
	tt2.Frame()
	got, err := os.ReadFile(path2)
	if err != nil || !strings.Contains(string(got), "存") {
		t.Fatalf("autosave missed: %q %v dirty=%v", got, err, r2.Dirty())
	}
}

func TestEditorSplitRemoved(t *testing.T) {
	r, tt, _ := openEditorDoc(t, "# 预览标题\n\n一段文字\n")
	for _, c := range r.ExportedCommands() {
		if c.ID == "split" {
			t.Fatalf("unexpected split command: %+v", c)
		}
	}
	tt.Key(ui.Cmd|ui.Shift, ui.KeyV)
	tt.Frame()
	if r.Mode() != ModeEdit {
		t.Fatalf("expected ModeEdit after Ctrl+Shift+V, got %s", r.Mode())
	}
	enterEdit(t, tt)
	if r.Mode() != ModeEdit {
		t.Fatalf("expected ModeEdit, got %s", r.Mode())
	}
	tt.Type("新")
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if !strings.Contains(r.source.Peek(), "新") {
		t.Fatalf("preview source stale: %q", r.source.Peek())
	}
}

func TestEditorNewFileAndSeam(t *testing.T) {
	t.Setenv("MDREADER_CONFIG", t.TempDir())
	r := New(Options{Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 1100, 760)
	t.Cleanup(tt.Close)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyN)
	tt.Frame()
	tt.Advance(20 * time.Millisecond)
	tt.Frame()
	if r.Mode() != ModeEdit || !tt.HasText("未命名") {
		t.Fatalf("new file: mode=%s texts=%q", r.Mode(), tt.Texts())
	}
	var ran bool
	r.AddEditorCommand(Command{ID: "probe", Label: "探针", Run: func() { ran = true }})
	found := false
	for _, c := range r.ExportedCommands() {
		if c.ID == "probe" {
			found = true
			c.Run()
		}
	}
	if !found || !ran {
		t.Fatal("editor command seam missing")
	}
	if r.EditorState() == nil {
		t.Fatal("editor state seam missing")
	}
}

func TestEditorSidebarShortcutWhileEditing(t *testing.T) {
	r, tt, _ := openEditorDoc(t, "# 键位\n")
	enterEdit(t, tt)
	left := r.left.Peek()
	tt.Key(ui.Cmd|ui.Shift, ui.KeyL)
	tt.Frame()
	if r.left.Peek() == left && r.right.Peek() {
		t.Fatal("Ctrl+Shift+L stayed inside the editor")
	}
	if r.left.Peek() || r.right.Peek() {
		t.Fatalf("sidebar still open: left=%v right=%v", r.left.Peek(), r.right.Peek())
	}
}

func TestEditorKeepMineAfterDeleteStaysDismissed(t *testing.T) {
	r, tt, path := openEditorDoc(t, "# 原文\n")
	enterEdit(t, tt)
	tt.Type("改")
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	tt.Advance(500 * time.Millisecond)
	tt.Frame()
	if !tt.HasText("文件已更改") || !tt.HasText("磁盘上的文件已被删除") {
		t.Fatalf("delete conflict missing: %q", tt.Texts())
	}
	if err := tt.Click("保留我的修改"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Advance(500 * time.Millisecond)
	tt.Frame()
	if tt.HasText("文件已更改") || tt.HasText("磁盘上的文件已被删除") {
		t.Fatalf("keep mine reopened delete conflict: %q err=%q", tt.Texts(), r.errText.Peek())
	}
	if !r.Dirty() || !strings.Contains(r.currentEditSource(), "改") {
		t.Fatalf("kept edits lost: dirty=%v src=%q", r.Dirty(), r.currentEditSource())
	}
	if !r.SaveTo(path) {
		t.Fatalf("save after keep mine failed: %q", r.errText.Peek())
	}
	got, err := os.ReadFile(path)
	if err != nil || !strings.Contains(string(got), "改") {
		t.Fatalf("recreated file %q %v", got, err)
	}
}

func TestEditorUntitledLeaveSaveContinues(t *testing.T) {
	dir := t.TempDir()
	saved := filepath.Join(dir, "untitled.md")
	other := filepath.Join(dir, "other.md")
	if err := os.WriteFile(other, []byte("# 另一份\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("MDREADER_CONFIG", t.TempDir())
	r := New(Options{Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 1100, 760)
	t.Cleanup(tt.Close)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyN)
	tt.Frame()
	tt.Advance(20 * time.Millisecond)
	tt.Frame()
	tt.Type("草稿文字")
	r.Open(other, false)
	tt.Frame()
	if !tt.HasText("保存修改？") {
		t.Fatalf("leave prompt missing: %q", tt.Texts())
	}
	r.edit.pickSaveAs = func() (string, bool) { return "", false }
	if err := tt.Click("保存"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("保存修改？") {
		t.Fatalf("cancel save as closed the prompt: %q", tt.Texts())
	}
	if !strings.Contains(r.currentEditSource(), "草稿文字") {
		t.Fatalf("cancel save as lost text: %q", r.currentEditSource())
	}
	if samePath(r.path.Peek(), other) {
		t.Fatal("cancel save as left the untitled document")
	}
	r.edit.pickSaveAs = func() (string, bool) { return saved, true }
	if err := tt.Click("保存"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if tt.HasText("保存修改？") {
		t.Fatalf("leave prompt stayed after save as: %q", tt.Texts())
	}
	r.ShowRead()
	tt.Frame()
	if !samePath(r.path.Peek(), other) || !tt.HasText("另一份") {
		t.Fatalf("leave did not continue: path=%q texts=%q", r.path.Peek(), tt.Texts())
	}
	got, err := os.ReadFile(saved)
	if err != nil || !strings.Contains(string(got), "草稿文字") {
		t.Fatalf("save as missing: %q %v", got, err)
	}
}

func TestEditorEmptyDraftIsOffered(t *testing.T) {
	cfg := t.TempDir()
	t.Setenv("MDREADER_CONFIG", cfg)
	dir := t.TempDir()
	path := filepath.Join(dir, "empty.md")
	if err := os.WriteFile(path, []byte("# 还在磁盘上\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: path, Persist: true})
	tt := ui.NewTester(r.View, 1100, 760)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	enterEdit(t, tt)
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Key(0, ui.KeyDelete)
	tt.Frame()
	if r.currentEditSource() != "" {
		t.Fatalf("text not cleared: %q", r.currentEditSource())
	}
	r.Close()
	tt.Close()

	restored := New(Options{Persist: true})
	t.Cleanup(restored.Close)
	rt := ui.NewTester(restored.View, 1100, 760)
	t.Cleanup(rt.Close)
	rt.SetLocale("zh-Hans")
	rt.Frame()
	if !rt.HasText("恢复未保存的草稿") {
		t.Fatalf("empty draft not offered: %q src=%q", rt.Texts(), restored.source.Peek())
	}
	if err := rt.Click("恢复"); err != nil {
		t.Fatal(err)
	}
	rt.Frame()
	if restored.currentEditSource() != "" {
		t.Fatalf("empty draft not restored: %q", restored.currentEditSource())
	}
	got, err := os.ReadFile(path)
	if err != nil || string(got) != "# 还在磁盘上\n" {
		t.Fatalf("disk overwritten by restore: %q %v", got, err)
	}
}

func openEditorDoc(t *testing.T, src string) (*Reader, *ui.Tester, string) {
	t.Helper()
	t.Setenv("MDREADER_CONFIG", t.TempDir())
	dir := t.TempDir()
	path := filepath.Join(dir, "note.md")
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Path: path, Persist: false})
	t.Cleanup(r.Close)
	tt := ui.NewTester(r.View, 1100, 760)
	t.Cleanup(tt.Close)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Advance(20 * time.Millisecond)
	tt.Frame()
	return r, tt, path
}

func enterEdit(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if err := tt.Click("编辑"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Advance(20 * time.Millisecond)
	tt.Frame()
}

func enterEditKeep(t *testing.T, tt *ui.Tester) {
	t.Helper()
	tt.Frame()
	tt.Advance(20 * time.Millisecond)
	tt.Frame()
}

func TestRestoreDraftKeepsDiskBaselineAndDirty(t *testing.T) {
	cfg := t.TempDir()
	t.Setenv("MDREADER_CONFIG", cfg)
	dir := t.TempDir()
	path := filepath.Join(dir, "note.md")
	const diskText = "# 磁盘原文\n"
	const draftText = "# 草稿修改\n"
	if err := os.WriteFile(path, []byte(diskText), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(draftPath(path)), 0o755); err != nil {
		t.Fatal(err)
	}
	b, err := json.Marshal(draft{Path: path, Source: draftText, Encoding: string(doc.UTF8)})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(draftPath(path), b, 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Options{Persist: true})
	t.Cleanup(r.Close)
	if r.edit.phase != phaseRecover {
		t.Fatalf("expected recovery prompt, got phase %v", r.edit.phase)
	}
	r.restoreDraft()
	if !r.editDirty() {
		t.Fatal("restored draft should be marked dirty")
	}
	if r.edit.saved != diskText {
		t.Fatalf("saved baseline = %q, want %q", r.edit.saved, diskText)
	}
	if len(r.edit.drafts) != 0 {
		t.Fatalf("expected restored draft to be popped, left %d", len(r.edit.drafts))
	}
	r.discardEdits()
	if r.source.Peek() != diskText {
		t.Fatalf("discardEdits restored %q, want %q", r.source.Peek(), diskText)
	}
}
