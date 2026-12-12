package session

import (
	"errors"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/system/files"

	"github.com/xmhrnx/goencode/internal/jobs"
	"github.com/xmhrnx/goencode/internal/platform"
	"github.com/xmhrnx/goencode/internal/settings"
	"github.com/xmhrnx/goencode/internal/store"
)

// AddFiles opens the system file picker.
func (e *Env) AddFiles() {
	go func() {
		if paths, ok, err := platform.NativePickFiles("Add media files", "Video and audio", jobs.MediaExtensions); ok {
			e.acceptPaths(paths, err)
			return
		}
		// Android's picker takes one file at a time: gioui.org/x/explorer
		// has no multiple choice there.
		files, err := files.Pick(e.Ctx, e.App, files.PickOptions{Types: pickerTypes(), Multiple: !mobile()})
		if err != nil {
			if errors.Is(err, giode.ErrCanceled) || e.Ctx.Err() != nil {
				return
			}
			paths, err := platform.FallbackPickFiles(e.Ctx, jobs.MediaExtensions, err)
			e.acceptPaths(paths, err)
			return
		}
		picked := make([]store.PickedFile, len(files))
		for i, f := range files {
			picked[i] = store.PickedFile{Name: f.Name, Path: f.Path, Body: f.ReadCloser}
		}
		e.Store.AddPicked(picked)
	}()
}

// AddFolder picks a folder and adds every media file inside it.
func (e *Env) AddFolder() {
	go func() {
		dir, err := files.PickFolder(e.Ctx, e.App, files.FolderOptions{Title: "Add every media file in a folder"})
		if err != nil {
			if !errors.Is(err, giode.ErrCanceled) {
				e.App.Post(func() { e.Store.Toast(store.ToastError, "Couldn't open the folder picker: "+err.Error()) })
			}
			return
		}
		e.App.Post(func() { e.Store.AddPaths([]string{dir}) })
	}()
}

// PickOutputDir chooses where results go.
func (e *Env) PickOutputDir() {
	go func() {
		dir, err := files.PickFolder(e.Ctx, e.App, files.FolderOptions{Title: "Where should encoded files go?"})
		if err != nil {
			if !errors.Is(err, giode.ErrCanceled) {
				e.App.Post(func() { e.Store.Toast(store.ToastError, "Couldn't open the folder picker: "+err.Error()) })
			}
			return
		}
		e.App.Post(func() {
			e.Store.Update(func(s *settings.Settings) { s.Output.Dir = dir })
		})
	}()
}

func (e *Env) acceptPaths(paths []string, err error) {
	switch {
	case err == nil:
		e.App.Post(func() { e.Store.AddPaths(paths) })
	case !errors.Is(err, platform.ErrPickCanceled) && e.Ctx.Err() == nil:
		e.App.Post(func() { e.Store.Toast(store.ToastError, "Couldn't open the picker: "+err.Error()) })
	}
}
