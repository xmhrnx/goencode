package batch

import (
	"gioui.org/layout"
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/scroll"

	"github.com/xmhrnx/goencode/ui/components"
	"github.com/xmhrnx/goencode/ui/session"
	"github.com/xmhrnx/goencode/ui/theme"
)

// FileList is the batch: a header with totals and the file cards, or the
// drop zone while it's empty.
type FileList struct {
	env     *session.Env
	scroll  *scroll.Scroll
	compact bool
}

// NewFileList creates the file list.
func NewFileList(env *session.Env) *FileList {
	l := &FileList{env: env}
	l.scroll = giode.Scroll(l.cards, giode.Styles{ScrollBar: giode.ScrollBar{Width: 6, ThumbColor: theme.Subtle, AutoHide: true}})
	return l
}

// Compact switches to the phone layout of the cards.
func (l *FileList) Compact(on bool) *FileList {
	l.compact = on
	return l
}

func (l *FileList) Layout(gtx layout.Context) layout.Dimensions {
	s := l.env.Store
	if len(s.Items) == 0 {
		_, dragging := l.env.App.FileDrag()
		return components.DropZone(components.DropZoneProps{
			Dragging: dragging, CanDrop: l.env.Desktop(), CanAddDir: l.env.Desktop(),
			OnAdd: l.env.AddFiles, OnAddFolder: l.env.AddFolder,
		}).Layout(gtx)
	}
	return giode.Stack(giode.Styles{Width: -1, Height: -1},
		l.header(),
		giode.Box(giode.Styles{Width: -1, FlexGrow: 1}, l.scroll),
	).Layout(gtx)
}
