package platform

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Import copies a picked file's content into the app's import folder and
// returns its path: phones hand apps a stream rather than a path, and
// ffmpeg needs a file.
func Import(name string, r io.Reader) (string, error) {
	return importFile(ImportDir(), name, r)
}

func importFile(dir, name string, r io.Reader) (string, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	name = filepath.Base(strings.ReplaceAll(name, `\`, "/"))
	if name == "." || name == ".." || name == "/" || name == "" {
		name = "media"
	}
	base := strings.TrimSuffix(name, filepath.Ext(name))
	dst := filepath.Join(dir, name)
	for i := 2; ; i++ {
		f, err := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if errors.Is(err, os.ErrExist) {
			dst = filepath.Join(dir, fmt.Sprintf("%s (%d)%s", base, i, filepath.Ext(name)))
			continue
		}
		if err != nil {
			return "", fmt.Errorf("create import: %w", err)
		}
		_, copyErr := io.Copy(f, r)
		if err := errors.Join(copyErr, f.Close()); err != nil {
			return "", fmt.Errorf("save import: %w", errors.Join(err, os.Remove(dst)))
		}
		return dst, nil
	}
}
