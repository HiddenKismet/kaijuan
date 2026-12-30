//go:build windows

package reader

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/sys/windows/registry"
)

func TestRegisterExplorerWritesOpenCommand(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	ext := "mdassoc"
	t.Cleanup(func() { unregisterExplorer([]string{ext}) })
	if err := registerExplorer(exe, []string{ext}); err != nil {
		t.Fatal(err)
	}
	if err := registerExplorer(exe, []string{ext}); err != nil {
		t.Fatal(err)
	}

	k, err := registry.OpenKey(registry.CURRENT_USER, `Software\Classes\mdreader.mdassoc\shell\open\command`, registry.QUERY_VALUE)
	if err != nil {
		t.Fatal(err)
	}
	cmd, _, err := k.GetStringValue("")
	k.Close()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(cmd, filepath.Base(exe)) || !strings.Contains(cmd, `"%1"`) {
		t.Fatalf("command %q", cmd)
	}

	k, err = registry.OpenKey(registry.CURRENT_USER, `Software\Classes\.mdassoc`, registry.QUERY_VALUE)
	if err != nil {
		t.Fatal(err)
	}
	prog, _, err := k.GetStringValue("")
	k.Close()
	if err != nil {
		t.Fatal(err)
	}
	if prog != "mdreader.mdassoc" {
		t.Fatalf("default %q", prog)
	}

	k, err = registry.OpenKey(registry.CURRENT_USER, `Software\Classes\.mdassoc\OpenWithProgids`, registry.QUERY_VALUE)
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = k.GetStringValue("mdreader.mdassoc")
	k.Close()
	if err != nil {
		t.Fatal(err)
	}

	k, err = registry.OpenKey(registry.CURRENT_USER, `Software\Classes\Applications\`+filepath.Base(exe), registry.QUERY_VALUE)
	if err != nil {
		t.Fatal(err)
	}
	friendly, _, err := k.GetStringValue("FriendlyAppName")
	k.Close()
	if err != nil {
		t.Fatal(err)
	}
	if friendly != "开卷" {
		t.Fatalf("FriendlyAppName %q", friendly)
	}

	k, err = registry.OpenKey(registry.CURRENT_USER, `Software\mdreader\Capabilities`, registry.QUERY_VALUE)
	if err != nil {
		t.Fatal(err)
	}
	appName, _, err := k.GetStringValue("ApplicationName")
	k.Close()
	if err != nil {
		t.Fatal(err)
	}
	if appName != "开卷" {
		t.Fatalf("ApplicationName %q", appName)
	}
}
