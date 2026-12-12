package batch

import (
	"fmt"

	"github.com/xmhrnx/giode/v2"

	"github.com/xmhrnx/goencode/internal/ffmpeg"
	"github.com/xmhrnx/goencode/internal/jobs"
	"github.com/xmhrnx/goencode/internal/store"
	"github.com/xmhrnx/goencode/ui/components"
	"github.com/xmhrnx/goencode/ui/theme"
)

func (l *FileList) header() giode.Element {
	s := l.env.Store
	count, size, dur := s.Totals()
	summary := fmt.Sprintf("%d file", count)
	if count != 1 {
		summary += "s"
	}
	summary += " · " + store.FormatBytes(size)
	if dur > 0 {
		summary += " · " + ffmpeg.FormatDuration(dur)
	}
	finished := 0
	for _, it := range s.Items {
		if it.Status == jobs.Done || it.Status == jobs.Failed || it.Status == jobs.Canceled || it.Status == jobs.Invalid {
			finished++
		}
	}
	actions := []giode.Element{}
	if finished > 0 {
		actions = append(actions, components.Button("clear-finished", components.ButtonSpec{Label: "Clear finished", Icon: "check", Kind: components.Ghost, Small: true,
			OnClick: s.ClearFinished}))
	}
	actions = append(actions, components.Button("clear-all", components.ButtonSpec{Icon: "trash", Kind: components.Ghost, Small: true,
		Tooltip: "Remove all files", Disabled: s.Running, OnClick: s.ClearAll}))

	pad := giode.Inset{Top: theme.S2, Right: theme.S4, Bottom: theme.S2, Left: theme.S5}
	if l.compact {
		pad = giode.SymmetricInset(theme.S4, theme.S2)
	}
	return giode.Row(giode.Styles{Width: -1, Align: giode.AlignCenter, Gap: theme.S2, Wrap: giode.WrapNoWrap, Padding: pad},
		giode.Stack(giode.Styles{FlexGrow: 1, Gap: 2},
			giode.Text("Files", theme.Title),
			giode.Text(summary, theme.Caption)),
		giode.Row(giode.Styles{Gap: 2, Align: giode.AlignCenter, Wrap: giode.WrapNoWrap}, actions...),
	)
}
