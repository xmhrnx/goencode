package views

import (
	"github.com/xmhrnx/giode/v2"

	"github.com/xmhrnx/goencode/ui/theme"
)

func (a *App) wide() giode.Element {
	env := a.env
	return giode.Stack(giode.Styles{Width: -1, Height: -1},
		a.top(false),
		giode.Row(giode.Styles{Width: -1, FlexGrow: 1, Wrap: giode.WrapNoWrap},
			giode.Box(giode.Styles{FlexGrow: 1, Height: -1}, a.files.Compact(false)),
			giode.Stack(giode.Styles{Width: theme.SidePanelWidth, Height: -1, Background: theme.Sunken, BorderColor: "theme.border", BorderWidth: 1},
				giode.Box(giode.Styles{Width: -1, FlexGrow: 1}, a.settings.Compact(false)),
				ActionBar(env, false)),
		),
	)
}
