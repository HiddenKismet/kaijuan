//go:build windows

package reader

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"golang.org/x/sys/windows/registry"

	"mdreader/internal/brand"
)

func osExecutable() (string, error) { return os.Executable() }

func registerExplorer(exe string, exts []string) error {
	exe = cleanPath(exe)
	if exe == "" {
		return os.ErrInvalid
	}
	cmd := `"` + exe + `" "%1"`
	icon := exe + ",0"
	app := filepath.Base(exe)

	if err := setKey(`Software\Classes\Applications\`+app+`\shell\open\command`, "", cmd); err != nil {
		return err
	}
	if err := setKey(`Software\Classes\Applications\`+app, "FriendlyAppName", brand.Name); err != nil {
		return err
	}
	for _, ext := range exts {
		ext = strings.TrimPrefix(strings.ToLower(strings.TrimSpace(ext)), ".")
		if ext == "" {
			continue
		}
		if err := setKey(`Software\Classes\Applications\`+app+`\SupportedTypes`, "."+ext, ""); err != nil {
			return err
		}
	}

	cap := `Software\mdreader\Capabilities`
	if err := setKey(cap, "ApplicationName", brand.Name); err != nil {
		return err
	}
	if err := setKey(cap, "ApplicationDescription", brand.Name); err != nil {
		return err
	}

	for _, ext := range exts {
		ext = strings.TrimPrefix(strings.ToLower(strings.TrimSpace(ext)), ".")
		if ext == "" {
			continue
		}
		prog := "mdreader." + ext
		class := `Software\Classes\` + prog
		if err := setKey(class, "", "Markdown 文档"); err != nil {
			return err
		}
		if err := setKey(class+`\DefaultIcon`, "", icon); err != nil {
			return err
		}
		if err := setKey(class+`\shell`, "", "open"); err != nil {
			return err
		}
		if err := setKey(class+`\shell\open\command`, "", cmd); err != nil {
			return err
		}
		if err := setOpenWith(ext, prog); err != nil {
			return err
		}
		if err := setKey(cap+`\FileAssociations`, "."+ext, prog); err != nil {
			return err
		}
		if err := setDefaultIfFree(ext, prog); err != nil {
			return err
		}
	}
	if err := setKey(`Software\RegisteredApplications`, brand.Name, cap); err != nil {
		return err
	}
	deleteRegisteredName("Markdown 阅读器")
	notifyAssocChanged()
	return nil
}

func deleteRegisteredName(name string) {
	k, err := registry.OpenKey(registry.CURRENT_USER, `Software\RegisteredApplications`, registry.SET_VALUE)
	if err != nil {
		return
	}
	defer k.Close()
	_ = k.DeleteValue(name)
}

func setKey(path, name, value string) error {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, path, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	return k.SetStringValue(name, value)
}

func setDefaultIfFree(ext, prog string) error {
	path := `Software\Classes\.` + ext
	k, err := registry.OpenKey(registry.CURRENT_USER, path, registry.QUERY_VALUE)
	cur := ""
	if err == nil {
		cur, _, _ = k.GetStringValue("")
		k.Close()
	}
	if cur != "" && cur != prog {
		return nil
	}
	return setKey(path, "", prog)
}

func setOpenWith(ext, prog string) error {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, `Software\Classes\.`+ext+`\OpenWithProgids`, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	return k.SetStringValue(prog, "")
}

func notifyAssocChanged() {
	shell32 := syscall.NewLazyDLL("shell32.dll")
	proc := shell32.NewProc("SHChangeNotify")
	_, _, _ = proc.Call(0x08000000, 0, 0, 0)
}

func unregisterExplorer(exts []string) {
	app := "mdreader.exe"
	if exe, err := executablePath(); err == nil {
		app = filepath.Base(exe)
	}
	for _, ext := range exts {
		ext = strings.TrimPrefix(strings.ToLower(strings.TrimSpace(ext)), ".")
		prog := "mdreader." + ext
		_ = registry.DeleteKey(registry.CURRENT_USER, `Software\Classes\`+prog+`\shell\open\command`)
		_ = registry.DeleteKey(registry.CURRENT_USER, `Software\Classes\`+prog+`\shell\open`)
		_ = registry.DeleteKey(registry.CURRENT_USER, `Software\Classes\`+prog+`\shell`)
		_ = registry.DeleteKey(registry.CURRENT_USER, `Software\Classes\`+prog+`\DefaultIcon`)
		_ = registry.DeleteKey(registry.CURRENT_USER, `Software\Classes\`+prog)
		if k, err := registry.OpenKey(registry.CURRENT_USER, `Software\Classes\.`+ext+`\OpenWithProgids`, registry.SET_VALUE); err == nil {
			_ = k.DeleteValue(prog)
			k.Close()
		}
		if k, err := registry.OpenKey(registry.CURRENT_USER, `Software\Classes\.`+ext, registry.QUERY_VALUE|registry.SET_VALUE); err == nil {
			if cur, _, err := k.GetStringValue(""); err == nil && cur == prog {
				_ = k.DeleteValue("")
			}
			k.Close()
		}
		if k, err := registry.OpenKey(registry.CURRENT_USER, `Software\mdreader\Capabilities\FileAssociations`, registry.SET_VALUE); err == nil {
			_ = k.DeleteValue("." + ext)
			k.Close()
		}
	}
	_ = registry.DeleteKey(registry.CURRENT_USER, `Software\Classes\Applications\`+app+`\shell\open\command`)
	_ = registry.DeleteKey(registry.CURRENT_USER, `Software\Classes\Applications\`+app+`\shell\open`)
	_ = registry.DeleteKey(registry.CURRENT_USER, `Software\Classes\Applications\`+app+`\shell`)
	_ = registry.DeleteKey(registry.CURRENT_USER, `Software\Classes\Applications\`+app)
	notifyAssocChanged()
}
