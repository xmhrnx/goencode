package store

import (
	"time"

	"github.com/xmhrnx/goencode/internal/ffmpeg"
	"github.com/xmhrnx/goencode/internal/jobs"
)

// Start queues every ready file (and failed or canceled ones, to retry)
// and starts encoding them with the current recipe.
func (s *Store) Start() {
	if !s.Ready() || s.Running {
		return
	}
	s.enqueue()
	n := len(s.batch)
	if n == 0 {
		s.Toast(ToastInfo, "Add some files first")
		return
	}
	s.Running = true
	if release, err := s.host.KeepAlive("Encoding " + plural(n, "file")); err == nil {
		s.release = release
	}
	s.pump()
}

// enqueue decides whether to restart finished items before changing any
// statuses, so results don't depend on the order of files in the list.
func (s *Store) enqueue() {
	restart := s.restartDone()
	s.batch = make(map[int]bool)
	for _, it := range s.Items {
		switch it.Status {
		case jobs.Ready, jobs.Failed, jobs.Canceled, jobs.Done:
			if it.Status == jobs.Done && !restart {
				continue
			}
			it.Status, it.Err, it.Log, it.Progress = jobs.Queued, "", nil, ffmpeg.Progress{}
			it.Output = ""
			it.Started, it.Finished, it.OutSize = time.Time{}, time.Time{}, 0
			s.batch[it.ID] = true
		}
	}
}

// restartDone reports whether finished files are encoded again: only when
// nothing else is waiting, so pressing Start after a batch redoes it.
func (s *Store) restartDone() bool {
	for _, it := range s.Items {
		if it.Status == jobs.Ready || it.Status == jobs.Failed || it.Status == jobs.Canceled {
			return false
		}
	}
	return true
}

// Stop cancels every queued and running encode.
func (s *Store) Stop() {
	for _, it := range s.Items {
		if it.Status == jobs.Queued {
			it.Status = jobs.Canceled
		}
	}
	for _, cancel := range s.cancels {
		cancel()
	}
}

// Cancel stops one file.
func (s *Store) Cancel(id int) {
	it := s.Item(id)
	if it == nil {
		return
	}
	if it.Status == jobs.Queued {
		it.Status = jobs.Canceled
		s.pump()
	}
	if cancel, ok := s.cancels[id]; ok {
		cancel()
	}
}

// pump starts queued files up to the concurrency limit and ends the batch
// when nothing is left.
func (s *Store) pump() {
	limit := max(1, s.Prefs.Concurrency)
	for _, it := range s.Items {
		if len(s.cancels) >= limit {
			return
		}
		if it.Status == jobs.Queued {
			s.run(it)
		}
	}
	if len(s.cancels) == 0 && s.Running {
		s.finishBatch()
	}
}
