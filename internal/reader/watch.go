package reader

import (
	"os"
	"time"

	"github.com/egoist/mygo/ui"
)

func (r *Reader) armWatch() {
	c := ui.Current()
	var tick func()
	tick = func() {
		if r.closed {
			return
		}
		r.checkDisk()
		c.After(400*time.Millisecond, tick)
	}
	c.After(400*time.Millisecond, tick)
}

func (r *Reader) checkDisk() {
	r.rebuildFiles()
	r.dropMissingRecent()
	path := r.path.Peek()
	if path == "" {
		return
	}
	info, err := os.Stat(path)
	if err != nil {
		r.errText.Set("无法读取文件：" + err.Error())
		return
	}
	mod := info.ModTime()
	size := info.Size()
	if mod.Equal(r.modTime) && size == r.modSize {
		if r.errText.Peek() != "" {
			r.errText.Set("")
		}
		return
	}
	r.modTime, r.modSize = mod, size
	r.Reload(true)
}
