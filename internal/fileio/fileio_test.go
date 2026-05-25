package fileio_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stefantrost/gloss/internal/fileio"
)

func TestAtomicWrite(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.md")

	// Write initial content
	if err := os.WriteFile(path, []byte("initial\n"), 0644); err != nil {
		t.Fatal(err)
	}

	f, err := fileio.Read(path)
	if err != nil {
		t.Fatal(err)
	}
	f.Lines = append(f.Lines, "appended")

	if err := fileio.Write(f); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	got := string(data)
	if !strings.Contains(got, "initial") || !strings.Contains(got, "appended") {
		t.Errorf("unexpected content: %q", got)
	}

	// No temp files left behind
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".gloss-") {
			t.Errorf("temp file not cleaned up: %s", e.Name())
		}
	}
}

func TestRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "plan.md")

	content := "# Plan\n- step 1\n- step 2\n"
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	f, err := fileio.Read(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(f.Lines) != 3 {
		t.Fatalf("expected 3 lines, got %d", len(f.Lines))
	}

	if err := fileio.Write(f); err != nil {
		t.Fatal(err)
	}

	f2, err := fileio.Read(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(f2.Lines) != len(f.Lines) {
		t.Errorf("line count changed after write: %d -> %d", len(f.Lines), len(f2.Lines))
	}
}
