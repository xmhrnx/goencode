package settings

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/xmhrnx/goencode/internal/catalog"
)

// OutputPath works out where a file's result goes. fallbackDir is used
// when the recipe says "next to the source" but the source has no folder
// the app may write to (files imported on a phone). taken reports paths
// already claimed by other jobs in the batch.
func OutputPath(input string, s Settings, fallbackDir string, taken func(string) bool) string {
	c := catalog.ContainerByID(s.Container)
	dir := s.Output.Dir
	if dir == "" {
		dir = filepath.Dir(input)
		if fallbackDir != "" {
			dir = fallbackDir
		}
	}
	base := strings.TrimSuffix(filepath.Base(input), filepath.Ext(input))
	// The suffix is part of a file name, even when pasted from a path.
	name := base + strings.NewReplacer("/", "-", "\\", "-", ":", "-").Replace(s.Output.Suffix)
	out := filepath.Join(dir, name+"."+c.Ext)
	if SamePath(out, input) {
		name += "-1"
		out = filepath.Join(dir, name+"."+c.Ext)
	}
	overwrite := s.Output.Overwrite
	for i := 2; ; i++ {
		// Never follow a symlink (including a dangling one) when writing.
		fi, err := os.Lstat(out)
		available := err != nil || (overwrite && fi.Mode().IsRegular() && !SamePath(out, input))
		if available && (taken == nil || !taken(out)) {
			return out
		}
		overwrite = false // Numbered alternatives must be unused.
		out = filepath.Join(dir, fmt.Sprintf("%s (%d).%s", name, i, c.Ext))
	}
}

// SamePath checks both prospective names and aliases of existing files.
func SamePath(a, b string) bool {
	if a == "" || b == "" {
		return false
	}
	pa, errA := filepath.Abs(a)
	pb, errB := filepath.Abs(b)
	if errA == nil && errB == nil && strings.EqualFold(pa, pb) {
		return true
	}
	fa, err := os.Stat(a)
	if err != nil {
		return false
	}
	fb, err := os.Stat(b)
	return err == nil && os.SameFile(fa, fb)
}
