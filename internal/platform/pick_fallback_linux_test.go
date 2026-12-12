//go:build linux && !android

package platform

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestFallbackPickFiles(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	portalErr := errors.New("no desktop portal")
	pick := func() ([]string, error) { return FallbackPickFiles(t.Context(), []string{"mkv", "wav"}, portalErr) }
	if _, err := pick(); !errors.Is(err, portalErr) {
		t.Fatalf("missing tool: %v", err)
	}
	fake := `#!/bin/sh
if [ "$CANCEL" = 1 ]; then exit 1; fi
for arg; do
 case "$arg" in
 --separator=*) sep=${arg#--separator=} ;;
 esac
done
printf '/tmp/a|b.mkv%s/tmp/second file.wav\n' "$sep"
`
	if err := os.WriteFile(filepath.Join(dir, "zenity"), []byte(fake), 0700); err != nil {
		t.Fatal(err)
	}
	paths, err := pick()
	if err != nil || !slices.Equal(paths, []string{"/tmp/a|b.mkv", "/tmp/second file.wav"}) {
		t.Fatalf("got %q, %v", paths, err)
	}
	t.Setenv("CANCEL", "1")
	if _, err := pick(); !errors.Is(err, ErrPickCanceled) {
		t.Fatalf("cancel: %v", err)
	}
}
