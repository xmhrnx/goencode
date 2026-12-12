package platform

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/iotest"
)

func TestImportFile(t *testing.T) {
	dir := t.TempDir()
	for i, name := range []string{"clip.mp4", "clip (2).mp4"} {
		path, err := importFile(dir, "../clip.mp4", strings.NewReader(name))
		if err != nil || path != filepath.Join(dir, name) {
			t.Fatalf("import %d: %q, %v", i, path, err)
		}
	}
	if _, err := importFile(dir, "clip.mp4", iotest.ErrReader(io.ErrUnexpectedEOF)); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("failed copy: %v", err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 2 {
		t.Fatalf("expected two successful imports, got %v, %v", entries, err)
	}
	for _, e := range entries {
		data, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil || string(data) != e.Name() {
			t.Fatalf("unexpected import content %q, %v", data, err)
		}
	}
}

func TestImportInvalidName(t *testing.T) {
	if _, err := importFile(t.TempDir(), "clip\x00.mp4", strings.NewReader("data")); err == nil {
		t.Fatal("invalid name must fail instead of retrying indefinitely")
	}
}
