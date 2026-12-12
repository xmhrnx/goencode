package store

import (
	"context"
	"os"
	"time"

	"github.com/xmhrnx/goencode/internal/disc"
	"github.com/xmhrnx/goencode/internal/ffmpeg"
	"github.com/xmhrnx/goencode/internal/jobs"
	"github.com/xmhrnx/goencode/internal/platform"
)

// probe reads a file's streams and a thumbnail in the background, a few
// files at a time: a dropped folder can hold hundreds. A disc folder's
// main title is found first.
func (s *Store) probe(it *jobs.Item) {
	bins := s.Bins
	path := it.Path
	go func() {
		select {
		case s.probes <- struct{}{}:
			defer func() { <-s.probes }()
		case <-s.ctx.Done():
			return
		}
		var title *disc.Title
		input, inArgs := path, []string(nil)
		if fi, err := os.Stat(path); err == nil && fi.IsDir() {
			var err error
			if title, err = disc.Open(path); err == nil {
				input, inArgs, err = title.Input(platform.PreviewDir())
			}
			if err != nil {
				s.host.Post(func() { it.Status, it.Err = jobs.Invalid, err.Error() })
				return
			}
		}
		ctx, cancel := context.WithTimeout(s.ctx, 90*time.Second)
		defer cancel()
		info, err := ffmpeg.Probe(ctx, bins, input, inArgs...)
		if err == nil && title != nil {
			if title.Duration > 0 {
				info.Duration = title.Duration
			}
			discLanguages(ctx, bins, title, info)
		}
		s.host.Post(func() {
			if title != nil {
				it.Disc, it.Input, it.InputArgs = title, input, inArgs
				it.Name, it.Size = title.Name+" ("+title.Kind.String()+")", title.Size
			}
			if err != nil {
				it.Status, it.Err = jobs.Invalid, err.Error()
				return
			}
			it.Info, it.Status = info, jobs.Ready
		})
		if err != nil {
			return
		}
		if _, ok := info.Video(); ok {
			at := info.Duration / 10
			if at > 30*time.Second {
				at = 30 * time.Second
			}
			if img, err := ffmpeg.Frame(ctx, bins, input, at, 320, inArgs...); err == nil {
				s.host.Post(func() { it.Thumb = img })
			}
		}
	}()
}

// discLanguages labels a Blu-ray's tracks with the languages in its
// playlist, matched by PID. The concat demuxer that joins several clips
// hides the PIDs, so they're read from the first clip, whose streams
// come in the same order.
func discLanguages(ctx context.Context, bins ffmpeg.Binaries, title *disc.Title, info *ffmpeg.MediaInfo) {
	if len(title.Languages) == 0 {
		return
	}
	pids := map[int]int{}
	for _, st := range info.Streams {
		pids[st.Index] = st.PID
	}
	if len(title.Files) > 1 {
		if first, err := ffmpeg.Probe(ctx, bins, title.Files[0]); err == nil {
			for _, st := range first.Streams {
				pids[st.Index] = st.PID
			}
		}
	}
	for i, st := range info.Streams {
		if lang := title.Languages[pids[st.Index]]; lang != "" && st.Language == "" {
			info.Streams[i].Language = lang
		}
	}
}
