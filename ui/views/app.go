package views

import (
	"gioui.org/layout"
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/sheet"

	"github.com/xmhrnx/goencode/internal/store"
	"github.com/xmhrnx/goencode/ui/batch"
	"github.com/xmhrnx/goencode/ui/panels"
	"github.com/xmhrnx/goencode/ui/recipe"
	"github.com/xmhrnx/goencode/ui/session"
	"github.com/xmhrnx/goencode/ui/theme"
)

// App is the root of the window. On wide screens the files sit on the left
// and the settings on the right; on phones a switch flips between them.
type App struct {
	env      *session.Env
	files    *batch.FileList
	settings *recipe.SettingsPanel
	preview  *panels.PreviewPanel
	prefs    *panels.PrefsPanel
	toasts   *giode.ToasterElement
	prefsSh  *sheet.Sheet
	pvSheet  *sheet.Sheet
	tab      string
}

// NewApp builds the root view and routes the store's messages to toasts.
func NewApp(env *session.Env) *App {
	a := &App{env: env, tab: "files"}
	a.files = batch.NewFileList(env)
	a.settings = recipe.NewSettingsPanel(env)
	a.preview = panels.NewPreviewPanel(env)
	a.prefs = panels.NewPrefsPanel(env)
	a.toasts = giode.Toaster().Placement(giode.ToastBottomCenter)
	a.prefsSh = giode.Sheet(&env.PrefsOpen, gutter(a.prefs.View), giode.Styles{Background: "theme.background", Padding: giode.SymmetricInset(theme.S5, theme.S3)}).
		Title("Preferences").Adaptive(true)
	a.pvSheet = giode.Sheet(&env.PreviewOpen, gutter(a.preview.View), giode.Styles{Background: "theme.background", Padding: giode.SymmetricInset(theme.S5, theme.S3)}).
		Title("Preview").Adaptive(true).Dismissible(true)
	kinds := map[store.ToastKind]giode.ToastKind{
		store.ToastInfo: giode.ToastInfo, store.ToastSuccess: giode.ToastSuccess,
		store.ToastWarning: giode.ToastWarning, store.ToastError: giode.ToastError,
	}
	env.Store.Toast = func(k store.ToastKind, msg string) { a.toasts.Show(kinds[k], msg) }
	return a
}

func (a *App) Layout(gtx layout.Context) layout.Dimensions {
	return giode.Box(giode.Styles{Width: -1, Height: -1, Background: "theme.background"},
		giode.Responsive(
			giode.Breakpoint{MaxWidth: theme.Compact, Name: "compact", View: a.compact},
			giode.Breakpoint{View: a.wide},
		),
		a.prefsSh, a.pvSheet, a.toasts,
	).Layout(gtx)
}
