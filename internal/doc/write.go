package doc

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"unicode/utf16"
	"unicode/utf8"

	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/transform"
)

var ErrUnencodable = errors.New("文本含有当前编码无法表示的字符")

type Disk struct {
	Encoding Encoding
	BOM      bool
	Perm     os.FileMode
}

func LoadDisk(path string) (Document, Disk, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return Document{}, Disk{}, err
	}
	src, enc, bom, err := DecodeBOM(raw)
	if err != nil {
		return Document{}, Disk{}, fmt.Errorf("%s: %w", path, err)
	}
	perm := os.FileMode(0o644)
	if info, err := os.Stat(path); err == nil {
		perm = info.Mode().Perm()
	}
	return Document{Path: path, Source: src, Encoding: enc}, Disk{Encoding: enc, BOM: bom, Perm: perm}, nil
}

func DecodeBOM(raw []byte) (string, Encoding, bool, error) {
	switch {
	case bytes.HasPrefix(raw, []byte{0xEF, 0xBB, 0xBF}):
		s, enc, err := Decode(raw)
		return s, enc, true, err
	case bytes.HasPrefix(raw, []byte{0xFF, 0xFE}), bytes.HasPrefix(raw, []byte{0xFE, 0xFF}):
		s, enc, err := Decode(raw)
		return s, enc, true, err
	default:
		s, enc, err := Decode(raw)
		return s, enc, false, err
	}
}

func Encode(src string, disk Disk) ([]byte, error) {
	if !utf8.ValidString(src) {
		return nil, ErrUnencodable
	}
	enc := disk.Encoding
	if enc == "" {
		enc = UTF8
	}
	var body []byte
	var err error
	switch enc {
	case UTF8:
		body = []byte(src)
	case UTF16LE:
		body = encodeUTF16(src, true)
	case UTF16BE:
		body = encodeUTF16(src, false)
	case GB18030:
		body, err = encodeGB18030(src)
		if err != nil {
			return nil, err
		}
	default:
		return nil, fmt.Errorf("未知编码 %s", enc)
	}
	if !disk.BOM {
		return body, nil
	}
	switch enc {
	case UTF8:
		return append([]byte{0xEF, 0xBB, 0xBF}, body...), nil
	case UTF16LE:
		return append([]byte{0xFF, 0xFE}, body...), nil
	case UTF16BE:
		return append([]byte{0xFE, 0xFF}, body...), nil
	default:
		return body, nil
	}
}

func encodeUTF16(src string, little bool) []byte {
	u := utf16.Encode([]rune(src))
	out := make([]byte, 0, len(u)*2)
	for _, v := range u {
		if little {
			out = append(out, byte(v), byte(v>>8))
		} else {
			out = append(out, byte(v>>8), byte(v))
		}
	}
	return out
}

func encodeGB18030(src string) ([]byte, error) {
	enc := simplifiedchinese.GB18030.NewEncoder()
	body, _, err := transform.Bytes(enc, []byte(src))
	if err != nil {
		return nil, ErrUnencodable
	}
	back, _, err := transform.Bytes(simplifiedchinese.GB18030.NewDecoder(), body)
	if err != nil || string(back) != src {
		return nil, ErrUnencodable
	}
	return body, nil
}

func Save(path, src string, disk Disk) error {
	raw, err := Encode(src, disk)
	if err != nil {
		return err
	}
	return WriteReplace(path, raw, disk.Perm)
}

func WriteReplace(path string, raw []byte, perm os.FileMode) error {
	if perm == 0 {
		perm = 0o644
	}
	dir := filepath.Dir(path)
	f, err := os.CreateTemp(dir, "."+filepath.Base(path)+".*.tmp")
	if err != nil {
		return err
	}
	tmp := f.Name()
	ok := false
	defer func() {
		if !ok {
			_ = os.Remove(tmp)
		}
	}()
	if err := f.Chmod(perm); err != nil {
		_ = f.Close()
		return err
	}
	if _, err := f.Write(raw); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := replaceFile(tmp, path); err != nil {
		return err
	}
	ok = true
	if err := os.Chmod(path, perm); err != nil {
		return err
	}
	return nil
}

func HashBytes(raw []byte) [32]byte {
	return hashRaw(raw)
}
