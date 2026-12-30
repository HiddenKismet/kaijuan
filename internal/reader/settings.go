package reader

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"mdreader/internal/theme"
)

const maxRecent = 10

type Settings struct {
	Theme      string   `json:"theme"`
	Zoom       float32  `json:"zoom"`
	Sidebar    bool     `json:"sidebar"`
	Left       bool     `json:"left"`
	Right      bool     `json:"right"`
	Last       string   `json:"last,omitempty"`
	LastFolder string   `json:"lastFolder,omitempty"`
	Recent     []string `json:"recent,omitempty"`
}

func ConfigDir() string {
	if v := os.Getenv("MDREADER_CONFIG"); v != "" {
		return v
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "mdreader")
}

func LoadSettings() Settings {
	s := Settings{Theme: string(theme.Light), Zoom: 1, Sidebar: true, Left: true, Right: true}
	dir := ConfigDir()
	if dir == "" {
		return s
	}
	b, err := os.ReadFile(filepath.Join(dir, "settings.json"))
	if err != nil {
		return s
	}
	_ = json.Unmarshal(b, &s)
	if s.Zoom < 0.5 || s.Zoom > 3 {
		s.Zoom = 1
	}
	s.Theme = string(theme.Parse(s.Theme))
	if !bytesHavePanelKeys(b) {
		s.Left, s.Right = s.Sidebar, s.Sidebar
	}
	s.Last = cleanPath(s.Last)
	s.LastFolder = cleanPath(s.LastFolder)
	s.Recent = normalizeRecent(s.Recent)
	return s
}

func bytesHavePanelKeys(b []byte) bool {
	return strings.Contains(string(b), `"left"`) || strings.Contains(string(b), `"right"`)
}

func SaveSettings(s Settings) {
	dir := ConfigDir()
	if dir == "" {
		return
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return
	}
	s.Last = cleanPath(s.Last)
	s.LastFolder = cleanPath(s.LastFolder)
	s.Recent = normalizeRecent(s.Recent)
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return
	}
	tmp := filepath.Join(dir, "settings.json.tmp")
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return
	}
	_ = os.Rename(tmp, filepath.Join(dir, "settings.json"))
}

func cleanPath(path string) string {
	path = strings.TrimSpace(path)
	if path == "" {
		return ""
	}
	path = filepath.Clean(path)
	if abs, err := filepath.Abs(path); err == nil {
		path = abs
	}
	return path
}

func samePath(a, b string) bool {
	return strings.EqualFold(cleanPath(a), cleanPath(b))
}

func normalizeRecent(in []string) []string {
	var out []string
	for _, p := range in {
		p = cleanPath(p)
		if p == "" {
			continue
		}
		dup := false
		for _, have := range out {
			if samePath(have, p) {
				dup = true
				break
			}
		}
		if dup {
			continue
		}
		out = append(out, p)
		if len(out) == maxRecent {
			break
		}
	}
	return out
}

func PushRecent(list []string, path string) []string {
	path = cleanPath(path)
	if path == "" {
		return normalizeRecent(list)
	}
	return normalizeRecent(append([]string{path}, list...))
}

func ExistingRecent(list []string) []string {
	var out []string
	for _, p := range normalizeRecent(list) {
		if _, err := os.Stat(p); err == nil {
			out = append(out, p)
		}
	}
	return out
}

func RecentLabel(path string, all []string) string {
	base := filepath.Base(path)
	n := 0
	for _, p := range all {
		if strings.EqualFold(filepath.Base(p), base) {
			n++
		}
	}
	if n > 1 {
		return filepath.Base(filepath.Dir(path)) + "\\" + base
	}
	return base
}
