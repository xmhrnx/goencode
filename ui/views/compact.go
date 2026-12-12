package views

import (
	"fmt"

	"github.com/xmhrnx/giode/v2"

	"github.com/xmhrnx/goencode/ui/fields"
	"github.com/xmhrnx/goencode/ui/theme"
)

func (a *App) compact() giode.Element {
	env := a.env
	filesLabel := "Files"
	if n := len(env.Store.Items); n > 0 {
		filesLabel = fmt.Sprintf("Files · %d", n)
	}
	var body giode.Element = a.files.Compact(true)
	if a.tab == "settings" {
		body = a.settings.Compact(true)
	}
	return giode.Stack(giode.Styles{Width: -1, Height: -1},
		a.top(true),
		giode.Box(giode.Styles{Width: -1, Padding: giode.Inset{Top: theme.S2, Right: theme.S3, Bottom: theme.S1, Left: theme.S3}},
			fields.Segmented("tab", []string{filesLabel, "Settings"}, []string{"files", "settings"}, []string{"film", "tune"}, a.tab,
				func(v string) { a.tab = v })),
		giode.Box(giode.Styles{Width: -1, FlexGrow: 1}, body),
		ActionBar(env, true),
	)
}
