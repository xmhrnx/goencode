package settings

import (
	"os"
	"path/filepath"
	"testing"
)

func TestOutputPathKeepsSuffixInOutputDir(t *testing.T) {
	dir := t.TempDir()
	s := Default()
	s.Output.Dir = dir
	s.Output.Overwrite = true
	for _, suffix := range []string{"/../../outside", `\..\..\outside`} {
		s.Output.Suffix = suffix
		got := OutputPath("clip.mkv", s, "", nil)
		if filepath.Dir(got) != dir {
			t.Errorf("suffix %q escaped output directory: %q", suffix, got)
		}
	}
}

func TestOutputPathProtectsSource(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "clip.mp4")
	if err := os.WriteFile(src, []byte("original"), 0o600); err != nil {
		t.Fatal(err)
	}
	s := Default()
	s.Output.Overwrite = true
	s.Output.Suffix = ""
	if got := OutputPath(src, s, "", nil); got != filepath.Join(dir, "clip-1.mp4") {
		t.Errorf("output = %q, expected a numbered alternative", got)
	}
	t.Run("hard link", func(t *testing.T) {
		s.Output.Suffix = "-copy"
		link := filepath.Join(dir, "clip-copy.mp4")
		if err := os.Link(src, link); err != nil {
			t.Skipf("cannot create hard link: %v", err)
		}
		if got := OutputPath(src, s, "", nil); got == src || got == link {
			t.Errorf("would overwrite source at %q", got)
		}
	})
	t.Run("dangling symlink", func(t *testing.T) {
		s.Output.Suffix = "-link"
		link := filepath.Join(dir, "clip-link.mp4")
		if err := os.Symlink(filepath.Join(dir, "missing"), link); err != nil {
			t.Skipf("cannot create symlink: %v", err)
		}
		for _, overwrite := range []bool{true, false} {
			s.Output.Overwrite = overwrite
			if got := OutputPath(src, s, "", nil); got == link {
				t.Errorf("overwrite %t: would follow symlink at %q", overwrite, got)
			}
		}
	})
}

func TestOutputPathCollisions(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "clip.mkv")
	s := Default()
	out := filepath.Join(dir, "clip-goencode.mp4")
	if err := os.WriteFile(out, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	taken := func(path string) bool { return path == filepath.Join(dir, "clip-goencode (2).mp4") }
	if got := OutputPath(src, s, "", taken); got != filepath.Join(dir, "clip-goencode (3).mp4") {
		t.Errorf("output = %q, want the third name", got)
	}
	s.Output.Overwrite = true
	if got := OutputPath(src, s, "", taken); got != out {
		t.Errorf("overwrite = %q, want %q", got, out)
	}
}
