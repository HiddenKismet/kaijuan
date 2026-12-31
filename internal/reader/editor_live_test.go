package reader

import (
	"strings"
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
	if r.edit.live == nil || len(r.edit.live.styles) == 0 {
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

func TestLivePreviewHidesAndRevealsMarkers(t *testing.T) {
	src := "# Title\n\nSome **bold** and `code` and [link](https://example.com)\n"
	spec := theme.Of(theme.Light)

	// Cursor on line 2 (paragraph): heading marker "# " on line 0 should be hidden, inline markers on line 2 revealed.
	onPara := buildLivePreview(src, 2, spec, 1, liveHooks{})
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
	if hasReplace(onPara.replaces, "**") || hasReplace(onPara.replaces, "`") {
		t.Fatalf("expected inline markers on cursor line 2 to be revealed, got %+v", onPara.replaces)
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
	src := "# H1\n## H2\n### H3\n"
	spec := theme.Of(theme.Light)
	data := buildLivePreview(src, 99, spec, 1, liveHooks{})
	if len(data.styles) != 3 {
		t.Fatalf("expected 3 heading styles, got %d: %+v", len(data.styles), data.styles)
	}
	if !(data.styles[0].Font.Size > data.styles[1].Font.Size && data.styles[1].Font.Size > data.styles[2].Font.Size) {
		t.Fatalf("expected descending heading sizes, got %v > %v > %v",
			data.styles[0].Font.Size, data.styles[1].Font.Size, data.styles[2].Font.Size)
	}
}

func TestLivePreviewTaskToggle(t *testing.T) {
	src := "- [ ] Buy milk\n- [x] Read book\n"
	r, tt, _ := openEditorDoc(t, src)
	enterEdit(t, tt)

	var openRep editor.Replacement
	found := false
	for _, rep := range r.edit.live.replaces {
		if rep.Interactive && strings.Contains(src[rep.Start:rep.End], "[ ]") {
			openRep = rep
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected interactive task replacement for '[ ]', got %+v", r.edit.live.replaces)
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
		for _, cursor := range []int{0, 2, 5, 8, 10, 13, 17, 99} {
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
