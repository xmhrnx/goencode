package platform

import (
	"context"
	"crypto/rand"
	"errors"
	"os/exec"
	"runtime"
	"strings"
)

// FallbackPickFiles uses the same Linux dialog tool as Giode's folder
// picker when the desktop has no working XDG FileChooser portal.
func FallbackPickFiles(ctx context.Context, exts []string, portalErr error) ([]string, error) {
	if runtime.GOOS != "linux" || ctx.Err() != nil {
		return nil, portalErr
	}
	tool, err := exec.LookPath("zenity")
	if err != nil {
		return nil, portalErr
	}
	// A newline would split some valid paths. Use a random delimiter so
	// names containing pipes, spaces or line breaks survive multi-selection.
	sep := rand.Text()
	out, err := exec.CommandContext(ctx, tool, "--file-selection", "--multiple", "--title=Add media files",
		"--separator="+sep, "--file-filter=Video and audio | *."+strings.Join(exts, " *."), "--file-filter=All files | *").Output()
	if e, ok := errors.AsType[*exec.ExitError](err); ok && e.ExitCode() == 1 {
		return nil, ErrPickCanceled
	}
	if err != nil {
		return nil, err
	}
	return strings.Split(strings.TrimSuffix(string(out), "\n"), sep), nil
}
