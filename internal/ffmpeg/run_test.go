package ffmpeg

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestProgressAfterLongLine(t *testing.T) {
	data := strings.Repeat("x", 2<<20) + "progress=end\nout_time_us=500000\nprogress=continue\n"
	var updates []Progress
	readProgress(strings.NewReader(data), time.Second, func(p Progress) { updates = append(updates, p) })
	if len(updates) != 1 || updates[0].Fraction != 0.5 {
		t.Fatalf("got progress %+v", updates)
	}
}

func TestRunErrorCause(t *testing.T) {
	cause := errors.New("exit status 1")
	err := &RunError{Err: cause, Log: []string{"invalid format"}}
	if !errors.Is(err, cause) || err.Error() != "invalid format" {
		t.Fatalf("lost cause or diagnostic: %+v", err)
	}
}
