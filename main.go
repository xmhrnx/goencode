// Command goencode is GoEncode: a cross-platform app that remuxes, encodes
// and transcodes batches of media files with ffmpeg.
package main

import (
	"context"
	_ "embed"
	"github.com/xmhrnx/goencode/internal/selfupdate"
	"image"
	"log"
	"os"

	"github.com/xmhrnx/giode/v2"

	"github.com/xmhrnx/goencode/internal/store"
	"github.com/xmhrnx/goencode/ui/icons"
	"github.com/xmhrnx/goencode/ui/session"
	"github.com/xmhrnx/goencode/ui/theme"
	"github.com/xmhrnx/goencode/ui/views"
)

// icon is the window icon; giode build also makes the app icons from it.
//
//go:embed assets/icon.png
var icon []byte

func main() {
	giode.UseGofont()
	theme.Install()
	icons.Register()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var st *store.Store
	app := giode.New(giode.Config{
		Title:     "GoEncode",
		Resizable: true,
		// The system's own frame, colored like the app and light or dark
		// with its theme (Windows 11 and macOS; Windows 10 and GNOME take
		// only light or dark).
		NativeFrame: giode.NativeFrame{
			Appearance: giode.FrameAppearanceTheme,
			TitleBar:   "theme.background",
			TitleText:  "theme.text",
			Border:     "theme.border",
		},
		Size:       image.Pt(1280, 820),
		MinSize:    image.Pt(380, 560),
		Background: "theme.background",
		Icon:       icon,
		OnFileDrop: func(paths []string) { st.AddPaths(paths) },
		OnSystemThemeChange: func(bool) {
			if st.Prefs.Theme == "" || st.Prefs.Theme == "system" {
				theme.Apply("system")
			}
		},
	})

	st = store.New(ctx, storeHost{app})
	theme.Apply(st.Prefs.Theme)
	env := &session.Env{Store: st, App: app, Ctx: ctx}
	root := views.NewApp(env)
	// Files passed on the command line ("Open with GoEncode") join the batch.
	if len(os.Args) > 1 {
		st.AddPaths(os.Args[1:])
	}

	defer selfupdate.Config().Start().Stop()
	if err := app.Run(func() giode.Element { return root }); err != nil {
		log.Fatal(err)
	}
}
