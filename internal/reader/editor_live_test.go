package reader

import (
	"strings"
	"sync/atomic"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"mdreader/internal/theme"
)

func TestLivePreviewModeEditAndSource(t *testing.T) {
	src := "# 标题\n\n普通 **加粗** 和 `code` 文本\n"
	r, tt, _ := openEditorDoc(t, src)
	enterEdit(t, tt)

	if r.edit.st.LineNumbers != editor.LineNumbersOff {
		t.Fatalf("ModeEdit LineNumbers = %v, want LineNumbersOff", r.edit.st.LineNumbers)
	}
	spec := theme.Of(theme.Light)
	if r.edit.st.Font.Family != spec.Font || r.edit.st.Font.Size != theme.SizeBody {
		t.Fatalf("ModeEdit Font = %+v, want family=%q size=%v", r.edit.st.Font, spec.Font, theme.SizeBody)
	}
	if r.edit.live == nil || len(r.edit.live.data.styles) == 0 {
		t.Fatalf("expected heading line style in ModeEdit")
	}

	// Switch to ModeSource: clears live preview and turns line numbers back on.
	tt.Key(ui.Cmd, ui.KeySlash)
	tt.Frame()
	if r.Mode() != ModeSource {
		t.Fatalf("expected ModeSource, got %s", r.Mode())
	}
	if r.edit.st.LineNumbers != editor.LineNumbersOn {
		t.Fatalf("ModeSource LineNumbers = %v, want LineNumbersOn", r.edit.st.LineNumbers)
	}
	if r.edit.live == nil || r.edit.live.mode != ModeSource {
		t.Fatalf("expected cleared live preview in ModeSource")
	}
}

func TestLivePreviewReturnsAfterReadMode(t *testing.T) {
	src := "# Title\n\nSome **bold** text\n"
	r, tt, _ := openEditorDoc(t, src)
	if len(r.EditorState().Replacements()) == 0 {
		t.Fatal("edit mode opened without live preview")
	}
	if err := tt.Click("只读"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	enterEdit(t, tt)
	st := r.EditorState()
	if st == nil {
		t.Fatal("editor missing")
	}
	if len(st.Replacements()) == 0 {
		t.Fatal("live preview missing after returning from read mode")
	}
	found := false
	for _, rep := range st.Replacements() {
		if rep.Start >= 0 && rep.End <= len(src) && src[rep.Start:rep.End] == "**" {
			found = true
		}
	}
	if !found {
		t.Fatalf("bold markers still visible: %+v", st.Replacements())
	}
}

func TestLivePreviewHidesAndRevealsMarkers(t *testing.T) {
	src := "# Title\n\nSome **bold** and `code` and [link](https://example.com)\n"
	spec := theme.Of(theme.Light)

	// Cursor in the bold run: its markers show, and those of the rest stay hidden.
	onPara := buildLivePreview(src, strings.Index(src, "bold")+1, spec, 1, liveHooks{})
	hasReplace := func(rs []editor.Replacement, want string) bool {
		for _, rep := range rs {
			if src[rep.Start:rep.End] == want {
				return true
			}
		}
		return false
	}
	if !hasReplace(onPara.replaces, "# ") {
		t.Fatalf("expected heading marker '# ' to be hidden when cursor is on line 2, got %+v", onPara.replaces)
	}
	if hasReplace(onPara.replaces, "**") {
		t.Fatalf("expected the markers around the cursor to be revealed, got %+v", onPara.replaces)
	}
	if !hasReplace(onPara.replaces, "`") {
		t.Fatalf("expected the markers away from the cursor to stay hidden, got %+v", onPara.replaces)
	}

	// Cursor on line 0 (heading): heading marker "# " revealed, inline markers on line 2 hidden.
	onHead := buildLivePreview(src, 0, spec, 1, liveHooks{})
	if hasReplace(onHead.replaces, "# ") {
		t.Fatalf("expected heading marker '# ' to be revealed when cursor is on line 0")
	}
	if !hasReplace(onHead.replaces, "**") || !hasReplace(onHead.replaces, "`") {
		t.Fatalf("expected '**' and '`' to be hidden when cursor is on line 0, got %+v", onHead.replaces)
	}
	if !hasReplace(onHead.replaces, "](https://example.com)") {
		t.Fatalf("expected link destination to be hidden when cursor is on line 0, got %+v", onHead.replaces)
	}
}

func TestLivePreviewHeadingStyles(t *testing.T) {
	src := "# H1\n## H2\n### H3\n#### H4\n##### H5\n###### H6\n"
	spec := theme.Of(theme.Light)
	const zoom float32 = 1.25
	data := buildLivePreview(src, -1, spec, zoom, liveHooks{})
	if len(data.styles) != 6 {
		t.Fatalf("expected 6 heading styles, got %d: %+v", len(data.styles), data.styles)
	}
	want := []float32{
		theme.SizeH1 * zoom,
		theme.SizeH2 * zoom,
		theme.SizeH3 * zoom,
		theme.SizeH4 * zoom,
		theme.SizeH5 * zoom,
		theme.SizeH6 * zoom,
	}
	for i, w := range want {
		if data.styles[i].Font.Size != w {
			t.Fatalf("H%d size = %v, want %v", i+1, data.styles[i].Font.Size, w)
		}
	}
}

func TestLivePreviewTaskToggle(t *testing.T) {
	src := "- [ ] Buy milk\n- [x] Read book\n"
	r, tt, _ := openEditorDoc(t, src)
	enterEdit(t, tt)

	var openRep editor.Replacement
	found := false
	for _, rep := range r.edit.live.data.replaces {
		if rep.Interactive && strings.Contains(src[rep.Start:rep.End], "[ ]") {
			openRep = rep
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected interactive task replacement for '[ ]', got %+v", r.edit.live.data.replaces)
	}
	r.toggleTaskAt(openRep.Start, openRep.End, false)
	got := r.edit.st.Buffer.String()
	if !strings.Contains(got, "- [x] Buy milk") {
		t.Fatalf("expected task toggled to [x], got %q", got)
	}

	r.toggleTaskAt(openRep.Start, openRep.End, true)
	got = r.edit.st.Buffer.String()
	if !strings.Contains(got, "- [ ] Buy milk") {
		t.Fatalf("expected task toggled back to [ ], got %q", got)
	}
}

func TestLivePreviewRichDocBoundsAndOrder(t *testing.T) {
	rich := strings.Join([]string{
		"# 中文标题 #",
		"",
		"段落 **加粗** *斜体* ~~删除~~ `代码` [链接](https://example.com)",
		"",
		"- 项目一",
		"- [ ] 待办",
		"- [x] 完成",
		"",
		"---",
		"",
		"![样例图](sample.png)",
		"",
		"```mermaid",
		"graph TD; A-->B;",
		"```",
		"",
		"| A | B |",
		"| --- | --- |",
		"| 1 | 2 |",
		"",
	}, "\n")
	spec := theme.Of(theme.Light)
	for _, src := range []string{"", rich} {
		for _, cursor := range []int{-1, 0, 2, 40, 120, 150, 180, 210, 230, 260, 999} {
			data := buildLivePreview(src, cursor, spec, 1.2, liveHooks{})
			lastEnd := 0
			for i, rep := range data.replaces {
				if rep.Start < 0 || rep.End > len(src) || rep.Start >= rep.End {
					t.Fatalf("cursor=%d rep[%d] out of bounds: [%d,%d) len=%d", cursor, i, rep.Start, rep.End, len(src))
				}
				if rep.Start < lastEnd {
					t.Fatalf("cursor=%d rep[%d] overlaps previous end %d: [%d,%d)", cursor, i, lastEnd, rep.Start, rep.End)
				}
				lastEnd = rep.End
			}
			lastLine := -1
			for i, st := range data.styles {
				if st.Line <= lastLine {
					t.Fatalf("cursor=%d style[%d] not strictly sorted: line=%d prev=%d", cursor, i, st.Line, lastLine)
				}
				lastLine = st.Line
			}
			lastBlock := -1
			for i, bl := range data.blocks {
				if bl.Line <= lastBlock {
					t.Fatalf("cursor=%d block[%d] not strictly sorted: line=%d prev=%d", cursor, i, bl.Line, lastBlock)
				}
				lastBlock = bl.Line
			}
		}
	}
}

func TestLivePreviewThematicBreakInteractive(t *testing.T) {
	src := "Intro\n\n---\n\nAfter\n"
	spec := theme.Of(theme.Light)
	jumped := -1
	data := buildLivePreview(src, 0, spec, 1, liveHooks{
		jumpLine: func(line int) { jumped = line },
	})
	if len(data.blocks) != 1 {
		t.Fatalf("expected 1 block for thematic break, got %d", len(data.blocks))
	}
	bl := data.blocks[0]
	if !bl.Interactive {
		t.Fatalf("expected thematic break block to be Interactive")
	}
	if bl.Line != 2 {
		t.Fatalf("expected thematic break on line 2, got %d", bl.Line)
	}
	_ = jumped
	// Render block via ui.Tester and click it to verify jumpLine(2) fires.
	tt := ui.NewTester(func() {
		bl.Content(ui.Box(), bl)
	}, 200, 60)
	t.Cleanup(tt.Close)
	tt.Frame()
	tt.ClickAt(ui.Point{X: 50, Y: 10})
	tt.Frame()
	if jumped != 2 {
		t.Fatalf("expected clicking thematic break to jump to line 2, got %d", jumped)
	}
}

func TestLiveImageCacheDeduplicatesLoads(t *testing.T) {
	cache := newLiveImageCache()
	var calls atomic.Int32
	gate := make(chan struct{})
	done := make(chan bool, 2)

	fetch := func(dest, dir string) (ui.ImageSource, error) {
		calls.Add(1)
		<-gate
		return nil, nil
	}

	started1 := cache.load("pic.png", "/tmp", fetch, func(_ ui.ImageSource, failed bool) { done <- failed })
	started2 := cache.load("pic.png", "/tmp", fetch, func(_ ui.ImageSource, failed bool) { done <- failed })
	if !started1 || started2 {
		t.Fatalf("expected only first call to start load: started1=%v started2=%v", started1, started2)
	}
	close(gate)
	<-done
	<-done
	if got := calls.Load(); got != 1 {
		t.Fatalf("expected 1 fetch call while in-flight, got %d", got)
	}

	var cachedCalled bool
	started3 := cache.load("pic.png", "/tmp", fetch, func(_ ui.ImageSource, _ bool) { cachedCalled = true })
	if started3 || !cachedCalled {
		t.Fatalf("expected cached hit without new fetch: started3=%v cachedCalled=%v", started3, cachedCalled)
	}
	if got := calls.Load(); got != 1 {
		t.Fatalf("expected cached hit to keep fetch count at 1, got %d", got)
	}
}
