package store

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/xmhrnx/goencode/internal/ffmpeg"
	"github.com/xmhrnx/goencode/internal/jobs"
	"github.com/xmhrnx/goencode/internal/settings"
)

type testHost chan func()

func (h testHost) Post(fn func())                 { h <- fn }
func (testHost) Notify(string, string) error      { return nil }
func (testHost) KeepAlive(string) (func(), error) { return func() {}, nil }

// TestBatchOverwrite exercises the store's FFmpeg path twice. Losing the
// source between runs must leave the first successful result intact.
func TestBatchOverwrite(t *testing.T) {
	if testing.Short() {
		t.Skip("short mode")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	bins, err := ffmpeg.Locate(ctx, "")
	if errors.Is(err, ffmpeg.ErrNotFound) || errors.Is(err, ffmpeg.ErrUnsupported) {
		t.Skip(err)
	}
	if err != nil {
		t.Fatal(err)
	}
	src := filepath.Join(t.TempDir(), "tone.wav")
	if data, err := exec.CommandContext(ctx, bins.FFmpeg, "-f", "lavfi", "-i", "sine=d=0.25", src).CombinedOutput(); err != nil {
		t.Fatalf("generate sample: %v\n%s", err, data)
	}
	info, err := ffmpeg.Probe(ctx, bins, src)
	if err != nil {
		t.Fatal(err)
	}
	caps, err := ffmpeg.Detect(ctx, bins)
	if err != nil {
		t.Fatal(err)
	}
	item := &jobs.Item{ID: 1, Path: src, Info: info, Status: jobs.Ready}
	h := make(testHost, 8)
	s := Store{ctx: ctx, host: h, Engine: EngineReady, Bins: bins, Caps: caps,
		Settings: settings.Default(), Items: []*jobs.Item{item},
		cancels: make(map[int]context.CancelFunc), Toast: func(ToastKind, string) {}}
	s.Settings.Output.Overwrite = true
	run := func(want jobs.Status) {
		t.Helper()
		s.Start()
		for s.Running {
			select {
			case fn := <-h:
				fn()
			case <-ctx.Done():
				t.Fatal(ctx.Err())
			}
		}
		if item.Status != want {
			t.Fatalf("got %s, want %s (%s)", item.Status, want, item.Err)
		}
	}
	t.Run("short preview", func(t *testing.T) {
		s.StartPreview(item.ID, time.Second, 10*time.Second)
		for s.Preview.State == PreviewRunning {
			select {
			case fn := <-h:
				fn()
			case <-ctx.Done():
				t.Fatal(ctx.Err())
			}
		}
		if s.Preview.State != PreviewDone {
			t.Fatalf("preview failed: %s", s.Preview.Err)
		}
		defer removeFile(s.Preview.Output)
		if s.Preview.Length != info.Duration || s.Preview.Start != 0 {
			t.Fatalf("preview at %v for %v, want entire %v source", s.Preview.Start, s.Preview.Length, info.Duration)
		}
	})
	run(jobs.Done)
	out := item.Output
	before, err := os.ReadFile(out)
	if err != nil || len(before) == 0 {
		t.Fatalf("read result: %d bytes, %v", len(before), err)
	}
	if err := os.Remove(src); err != nil {
		t.Fatal(err)
	}
	run(jobs.Failed)
	after, err := os.ReadFile(out)
	if item.Output != out || err != nil || !bytes.Equal(before, after) {
		t.Fatalf("failed retry did not preserve %q: target %q, error %v", out, item.Output, err)
	}
}
