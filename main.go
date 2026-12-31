package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
	_ "github.com/egoist/mygo/locales/zh-Hans"
	"github.com/egoist/mygo/ui"

	"mdreader/internal/brand"
	"mdreader/internal/reader"
)

func main() {
	flag.Parse()
	path := ""
	if flag.NArg() > 0 {
		path = flag.Arg(0)
	}
	mygo.App.SetName(brand.Name)
	mygo.App.SetLocale("zh-Hans")
	if dir := reader.ConfigDir(); dir != "" {
		if abs, err := filepath.Abs(dir); err == nil {
			dir = abs
		}
		_ = os.MkdirAll(dir, 0o755)
		mygo.App.SetPath(mygo.PathUserData, dir)
	}
	if !reader.HoldInstance() {
		return
	}
	r := reader.New(reader.Options{Path: path, Persist: true})
	mygo.App.WhenReady(func() {
		win := mygo.NewWindow(mygo.WindowOptions{
			Title:           brand.Name,
			Width:           1280,
			Height:          840,
			TitleBarStyle:   mygo.TitleBarHidden,
			TitleBarHeight:  36,
			AutoHideMenuBar: true,
			StateKey:        "main",
			Content:         ui.View(r.View),
		})
		r.Attach(win, nil)
		reader.ListenInstance(r)
		win.SetMenu(appMenu(r))
		r.SetMenuRefresh(func() { win.SetMenu(appMenu(r)) })
	})
	if err := mygo.App.Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func appMenu(r *reader.Reader) *mygo.Menu {
	item := func(cmd reader.Command) *mygo.MenuItem {
		acc := strings.ReplaceAll(cmd.Shortcut, "Ctrl+", "CmdOrCtrl+")
		return &mygo.MenuItem{Label: cmd.Label, Accelerator: acc, Click: func(*mygo.MenuItem, *mygo.Window) { cmd.Run() }}
	}
	cmds := map[string]reader.Command{}
	for _, c := range r.ExportedCommands() {
		cmds[c.ID] = c
	}
	return mygo.NewMenu([]*mygo.MenuItem{
		{Label: "文件", Submenu: append([]*mygo.MenuItem{item(cmds["new"]), item(cmds["save"]), item(cmds["save-as"]), mygo.Separator()}, fileMenu(r, item(cmds["open"]), item(cmds["open-folder"]))...)},
		{Label: "编辑", Submenu: []*mygo.MenuItem{
			{Role: mygo.RoleCopy},
			{Role: mygo.RoleSelectAll},
			item(cmds["find"]),
			item(cmds["edit"]),
			item(cmds["bookmark"]),
			item(cmds["quick-open"]),
			item(cmds["folder-search"]),
		}},
		{Label: "查看", Submenu: viewMenu(r, item, cmds)},
		{Label: "转到", Submenu: append(append([]*mygo.MenuItem{
			item(cmds["quick-open"]),
			item(cmds["back"]),
			item(cmds["forward"]),
		}, reader.TabGoMenu(r)...), reader.FilesGotoItems(r)...)},
		{Label: "帮助", Submenu: []*mygo.MenuItem{
			item(cmds["help"]),
		}},
	})
}

func viewMenu(r *reader.Reader, item func(reader.Command) *mygo.MenuItem, cmds map[string]reader.Command) []*mygo.MenuItem {
	items := []*mygo.MenuItem{
		item(cmds["sidebar"]),
		{Label: "书签", Click: func(*mygo.MenuItem, *mygo.Window) { r.ShowMarks() }},
		item(cmds["theme"]),
		item(cmds["source"]),
		item(cmds["split"]),
		item(cmds["autosave"]),
	}
	items = append(items, reader.AppearanceNativeItems(r, item)...)
	items = append(items, mygo.Separator(), item(cmds["zoom-in"]), item(cmds["zoom-out"]), item(cmds["zoom-reset"]), mygo.Separator())
	return append(items, reader.FilesViewItems(r)...)
}

func fileMenu(r *reader.Reader, open, openFolder *mygo.MenuItem) []*mygo.MenuItem {
	items := []*mygo.MenuItem{open, openFolder}
	items = append(items, r.ExportMenuItems()...)
	items = append(items, &mygo.MenuItem{Label: "关联 Markdown 文件", Click: func(*mygo.MenuItem, *mygo.Window) { r.AssociateMarkdown() }})
	for _, c := range r.ExportedCommands() {
		if c.ID != "default-apps" {
			continue
		}
		cmd := c
		items = append(items, &mygo.MenuItem{Label: cmd.Label, Click: func(*mygo.MenuItem, *mygo.Window) { cmd.Run() }})
		break
	}
	recent := r.RecentFiles()
	if len(recent) > 0 {
		sub := make([]*mygo.MenuItem, 0, len(recent))
		for _, p := range recent {
			path := p
			sub = append(sub, &mygo.MenuItem{
				Label: reader.RecentLabel(path, recent),
				Click: func(*mygo.MenuItem, *mygo.Window) { r.Open(path, false) },
			})
		}
		items = append(items, &mygo.MenuItem{Label: "最近打开", Submenu: sub})
		items = append(items, &mygo.MenuItem{Label: "清除最近文件", Click: func(*mygo.MenuItem, *mygo.Window) { r.ClearRecent() }})
	}
	return append(reader.TabFileMenu(r, items), mygo.Separator(), &mygo.MenuItem{Role: mygo.RoleClose})
}
