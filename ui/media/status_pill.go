package media

import (
	"github.com/xmhrnx/giode/v2"

	"github.com/xmhrnx/goencode/internal/jobs"
	"github.com/xmhrnx/goencode/ui/components"
)

// StatusPill shows where a file is: analyzing, ready, encoding, done...
func StatusPill(s jobs.Status) giode.Element {
	switch s {
	case jobs.Probing:
		return components.Pill(s.String(), "", "clock")
	case jobs.Ready:
		return components.Pill(s.String(), "info", "check")
	case jobs.Queued:
		return components.Pill(s.String(), "", "clock")
	case jobs.Running:
		return components.Pill(s.String(), "primary", "zap")
	case jobs.Done:
		return components.Pill(s.String(), "success", "check")
	case jobs.Canceled:
		return components.Pill(s.String(), "warning", "stop")
	default:
		return components.Pill(s.String(), "danger", "alert")
	}
}
