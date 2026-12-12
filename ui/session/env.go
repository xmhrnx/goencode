// Package session connects the views to the store and native window services.
package session

import (
	"context"
	"runtime"

	"github.com/xmhrnx/giode/v2"

	"github.com/xmhrnx/goencode/internal/store"
)

// Env is what every view needs: the state, the app (for pickers and
// sharing) and the overlays they can open.
type Env struct {
	Store *store.Store
	App   *giode.App
	Ctx   context.Context

	PrefsOpen   bool
	PreviewOpen bool
}

// Desktop reports whether files have paths and folders can be picked.
func (e *Env) Desktop() bool {
	switch runtime.GOOS {
	case "windows", "darwin", "linux", "freebsd":
		return true
	}
	return false
}

// OpenPrefs shows the preferences.
func (e *Env) OpenPrefs() { e.PrefsOpen = true }

// OpenPreview shows the preview panel.
func (e *Env) OpenPreview() { e.PreviewOpen = true }
