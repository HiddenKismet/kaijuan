package doc

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

type FileMeta struct {
	Dir      string
	Created  time.Time
	Modified time.Time
	Size     int64
}

func ReadMeta(path string) FileMeta {
	meta := FileMeta{Dir: filepath.Dir(path)}
	info, err := os.Stat(path)
	if err != nil {
		return meta
	}
	meta.Modified = info.ModTime()
	meta.Size = info.Size()
	meta.Created = createdTime(info)
	return meta
}

func createdTime(info os.FileInfo) time.Time {
	if st, ok := info.Sys().(*syscall.Win32FileAttributeData); ok {
		return time.Unix(0, st.CreationTime.Nanoseconds())
	}
	return info.ModTime()
}

func FormatTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Local().Format("2006年1月2日 15:04")
}

func FormatSize(n int64) string {
	if n < 1000 {
		return fmt.Sprintf("%d bytes", n)
	}
	unit, label := float64(n)/1000, "KB"
	if n >= 1000*1000 {
		unit, label = float64(n)/1_000_000, "MB"
	}
	return fmt.Sprintf("%.1f %s (%s bytes)", unit, label, comma(n))
}

func comma(n int64) string {
	s := strconv.FormatInt(n, 10)
	if n < 0 {
		s = s[1:]
	}
	var b strings.Builder
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(c)
	}
	if n < 0 {
		return "-" + b.String()
	}
	return b.String()
}
