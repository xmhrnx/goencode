package views

import (
	"github.com/xmhrnx/giode/v2"

	"github.com/xmhrnx/goencode/ui/components"
	"github.com/xmhrnx/goencode/ui/recipe"
	"github.com/xmhrnx/goencode/ui/session"
	"github.com/xmhrnx/goencode/ui/theme"
)

// Header is the top bar under the window's title bar, or at the top of
// the screen on phones: the brand, theme and preferences, and the buttons
// that add files.
func Header(env *session.Env, compact bool) giode.Element {
	if compact {
		return giode.Row(giode.Styles{Width: -1, Align: giode.AlignCenter, Gap: theme.S2, Wrap: giode.WrapNoWrap,
			Padding: giode.Inset{Top: theme.S3, Right: theme.S3, Bottom: theme.S2, Left: theme.S4}},
			giode.Box(giode.Styles{FlexGrow: 1}, components.Logo(30, true)),
			giode.Row(giode.Styles{Gap: theme.S2, Align: giode.AlignCenter, Wrap: giode.WrapNoWrap}, headerActions(env, true)...),
		)
	}
	return giode.Row(giode.Styles{Width: -1, Align: giode.AlignCenter, Gap: theme.S4, Wrap: giode.WrapNoWrap,
		Padding: giode.SymmetricInset(theme.S5, theme.S3)},
		giode.Box(giode.Styles{FlexGrow: 1}, components.Logo(34, true)),
		giode.Box(giode.Styles{Width: 250}, recipe.ModeSwitch(env, "header")),
		giode.Row(giode.Styles{Gap: theme.S2, Align: giode.AlignCenter, Wrap: giode.WrapNoWrap}, headerActions(env, false)...),
	)
}
