package store

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestFinishOutput(t *testing.T) {
	for _, tc := range []struct {
		name     string
		existing bool
		runErr   error
		want     string
	}{
		{"new", false, nil, "new"},
		{"overwrite", true, nil, "new"},
		{"cancel overwrite", true, context.Canceled, "old"},
		{"failed overwrite", true, errors.New("encode failed"), "old"},
		{"failed new", false, errors.New("encode failed"), ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			out := filepath.Join(dir, "clip.mp4")
			if tc.existing {
				if err := os.WriteFile(out, []byte("old"), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			path, err := reserveOutput(out, tc.existing)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := reserveOutput(out, false); !errors.Is(err, os.ErrExist) {
				t.Fatalf("duplicate reservation: %v", err)
			}
			if err := os.WriteFile(path, []byte("new"), 0o600); err != nil {
				t.Fatal(err)
			}
			size, err := finishOutput(path, out, tc.runErr)
			if !errors.Is(err, tc.runErr) || (err == nil && size != 3) {
				t.Fatalf("finishOutput = %d, %v", size, err)
			}
			files, err := os.ReadDir(dir)
			if err != nil {
				t.Fatal(err)
			}
			if tc.want == "" {
				if len(files) != 0 {
					t.Fatalf("partial file left behind: %v", files)
				}
				return
			}
			data, err := os.ReadFile(out)
			if len(files) != 1 || err != nil || string(data) != tc.want {
				t.Fatalf("files %v, output %q, error %v", files, data, err)
			}
		})
	}
}
