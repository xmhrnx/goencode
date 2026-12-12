package views

import (
	"github.com/xmhrnx/giode/v2"

	"github.com/xmhrnx/goencode/ui/theme"
)

// gutter keeps a sheet's content clear of its scroll bar.
func gutter(view func() giode.Element) func() giode.Element {
	return func() giode.Element {
		return giode.Box(giode.Styles{Width: -1, Padding: giode.Inset{Right: theme.S3, Bottom: theme.S4}}, view())
	}
}
