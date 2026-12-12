// Package session connects the views to the store and native window services.
package session

import (
	"runtime"

	"github.com/xmhrnx/goencode/internal/jobs"
)

// pickerTypes limits the picker to media on desktops. Phones get every
// file: their picker filters by MIME type, which giode derives from
// extensions with a table Android lacks, so a filter there hides
// everything. ffprobe turns down what isn't media.
func pickerTypes() []string {
	if mobile() {
		return nil
	}
	return jobs.MediaExtensions
}

func mobile() bool { return runtime.GOOS == "android" || runtime.GOOS == "ios" }
