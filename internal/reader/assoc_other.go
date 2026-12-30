//go:build !windows

package reader

import "os"

func osExecutable() (string, error) { return os.Executable() }

func registerExplorer(string, []string) error { return nil }

func unregisterExplorer([]string) {}
