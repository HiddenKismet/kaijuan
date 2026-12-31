//go:build !windows

package doc

import "os"

func replaceFile(tmp, path string) error {
	return os.Rename(tmp, path)
}
