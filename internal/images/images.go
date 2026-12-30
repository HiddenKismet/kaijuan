package images

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo/ui"
	_ "golang.org/x/image/webp"
)

const (
	maxBytes  = 12 << 20
	maxPixels = 40_000_000
	timeout   = 12 * time.Second
	maxDown   = 4
)

type Key struct {
	URL string
	Dir string
	Sum [sha256.Size]byte
}

type entry struct {
	src ui.ImageSource
}

type Loader struct {
	mu     sync.Mutex
	cache  map[Key]entry
	order  []Key
	limit  int
	client *http.Client
	down   chan struct{}
}

func New() *Loader {
	return &Loader{
		cache: map[Key]entry{},
		limit: 128,
		down:  make(chan struct{}, maxDown),
		client: &http.Client{
			Timeout: timeout,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				if len(via) >= 5 {
					return fmt.Errorf("too many redirects")
				}
				if req.URL.Scheme != "http" && req.URL.Scheme != "https" {
					return fmt.Errorf("redirect blocked")
				}
				return nil
			},
		},
	}
}

func (l *Loader) Load(raw, dir string) (ui.ImageSource, error) {
	raw = strings.TrimSpace(raw)
	key, err := l.cacheKey(raw, dir)
	if err != nil {
		return nil, err
	}
	l.mu.Lock()
	if e, ok := l.cache[key]; ok {
		l.mu.Unlock()
		return e.src, nil
	}
	l.mu.Unlock()
	src, err := l.load(raw, dir)
	if err != nil {
		return nil, err
	}
	l.mu.Lock()
	if _, ok := l.cache[key]; !ok {
		if len(l.order) >= l.limit {
			old := l.order[0]
			l.order = l.order[1:]
			delete(l.cache, old)
		}
		l.cache[key] = entry{src: src}
		l.order = append(l.order, key)
	}
	l.mu.Unlock()
	return src, nil
}

func (l *Loader) cacheKey(raw, dir string) (Key, error) {
	key := Key{URL: raw, Dir: dir}
	if strings.HasPrefix(raw, "data:") {
		return key, nil
	}
	if u, err := url.Parse(raw); err == nil && (u.Scheme == "http" || u.Scheme == "https") {
		return key, nil
	}
	path, local, err := localFile(raw, dir)
	if err != nil {
		return Key{}, err
	}
	if !local {
		return key, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return key, nil
	}
	key.Sum = sha256.Sum256(data)
	return key, nil
}

func (l *Loader) load(raw, dir string) (src ui.ImageSource, err error) {
	defer func() {
		if rec := recover(); rec != nil {
			src, err = nil, fmt.Errorf("图片解码失败: %v", rec)
		}
	}()
	if raw == "" {
		return nil, fmt.Errorf("空地址")
	}
	if strings.HasPrefix(raw, "data:") {
		return loadData(raw)
	}
	if u, perr := url.Parse(raw); perr == nil && (u.Scheme == "http" || u.Scheme == "https") {
		return l.loadHTTP(raw)
	}
	path, local, err := localFile(raw, dir)
	if err != nil {
		return nil, err
	}
	if !local {
		return nil, fmt.Errorf("不支持的图片协议")
	}
	info, e := os.Stat(path)
	if e != nil {
		return nil, e
	}
	if info.Size() > maxBytes {
		return nil, fmt.Errorf("图片过大")
	}
	data, e := os.ReadFile(path)
	if e != nil {
		return nil, e
	}
	return decode(data, path)
}

func LocalFile(raw, dir string) (string, bool) {
	path, local, err := localFile(raw, dir)
	if err != nil || !local {
		return "", false
	}
	return path, true
}

func localFile(raw, dir string) (string, bool, error) {
	if isUNC(raw) || isDevice(raw) {
		return "", false, fmt.Errorf("拒绝网络路径")
	}
	raw = localDest(raw)
	if winAbs(raw) {
		return checkedLocal(filepath.Clean(raw))
	}
	if strings.HasPrefix(strings.ToLower(raw), "file:") {
		path, err := fileURLPath(raw)
		if err != nil {
			return "", false, err
		}
		return checkedLocal(path)
	}
	u, err := url.Parse(raw)
	if err == nil && u.Scheme != "" && u.Scheme != "file" && !winAbs(raw) {
		return "", false, fmt.Errorf("不支持的图片协议")
	}
	path := raw
	if decoded, e := url.PathUnescape(path); e == nil {
		path = decoded
	}
	path = filepath.FromSlash(path)
	if !filepath.IsAbs(path) {
		path = filepath.Join(dir, path)
	}
	return checkedLocal(filepath.Clean(path))
}

func localDest(raw string) string {
	if i := strings.IndexAny(raw, "?#"); i >= 0 {
		return raw[:i]
	}
	return raw
}

func checkedLocal(path string) (string, bool, error) {
	if isUNC(path) || isDevice(path) {
		return "", false, fmt.Errorf("拒绝网络路径")
	}
	return path, true, nil
}

func isDevice(p string) bool {
	s := slashPath(p)
	return strings.HasPrefix(s, `\\?\`) || strings.HasPrefix(s, `//?/`) || strings.HasPrefix(strings.ToLower(s), `\\.\`)
}

func slashPath(p string) string {
	return strings.ReplaceAll(p, "/", `\`)
}

func winAbs(p string) bool {
	if len(p) >= 3 && ((p[0] >= 'A' && p[0] <= 'Z') || (p[0] >= 'a' && p[0] <= 'z')) && p[1] == ':' && (p[2] == '\\' || p[2] == '/') {
		return true
	}
	return false
}

func isUNC(p string) bool {
	s := slashPath(p)
	return strings.HasPrefix(s, `\\`) && !strings.HasPrefix(s, `\\?\`) && !strings.HasPrefix(strings.ToLower(s), `\\.\`)
}

func remoteFileHost(host string) bool {
	if host == "" {
		return false
	}
	host = strings.ToLower(host)
	return host != "localhost" && host != "127.0.0.1" && host != "::1" && host != "[::1]"
}

func fileURLPath(raw string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return "", err
	}
	if remoteFileHost(u.Host) {
		return "", fmt.Errorf("拒绝网络路径")
	}
	path := u.Path
	if runtime.GOOS == "windows" {
		if len(path) >= 3 && path[0] == '/' && path[2] == ':' {
			path = path[1:]
		}
		path = filepath.FromSlash(path)
	}
	if path == "" {
		return "", fmt.Errorf("空文件地址")
	}
	return path, nil
}

func loadData(raw string) (ui.ImageSource, error) {
	comma := strings.IndexByte(raw, ',')
	if comma < 0 {
		return nil, fmt.Errorf("无效 data URL")
	}
	meta, payload := raw[:comma], raw[comma+1:]
	if !strings.Contains(strings.ToLower(meta), ";base64") {
		return nil, fmt.Errorf("只支持 base64 data URL")
	}
	if !strings.HasPrefix(strings.ToLower(meta), "data:image/") {
		return nil, fmt.Errorf("不是图片 data URL")
	}
	data, err := base64.StdEncoding.DecodeString(payload)
	if err != nil {
		data, err = base64.RawStdEncoding.DecodeString(payload)
		if err != nil {
			return nil, err
		}
	}
	if len(data) > maxBytes {
		return nil, fmt.Errorf("图片过大")
	}
	return decode(data, "data")
}

func (l *Loader) loadHTTP(raw string) (ui.ImageSource, error) {
	l.down <- struct{}{}
	defer func() { <-l.down }()
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, nil)
	if err != nil {
		return nil, err
	}
	resp, err := l.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxBytes {
		return nil, fmt.Errorf("图片过大")
	}
	return decode(data, raw)
}

func decode(data []byte, name string) (ui.ImageSource, error) {
	if looksSVG(data, name) {
		return ui.ParseSVG(data)
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err == nil && cfg.Width > 0 && cfg.Height > 0 && cfg.Width*cfg.Height > maxPixels {
		return nil, fmt.Errorf("图片像素过多")
	}
	return ui.DecodeBitmap(data)
}

func looksSVG(data []byte, name string) bool {
	if strings.EqualFold(filepath.Ext(name), ".svg") {
		return true
	}
	s := strings.TrimSpace(string(data[:min(len(data), 256)]))
	return strings.HasPrefix(s, "<svg") || strings.HasPrefix(s, "<?xml")
}
