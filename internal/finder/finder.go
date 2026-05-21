package finder

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Find returns all .md files under root, relative to root, sorted by path.
func Find(root string) ([]string, error) {
	var files []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil // skip unreadable dirs
		}
		// skip .git and node_modules
		if d.IsDir() && (d.Name() == ".git" || d.Name() == "node_modules") {
			return filepath.SkipDir
		}
		if !d.IsDir() && strings.EqualFold(filepath.Ext(path), ".md") {
			rel, err := filepath.Rel(root, path)
			if err != nil {
				rel = path
			}
			files = append(files, rel)
		}
		return nil
	})
	return files, err
}

// Cwd returns the current working directory, or "." on error.
func Cwd() string {
	d, err := os.Getwd()
	if err != nil {
		return "."
	}
	return d
}
