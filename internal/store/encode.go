package store

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"time"

	"github.com/xmhrnx/goencode/internal/ffmpeg"
	"github.com/xmhrnx/goencode/internal/jobs"
	"github.com/xmhrnx/goencode/internal/platform"
	"github.com/xmhrnx/goencode/internal/settings"
)

func (s *Store) taken(path string) bool {
	if !s.Settings.Output.Overwrite {
		// Every active output already has an exclusive reservation on disk.
		return false
	}
	for _, it := range s.Items {
		// Overwrite applies to old results, never other inputs or results
		// already claimed in this batch (even those that finished early).
		if settings.SamePath(it.Path, path) {
			return true
		}
		if (it.Status == jobs.Running || it.Status == jobs.Done) && settings.SamePath(it.Output, path) {
			return true
		}
	}
	return false
}

func (s *Store) run(it *jobs.Item) {
	fallback := ""
	if it.Imported {
		fallback = platform.OutputDir()
	}
	name := it.Path
	if it.Disc != nil {
		// A disc's result is named after it and goes beside its folder,
		// or, for the disc itself, which can't be written to, with
		// results from phones.
		parent := filepath.Dir(it.Path)
		if parent == it.Path || it.Disc.Root == filepath.VolumeName(it.Path)+string(filepath.Separator) {
			parent = platform.OutputDir()
		}
		name = filepath.Join(parent, fileName.Replace(it.Disc.Name)+".disc")
	}
	out := settings.OutputPath(name, s.Settings, fallback, s.taken)
	path, err := reserveOutput(out, s.Settings.Output.Overwrite)
	if err != nil {
		it.Status, it.Err = jobs.Failed, err.Error()
		return
	}
	input, inArgs := it.Source()
	args, _, dur, err := settings.Args(settings.Job{Input: input, InputArgs: inArgs, Picks: it.Picks, Info: it.Info, Output: path}, s.Settings, s.Caps)
	if err != nil {
		removeFile(path)
		it.Status, it.Err = jobs.Failed, err.Error()
		return
	}
	ctx, cancel := context.WithCancel(s.ctx)
	s.cancels[it.ID] = cancel
	it.Status, it.Output, it.Started = jobs.Running, out, time.Now()
	bins := s.Bins

	go func() {
		var last time.Time
		err := ffmpeg.Run(ctx, bins, args, dur, func(p ffmpeg.Progress) {
			if time.Since(last) < 150*time.Millisecond && p.Fraction < 1 {
				return
			}
			last = time.Now()
			s.host.Post(func() { it.Progress = p })
		})
		size, err := finishOutput(path, out, err)
		s.host.Post(func() {
			cancel()
			delete(s.cancels, it.ID)
			if it.Imported && s.Item(it.ID) == nil {
				removeFile(it.Path)
			}
			it.Finished = time.Now()
			var runErr *ffmpeg.RunError
			switch {
			case err == nil:
				it.Status, it.OutSize, it.Progress.Fraction = jobs.Done, size, 1
			case ffmpeg.IsCanceled(err):
				it.Status = jobs.Canceled
			case errors.As(err, &runErr):
				it.Status, it.Err, it.Log = jobs.Failed, runErr.Error(), runErr.Log
			default:
				it.Status, it.Err = jobs.Failed, err.Error()
			}
			s.pump()
		})
	}()
}

// fileName makes a disc's title safe as a file name: "Film: Part 2".
var fileName = strings.NewReplacer(": ", " - ", ":", "-", "/", "-", "\\", "-", "?", "", "*", "", "\"", "'", "<", "", ">", "", "|", "-")
