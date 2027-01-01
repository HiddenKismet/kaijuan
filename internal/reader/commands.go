package reader

import "github.com/egoist/mygo/ui"

type Command struct {
	ID       string
	Label    string
	Shortcut string
	Mods     ui.Modifiers
	Key      ui.Key
	Run      func()
}

type commandMeta struct {
	ID       string
	Label    string
	Shortcut string
	Mods     ui.Modifiers
	Key      ui.Key
}

func commandTable() []commandMeta {
	return append([]commandMeta{
		{ID: "open", Label: "打开文件", Shortcut: "Ctrl+O", Mods: ui.Cmd, Key: ui.KeyO},
		{ID: "open-folder", Label: "打开文件夹", Shortcut: "Ctrl+Shift+O", Mods: ui.Cmd | ui.Shift, Key: ui.KeyO},
		{ID: "default-apps", Label: "默认应用设置", Shortcut: "", Mods: 0, Key: 0},
		{ID: "find", Label: "查找", Shortcut: "Ctrl+F", Mods: ui.Cmd, Key: ui.KeyF},
		{ID: "sidebar", Label: "显示或隐藏侧栏", Shortcut: "Ctrl+Shift+L", Mods: ui.Cmd | ui.Shift, Key: ui.KeyL},
		{ID: "left", Label: "文件列表", Shortcut: "Ctrl+Shift+B", Mods: ui.Cmd | ui.Shift, Key: ui.KeyB},
		{ID: "right", Label: "大纲", Shortcut: "Ctrl+Shift+E", Mods: ui.Cmd | ui.Shift, Key: ui.KeyE},
		{ID: "theme", Label: "切换主题", Shortcut: "Ctrl+T", Mods: ui.Cmd, Key: ui.KeyT},
		{ID: "zoom-in", Label: "放大", Shortcut: "Ctrl+=", Mods: ui.Cmd, Key: ui.KeyEqual},
		{ID: "zoom-out", Label: "缩小", Shortcut: "Ctrl+-", Mods: ui.Cmd, Key: ui.KeyMinus},
		{ID: "zoom-reset", Label: "重置缩放", Shortcut: "Ctrl+0", Mods: ui.Cmd, Key: ui.Key0},
		{ID: "back", Label: "后退", Shortcut: "Alt+Left", Mods: ui.Alt, Key: ui.KeyLeft},
		{ID: "forward", Label: "前进", Shortcut: "Alt+Right", Mods: ui.Alt, Key: ui.KeyRight},
		{ID: "help", Label: "快捷键", Shortcut: "F1", Mods: 0, Key: ui.KeyF1},
		{ID: "bookmark", Label: "添加书签", Shortcut: "Ctrl+Shift+D", Mods: ui.Cmd | ui.Shift, Key: ui.KeyD},
	}, appearanceCommands()...)
}

func (r *Reader) ExportedCommands() []Command { return r.commands() }

func (r *Reader) commands() []Command {
	run := map[string]func(){
		"open":         r.OpenDialog,
		"open-folder":  r.OpenFolderDialog,
		"default-apps": r.OpenDefaultApps,
		"find":         r.OpenFind,
		"sidebar":      r.ToggleSidebar,
		"left":         r.ToggleLeft,
		"right":        r.ToggleRight,
		"theme":        r.ToggleTheme,
		"zoom-in":      r.ZoomIn,
		"zoom-out":     r.ZoomOut,
		"zoom-reset":   r.ZoomReset,
		"back":         r.Back,
		"forward":      r.Forward,
		"help":         r.ToggleHelp,
		"bookmark":     r.addParagraphBookmark,
	}
	r.addAppearanceRuns(run)
	var out []Command
	for _, m := range commandTable() {
		out = append(out, Command{ID: m.ID, Label: m.Label, Shortcut: m.Shortcut, Mods: m.Mods, Key: m.Key, Run: run[m.ID]})
	}
	out = append(out, r.editCommands()...)
	out = append(out, r.tabCommands()...)
	out = append(out, r.searchCommands()...)
	out = append(out, r.exportCommands()...)
	return append(out, r.filesCommands()...)
}

func (r *Reader) bindShortcuts() {
	for _, cmd := range r.commands() {
		c := cmd
		if c.Shortcut == "" {
			continue
		}
		ui.Shortcut(c.Mods, c.Key, c.Run)
	}
	ui.Shortcut(0, ui.KeyEscape, func() {
		if r.closeViewer() {
			return
		}
		if r.help.Peek() {
			r.help.Set(false)
			return
		}
		if r.closeSearch() {
			return
		}
		if r.leftOver.Peek() || r.rightOver.Peek() {
			r.leftOver.Set(false)
			r.rightOver.Set(false)
		}
	})
}
