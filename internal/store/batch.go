package store

import (
	"fmt"

	"github.com/xmhrnx/goencode/internal/jobs"
)

func (s *Store) finishBatch() {
	s.Running = false
	if s.release != nil {
		s.release()
		s.release = nil
	}
	done, failed := 0, 0
	var saved int64
	for _, it := range s.Items {
		if !s.batch[it.ID] {
			continue
		}
		switch it.Status {
		case jobs.Done:
			done++
			saved += it.Size - it.OutSize
		case jobs.Failed:
			failed++
		}
	}
	s.batch = nil
	if done+failed == 0 {
		s.Toast(ToastInfo, "Encoding stopped")
		return
	}
	msg := plural(done, "file") + " encoded"
	if failed > 0 {
		msg += fmt.Sprintf(", %d failed", failed)
	}
	if saved > 0 {
		msg += " · " + FormatBytes(saved) + " saved"
	}
	kind := ToastSuccess
	if failed > 0 {
		kind = ToastWarning
	}
	s.Toast(kind, msg)
	if s.Prefs.Notify && done+failed > 0 {
		s.host.Notify("GoEncode finished", msg)
	}
}

// Progress is the batch's overall progress, weighted by duration.
func (s *Store) Progress() (fraction float64, running, queued int) {
	var total, done float64
	for _, it := range s.Items {
		if !s.batch[it.ID] || it.Info == nil {
			continue
		}
		d := it.Info.Duration.Seconds()
		switch it.Status {
		case jobs.Running:
			running++
			total += d
			done += d * it.Progress.Fraction
		case jobs.Queued:
			queued++
			total += d
		case jobs.Done:
			if s.Running {
				total += d
				done += d
			}
		}
	}
	if total == 0 {
		return 0, running, queued
	}
	return done / total, running, queued
}

func plural(n int, noun string) string {
	if n == 1 {
		return "1 " + noun
	}
	return fmt.Sprintf("%d %ss", n, noun)
}

// FormatBytes prints a size: 1.4 GB, 312 MB.
func FormatBytes(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for m := n / unit; m >= unit; m /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(n)/float64(div), "KMGTPE"[exp])
}
