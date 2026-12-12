package views

import (
	"github.com/xmhrnx/giode/v2"
)

// top is the header: the brand, the mode switch and the actions.
func (a *App) top(compact bool) giode.Element {
	if compact {
		return Header(a.env, true)
	}
	return giode.Stack(giode.Styles{Width: -1}, Header(a.env, false), giode.Divider(giode.Styles{Color: "theme.border"}))
}
