package panels

import (
	"testing"

	"github.com/xmhrnx/goencode/internal/jobs"
	"github.com/xmhrnx/goencode/internal/store"
	"github.com/xmhrnx/goencode/ui/session"
)

func TestPreviewWithoutMediaInfo(t *testing.T) {
	s := &store.Store{Items: []*jobs.Item{{ID: 1, Status: jobs.Probing}}}
	panel := NewPreviewPanel(&session.Env{Store: s})
	if panel.View() == nil {
		t.Fatal("expected a placeholder while probing")
	}
}
