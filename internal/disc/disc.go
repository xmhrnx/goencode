// Package disc reads Blu-ray and DVD folders (a disc copied to disk, or
// the disc itself) and finds the main title, so a disc is added as one
// file instead of the hundreds of clips it's made of.
package disc

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Kind is the type of disc.
type Kind int

const (
	BluRay Kind = iota + 1
	DVD
)

// String returns the kind for display.
func (k Kind) String() string {
	if k == DVD {
		return "DVD"
	}
	return "Blu-ray"
}

// Title is the main title of a disc: the files it plays, in order.
type Title struct {
	Kind     Kind
	Root     string // the disc's folder, which holds BDMV or VIDEO_TS
	Name     string
	Files    []string
	Size     int64
	Duration time.Duration // from the disc's playlists; 0 when unknown
	Source   string        // "00800.mpls", "VTS_01"

	// Languages are the audio and subtitle languages by stream PID, from
	// the playlist: Blu-ray clips seldom carry them.
	Languages map[int]string
}

// Root returns the disc folder that path is or is inside: path itself
// when it holds BDMV or VIDEO_TS, its parent when it's one of those, and
// "" when it isn't a disc.
func Root(path string) string {
	switch strings.ToUpper(filepath.Base(path)) {
	case "BDMV", "VIDEO_TS":
		if isDisc(filepath.Dir(path)) {
			return filepath.Dir(path)
		}
	}
	if isDisc(path) {
		return path
	}
	return ""
}

func isDisc(dir string) bool {
	if bd := child(dir, "BDMV"); bd != "" && child(bd, "PLAYLIST") != "" && child(bd, "STREAM") != "" {
		return true
	}
	if ts := child(dir, "VIDEO_TS"); ts != "" {
		ents, _ := os.ReadDir(ts)
		for _, e := range ents {
			if vobPattern.MatchString(strings.ToUpper(e.Name())) {
				return true
			}
		}
	}
	return false
}

// Open finds the main title of the disc at root (see Root).
func Open(root string) (*Title, error) {
	var t *Title
	var err error
	if bd := child(root, "BDMV"); bd != "" {
		t, err = openBluRay(bd)
	} else if ts := child(root, "VIDEO_TS"); ts != "" {
		t, err = openDVD(ts)
	} else {
		return nil, fmt.Errorf("%s isn't a Blu-ray or DVD folder", root)
	}
	if err != nil {
		return nil, err
	}
	t.Root = root
	if t.Name == "" {
		t.Name = filepath.Base(root)
		if t.Name == "" || t.Name == "." || t.Name == string(filepath.Separator) || strings.HasSuffix(t.Name, ":\\") {
			t.Name = t.Kind.String()
		}
	}
	for _, f := range t.Files {
		if fi, err := os.Stat(f); err == nil {
			t.Size += fi.Size()
		}
	}
	return t, nil
}

// Input is how ffmpeg reads the title: the path to pass to -i and the
// options that go before it. Several Blu-ray clips are joined by a
// concat list written to tmpDir, which keeps their timestamps in order;
// a DVD title's VOBs are one stream cut into 1 GB parts, joined as is.
// Both get a longer analysis, since subtitles start late in a film.
func (t *Title) Input(tmpDir string) (string, []string, error) {
	args := []string{"-probesize", "100M", "-analyzeduration", "100M"}
	switch {
	case len(t.Files) == 1:
		return t.Files[0], args, nil
	case t.Kind == DVD:
		return "concat:" + strings.Join(t.Files, "|"), args, nil
	}
	var b strings.Builder
	b.WriteString("ffconcat version 1.0\n")
	for _, f := range t.Files {
		abs, err := filepath.Abs(f)
		if err != nil {
			return "", nil, fmt.Errorf("resolve disc clip %q: %w", f, err)
		}
		if strings.ContainsAny(abs, "\r\n") {
			return "", nil, fmt.Errorf("disc clip path contains a line break")
		}
		fmt.Fprintf(&b, "file '%s'\n", strings.ReplaceAll(filepath.ToSlash(abs), "'", `'\''`))
	}
	if err := os.MkdirAll(tmpDir, 0o755); err != nil {
		return "", nil, err
	}
	list := filepath.Join(tmpDir, "disc-"+strconv.FormatUint(hash(t.Root+t.Source), 36)+".ffconcat")
	if err := os.WriteFile(list, []byte(b.String()), 0o644); err != nil {
		return "", nil, err
	}
	return list, append([]string{"-f", "concat", "-safe", "0"}, args...), nil
}

func hash(s string) uint64 {
	h := uint64(14695981039346656037)
	for i := 0; i < len(s); i++ {
		h = (h ^ uint64(s[i])) * 1099511628211
	}
	return h
}

// child finds a file or folder in dir by name, ignoring case: discs
// mounted on Linux can show names in lower case.
func child(dir, name string) string {
	p := filepath.Join(dir, name)
	if _, err := os.Stat(p); err == nil {
		return p
	}
	ents, _ := os.ReadDir(dir)
	for _, e := range ents {
		if strings.EqualFold(e.Name(), name) {
			return filepath.Join(dir, e.Name())
		}
	}
	return ""
}
