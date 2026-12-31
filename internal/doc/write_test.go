package doc

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"unicode/utf16"
)

func TestSaveKeepsUTF8BOMAndCRLF(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "n.md")
	raw := []byte{0xEF, 0xBB, 0xBF, '#', ' ', 'h', 'i', '\r', '\n'}
	if err := os.WriteFile(p, raw, 0o640); err != nil {
		t.Fatal(err)
	}
	d, disk, err := LoadDisk(p)
	if err != nil || d.Source != "# hi\r\n" || d.Encoding != UTF8 || !disk.BOM {
		t.Fatalf("load %+v %+v %v", d, disk, err)
	}
	if err := Save(p, d.Source+"next\r\n", disk); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	want := []byte{0xEF, 0xBB, 0xBF, '#', ' ', 'h', 'i', '\r', '\n', 'n', 'e', 'x', 't', '\r', '\n'}
	if !bytes.Equal(got, want) {
		t.Fatalf("bytes %q", got)
	}
	info, err := os.Stat(p)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o640 {
		t.Fatalf("perm %o", info.Mode().Perm())
	}
}

func TestSaveUTF16AndGB18030(t *testing.T) {
	dir := t.TempDir()
	u := utf16.Encode([]rune("你好\n"))
	le := []byte{0xFF, 0xFE}
	for _, v := range u {
		le = append(le, byte(v), byte(v>>8))
	}
	p := filepath.Join(dir, "u.md")
	if err := os.WriteFile(p, le, 0o644); err != nil {
		t.Fatal(err)
	}
	d, disk, err := LoadDisk(p)
	if err != nil || d.Source != "你好\n" || d.Encoding != UTF16LE || !disk.BOM {
		t.Fatalf("utf16 %+v %+v %v", d, disk, err)
	}
	if err := Save(p, "你好世界\n", disk); err != nil {
		t.Fatal(err)
	}
	got, _, err := LoadDisk(p)
	if err != nil || got.Source != "你好世界\n" || got.Encoding != UTF16LE {
		t.Fatalf("utf16 save %+v %v", got, err)
	}

	gb := []byte{0xC4, 0xE3, 0xBA, 0xC3}
	g := filepath.Join(dir, "g.md")
	if err := os.WriteFile(g, gb, 0o644); err != nil {
		t.Fatal(err)
	}
	d, disk, err = LoadDisk(g)
	if err != nil || d.Encoding != GB18030 || disk.BOM {
		t.Fatalf("gb %+v %+v %v", d, disk, err)
	}
	if err := Save(g, "你好世界", disk); err != nil {
		t.Fatal(err)
	}
	got, disk, err = LoadDisk(g)
	if err != nil || got.Source != "你好世界" || got.Encoding != GB18030 {
		t.Fatalf("gb save %+v %v", got, err)
	}
}

func TestSaveRefusesBrokenUTF8(t *testing.T) {
	_, err := Encode(string([]byte{0xff, 0xfe, 0xfd}), Disk{Encoding: GB18030})
	if err != ErrUnencodable {
		t.Fatalf("err %v", err)
	}
}

func TestWriteReplaceIsAtomicEnough(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "n.md")
	if err := os.WriteFile(p, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := WriteReplace(p, []byte("new"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(p)
	if err != nil || string(got) != "new" {
		t.Fatalf("%q %v", got, err)
	}
	ents, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(ents) != 1 {
		t.Fatalf("leftover %v", ents)
	}
}
