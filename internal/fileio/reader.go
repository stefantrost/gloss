package fileio

import (
	"bufio"
	"fmt"
	"os"
)

// File holds the loaded file state.
type File struct {
	Path  string
	Lines []string
}

// Read loads a file into a File struct.
func Read(path string) (*File, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open %q: %w", path, err)
	}
	defer f.Close()

	var lines []string
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read %q: %w", path, err)
	}
	return &File{Path: path, Lines: lines}, nil
}
