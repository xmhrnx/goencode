package batch

import (
	"github.com/xmhrnx/giode/v2"

	"github.com/xmhrnx/goencode/internal/platform"
	"github.com/xmhrnx/goencode/ui/media"
	"github.com/xmhrnx/goencode/ui/theme"
)

func (l *FileList) cards() giode.Element {
	s := l.env.Store
	sel := s.SelectedItem()
	cards := make([]giode.Element, 0, len(s.Items))
	for _, it := range s.Items {
		it := it
		cards = append(cards, media.FileCard(media.FileCardProps{
			Item:     it,
			Plan:     s.Plan(it),
			Selected: sel != nil && sel.ID == it.ID && len(s.Items) > 1,
			Compact:  l.compact,
			CanOpen:  platform.CanOpen(it.Output),
			CanShow:  l.env.Desktop(),
			OnSelect: func() { s.Selected = it.ID },
			OnRemove: func() { giode.AfterLayout(func() { s.Remove(it.ID) }) },
			OnCancel: func() { s.Cancel(it.ID) },
			OnOpen:   func() { l.env.Open(it.Output) },
			OnReveal: func() { l.env.Reveal(it.Output) },
		}))
	}
	pad := giode.Inset{Top: theme.S1, Right: theme.S4, Bottom: theme.S5, Left: theme.S5}
	if l.compact {
		pad = giode.Inset{Top: theme.S1, Right: theme.S3, Bottom: theme.S4, Left: theme.S3}
	}
	return giode.Stack(giode.Styles{Gap: theme.S2 + 2, Width: -1, Padding: pad}, cards...)
}
