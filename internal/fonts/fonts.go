package fonts

import (
	_ "embed"
	"os"
	"sync"

	"github.com/egoist/mygo/ui"
)

//go:embed InterVariable.ttf
var inter []byte

//go:embed InterVariable-Italic.ttf
var interItalic []byte

//go:embed JetBrainsMonoNL-Regular.ttf
var mono []byte

//go:embed JetBrainsMonoNL-Bold.ttf
var monoBold []byte

//go:embed JetBrainsMonoNL-Italic.ttf
var monoItalic []byte

const (
	Inter = "Inter"
	Mono  = "JetBrains Mono"
)

var (
	once    sync.Once
	uiStack string
	cjkName string
	loadErr error
)

func Load() error {
	once.Do(load)
	return loadErr
}

func load() {
	if err := ui.RegisterFont(inter, Inter); err != nil {
		loadErr = err
		return
	}
	_ = ui.RegisterFont(interItalic, Inter)
	if err := ui.RegisterFont(mono, Mono); err != nil {
		loadErr = err
		return
	}
	_ = ui.RegisterFont(monoBold, Mono)
	_ = ui.RegisterFont(monoItalic, Mono)
	cjkName = detectCJK()
	uiStack = Inter + ", " + cjkName
}

func detectCJK() string {
	installed := map[string]bool{}
	for _, f := range ui.FontFamilies() {
		installed[f.Name] = true
	}
	for _, name := range []string{"Noto Sans SC", "Source Han Sans SC", "Microsoft YaHei"} {
		if installed[name] {
			return name
		}
	}
	if _, err := os.Stat(`C:\Windows\Fonts\msyh.ttc`); err == nil {
		return "Microsoft YaHei"
	}
	return "Microsoft YaHei"
}

func UIStack() string {
	_ = Load()
	if uiStack == "" {
		return Inter + ", Microsoft YaHei"
	}
	return uiStack
}

func CJK() string {
	_ = Load()
	if cjkName == "" {
		return "Microsoft YaHei"
	}
	return cjkName
}

func InterBytes() []byte { return inter }

func MonoBytes() []byte { return mono }
