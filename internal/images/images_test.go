package images

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestLoadLocalQueryAndFragment(t *testing.T) {
	dir := t.TempDir()
	writePNG(t, filepath.Join(dir, "pic.png"), 8, 6)
	l := New()
	for _, raw := range []string{"pic.png?raw=1", "pic.png#frag"} {
		src, err := l.Load(raw, dir)
		if err != nil || src == nil {
			t.Fatalf("%s: %v %v", raw, src, err)
		}
	}
}

func TestLoadLocalPNGAndEncodedName(t *testing.T) {
	dir := t.TempDir()
	name := "你好.png"
	writePNG(t, filepath.Join(dir, name), 8, 6)
	l := New()
	src, err := l.Load("%E4%BD%A0%E5%A5%BD.png", dir)
	if err != nil || src == nil {
		t.Fatalf("%v %v", src, err)
	}
}

func TestLoadRemoteAndRejectHuge(t *testing.T) {
	var buf bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	img.Set(0, 0, color.RGBA{255, 0, 0, 255})
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(buf.Bytes())
	}))
	defer srv.Close()
	l := New()
	src, err := l.Load(srv.URL+"/a.png", "")
	if err != nil || src == nil {
		t.Fatalf("remote %v %v", src, err)
	}

	big := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(bytes.Repeat([]byte("x"), maxBytes+8))
	}))
	defer big.Close()
	if _, err := l.Load(big.URL, ""); err == nil {
		t.Fatal("expected size error")
	}
}

func TestRejectBadScheme(t *testing.T) {
	l := New()
	if _, err := l.Load("javascript:alert(1)", ""); err == nil {
		t.Fatal("expected reject")
	}
}

func TestLoadWindowsAbsAndFileURL(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.png")
	writePNG(t, path, 8, 6)
	l := New()
	src, err := l.Load(path, "")
	if err != nil || src == nil {
		t.Fatalf("abs %v %v", src, err)
	}
	slash := strings.ReplaceAll(path, `\`, `/`)
	src, err = l.Load(slash, "")
	if err != nil || src == nil {
		t.Fatalf("slash %v %v", src, err)
	}
	fileURL := "file://" + slash
	if !strings.HasPrefix(slash, "/") {
		fileURL = "file:///" + slash
	}
	src, err = l.Load(fileURL, "")
	if err != nil || src == nil {
		t.Fatalf("file url %s: %v %v", fileURL, src, err)
	}
}

func TestRejectUNCAndRetryFailure(t *testing.T) {
	l := New()
	if _, err := l.Load(`\\host\share\x.png`, ""); err == nil {
		t.Fatal("expected UNC reject")
	}
	if _, err := l.Load(`/\host\share\x.png`, ""); err == nil {
		t.Fatal("expected mixed UNC reject")
	}
	if _, err := l.Load(`\\?\C:\a.png`, ""); err == nil {
		t.Fatal("expected device path reject")
	}
	if _, err := l.Load("file://host/share/x.png", ""); err == nil {
		t.Fatal("expected file URL host reject")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "late.png")
	if _, err := l.Load("late.png", dir); err == nil {
		t.Fatal("expected missing")
	}
	writePNG(t, path, 4, 4)
	src, err := l.Load("late.png", dir)
	if err != nil || src == nil {
		t.Fatalf("retry %v %v", src, err)
	}
}

func TestReloadSeesChangedLocalImage(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.png")
	writePNG(t, path, 4, 4)
	l := New()
	src, err := l.Load("a.png", dir)
	if err != nil {
		t.Fatal(err)
	}
	bmp, ok := src.(*ui.Bitmap)
	if !ok {
		t.Fatalf("%T", src)
	}
	w, h := bmp.Size()
	if w != 4 || h != 4 {
		t.Fatalf("size %d %d", w, h)
	}
	time.Sleep(20 * time.Millisecond)
	writePNG(t, path, 10, 7)
	src, err = l.Load("a.png", dir)
	if err != nil {
		t.Fatal(err)
	}
	bmp, ok = src.(*ui.Bitmap)
	if !ok {
		t.Fatalf("%T", src)
	}
	w, h = bmp.Size()
	if w != 10 || h != 7 {
		t.Fatalf("revalidate %d %d", w, h)
	}
}

func TestReloadSeesSameStampLocalImage(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.png")
	writePNGColor(t, path, color.RGBA{20, 80, 160, 255})
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	l := New()
	src, err := l.Load("a.png", dir)
	if err != nil {
		t.Fatal(err)
	}
	writePNGColor(t, path, color.RGBA{200, 20, 20, 255})
	if err := os.Chtimes(path, info.ModTime(), info.ModTime()); err != nil {
		t.Fatal(err)
	}
	afterInfo, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if afterInfo.Size() != info.Size() || !afterInfo.ModTime().Equal(info.ModTime()) {
		t.Fatalf("rewrite changed the stamp")
	}
	next, err := l.Load("a.png", dir)
	if err != nil {
		t.Fatal(err)
	}
	if next == src {
		t.Fatal("same stamp reload reused the cached image")
	}
}

func TestLoadDataURL(t *testing.T) {
	var buf bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, 3, 2))
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	raw := "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
	src, err := New().Load(raw, "")
	if err != nil || src == nil {
		t.Fatalf("%v %v", src, err)
	}
}

func writePNGColor(t *testing.T, path string, c color.RGBA) {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	for y := 0; y < 4; y++ {
		for x := 0; x < 4; x++ {
			img.Set(x, y, c)
		}
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}

func writePNG(t *testing.T, path string, w, h int) {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}
