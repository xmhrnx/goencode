package store

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// reserveOutput claims a new filename exclusively. When replacing an existing
// file, encode beside it so a failed or canceled job leaves the original intact.
func reserveOutput(out string, overwrite bool) (string, error) {
	dir := filepath.Dir(out)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("create output directory: %w", err)
	}
	f, err := os.OpenFile(out, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o666)
	if overwrite && errors.Is(err, os.ErrExist) {
		f, err = os.CreateTemp(dir, ".goencode-*"+filepath.Ext(out))
	}
	if err != nil {
		return "", fmt.Errorf("reserve output: %w", err)
	}
	if err := f.Close(); err != nil {
		removeFile(f.Name())
		return "", fmt.Errorf("close reserved output: %w", err)
	}
	return f.Name(), nil
}

// finishOutput only discards the file reserved for this job.
func finishOutput(path, out string, runErr error) (int64, error) {
	if runErr != nil {
		removeFile(path)
		return 0, runErr
	}
	fi, err := os.Stat(path)
	if err != nil {
		return 0, fmt.Errorf("check encoded file: %w", err)
	}
	if fi.Size() == 0 {
		removeFile(path)
		return 0, errors.New("ffmpeg produced an empty file")
	}
	if path != out {
		if err := os.Rename(path, out); err != nil {
			removeFile(path)
			return 0, fmt.Errorf("replace output: %w", err)
		}
	}
	return fi.Size(), nil
}
