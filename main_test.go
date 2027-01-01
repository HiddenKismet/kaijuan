package main

import (
	"testing"

	"github.com/egoist/mygo"

	"mdreader/internal/reader"
)

func TestMacMenuBarHasTheSystemMenus(t *testing.T) {
	t.Setenv("MDREADER_CONFIG", t.TempDir())
	r := reader.New(reader.Options{})
	t.Cleanup(r.Close)

	bar := appMenu(r, true).Items()
	if bar[0].Role != mygo.RoleAppMenu {
		t.Fatalf("first menu = %q, want the application menu", bar[0].Role)
	}
	if n := len(bar); bar[n-2].Role != mygo.RoleWindowMenu || bar[n-1].Label != "帮助" {
		t.Fatalf("last menus = %q %q, want window and help", bar[n-2].Role, bar[n-1].Label)
	}
	roles := map[mygo.MenuRole]bool{}
	for _, m := range bar {
		for _, it := range m.Submenu {
			roles[it.Role] = true
		}
	}
	for _, want := range []mygo.MenuRole{mygo.RoleUndo, mygo.RoleRedo, mygo.RoleCut, mygo.RoleCopy, mygo.RolePaste, mygo.RoleSelectAll} {
		if !roles[want] {
			t.Errorf("menu bar lacks %q, whose shortcut then does nothing", want)
		}
	}

	if got := appMenu(r, false).Items(); got[0].Label != "文件" || len(got) != len(bar)-2 {
		t.Fatalf("window menu = %d menus from %q", len(got), got[0].Label)
	}
}
