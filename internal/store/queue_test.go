package store

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/xmhrnx/goencode/internal/ffmpeg"
	"github.com/xmhrnx/goencode/internal/jobs"
)

func TestEnqueueMixedBatch(t *testing.T) {
	for _, status := range []jobs.Status{jobs.Ready, jobs.Failed, jobs.Canceled} {
		t.Run(status.String(), func(t *testing.T) {
			info := &ffmpeg.MediaInfo{Duration: time.Minute}
			old := &jobs.Item{ID: 1, Status: jobs.Done, Output: "done.mp4", Info: info}
			next := &jobs.Item{ID: 2, Status: status, Info: info}
			s := Store{Items: []*jobs.Item{next, old}, Running: true}
			s.enqueue()
			if old.Status != jobs.Done || old.Output != "done.mp4" || next.Status != jobs.Queued {
				t.Fatalf("statuses %v, %v; previous output %q", next.Status, old.Status, old.Output)
			}
			if f, _, queued := s.Progress(); f != 0 || queued != 1 {
				t.Fatalf("progress %f, queued %d", f, queued)
			}
			var msg string
			s.Toast = func(_ ToastKind, body string) { msg = body }
			next.Status = jobs.Done
			s.finishBatch()
			if msg != "1 file encoded" {
				t.Fatalf("unexpected summary: %q", msg)
			}
			s.enqueue()
			if old.Status != jobs.Queued || next.Status != jobs.Queued {
				t.Fatal("starting a finished batch should requeue both files")
			}
		})
	}
}

func TestOverwriteProtectsBatch(t *testing.T) {
	s := Store{Items: []*jobs.Item{{Path: "source.mkv", Status: jobs.Done, Output: "done.mp4"}}}
	s.Settings.Output.Overwrite = true
	if !s.taken("source.mkv") || !s.taken("done.mp4") || s.taken("new.mp4") {
		t.Fatal("overwrite must protect inputs and completed outputs")
	}
}

func TestDiscardImports(t *testing.T) {
	dir := t.TempDir()
	s := Store{}
	for i, status := range []jobs.Status{jobs.Done, jobs.Invalid, jobs.Queued, jobs.Ready} {
		path := filepath.Join(dir, status.String())
		if err := os.WriteFile(path, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		s.Items = append(s.Items, &jobs.Item{ID: i + 1, Path: path, Status: status, Imported: status != jobs.Done})
	}
	s.ClearFinished()
	s.Remove(3)
	for _, status := range []jobs.Status{jobs.Invalid, jobs.Queued} {
		if _, err := os.Stat(filepath.Join(dir, status.String())); !os.IsNotExist(err) {
			t.Fatalf("discarded %s import remains: %v", status, err)
		}
	}
	for _, status := range []jobs.Status{jobs.Done, jobs.Ready} {
		if _, err := os.Stat(filepath.Join(dir, status.String())); err != nil {
			t.Fatal(err)
		}
	}
}
