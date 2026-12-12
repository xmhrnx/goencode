package views

import (
	"github.com/xmhrnx/giode/v2"

	"github.com/xmhrnx/goencode/ui/components"
	"github.com/xmhrnx/goencode/ui/session"
	"github.com/xmhrnx/goencode/ui/theme"
)

// headerActions builds the theme, preferences and import buttons.
func headerActions(env *session.Env, compact bool) []giode.Element {
	s := env.Store
	themeIcon, themeTip := "moon", "Switch to dark mode"
	if theme.IsDark() {
		themeIcon, themeTip = "sun", "Switch to light mode"
	}
	actions := []giode.Element{
		components.Button("theme", components.ButtonSpec{Icon: themeIcon, Kind: components.Ghost, Tooltip: themeTip, OnClick: func() {
			next := "dark"
			if theme.IsDark() {
				next = "light"
			}
			p := s.Prefs
			p.Theme = next
			s.SetPrefs(p)
			theme.Apply(next)
		}}),
		components.Button("prefs", components.ButtonSpec{Icon: "cog", Kind: components.Ghost, Tooltip: "Preferences", OnClick: env.OpenPrefs}),
	}
	if compact {
		return append(actions, components.Button("add-compact", components.ButtonSpec{Icon: "plus", Kind: components.Primary,
			Tooltip: "Add files", OnClick: env.AddFiles}))
	}
	if env.Desktop() {
		actions = append(actions, components.Button("add-folder", components.ButtonSpec{Label: "Folder", Icon: "folder", Kind: components.Secondary,
			Tooltip: "Add every media file in a folder", OnClick: env.AddFolder}))
	}
	return append(actions, components.Button("add", components.ButtonSpec{Label: "Add files", Icon: "plus", Kind: components.Primary,
		OnClick: env.AddFiles}))
}
