package fileio

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Write atomically writes lines back to f.Path.
// It writes to a temp file in the same dir, then renames.
func Write(f *File) error {
	dir := filepath.Dir(f.Path)
	tmp, err := os.CreateTemp(dir, ".gloss-*.tmp")
	if err != nil {
		return fmt.Errorf("create temp: %w", err)
	}
	tmpName := tmp.Name()

	_, err = tmp.WriteString(strings.Join(f.Lines, "\n") + "\n")
	tmp.Close()
	if err != nil {
		os.Remove(tmpName)
		return fmt.Errorf("write temp: %w", err)
	}

	if err := os.Rename(tmpName, f.Path); err != nil {
		os.Remove(tmpName)
		return fmt.Errorf("rename: %w", err)
	}
	return nil
}

// Mtime returns the modification time of f.Path.
func Mtime(path string) (time.Time, error) {
	info, err := os.Stat(path)
	if err != nil {
		return time.Time{}, err
	}
	return info.ModTime(), nil
}
