// Package session connects the views to the store and native window services.
package session

import (
	"errors"

	"github.com/xmhrnx/giode/v2/system/share"

	"github.com/xmhrnx/goencode/internal/platform"
	"github.com/xmhrnx/goencode/internal/store"
)

// Reveal shows a result in the file manager, or shares it on phones.
func (e *Env) Reveal(path string) {
	go func() {
		// A file in Android's shared storage is shared as it is; others
		// are copied out by giode first.
		if ok, err := platform.Share(path); ok {
			if err != nil {
				e.App.Post(func() { e.Store.Toast(store.ToastError, "Couldn't share: "+err.Error()) })
			}
			return
		}
		if err := share.Share(e.Ctx, e.App, share.File{Path: path, MIME: platform.MIMEType(path)}); err != nil {
			e.App.Post(func() { e.Store.Toast(store.ToastError, "Couldn't share: "+err.Error()) })
		}
	}()
}

// Open plays a result in the default app, or shares it where files
// can't be opened.
func (e *Env) Open(path string) {
	go func() {
		switch err := platform.Open(path); {
		case errors.Is(err, platform.ErrNoOpener):
			e.Reveal(path)
		case err != nil:
			e.App.Post(func() { e.Store.Toast(store.ToastError, "Couldn't open: "+err.Error()) })
		}
	}()
}
