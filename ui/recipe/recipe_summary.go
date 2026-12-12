package recipe

import (
	"github.com/xmhrnx/giode/v2"

	"github.com/xmhrnx/goencode/internal/catalog"
	"github.com/xmhrnx/goencode/internal/settings"
	"github.com/xmhrnx/goencode/ui/components"
	"github.com/xmhrnx/goencode/ui/session"
	"github.com/xmhrnx/goencode/ui/theme"
)

// recipeSummary shows what the current recipe does in a row of pills.
func recipeSummary(env *session.Env) giode.Element {
	s := env.Store
	st := s.Settings
	c := catalog.ContainerByID(st.Container)
	pills := []giode.Element{components.Pill(c.Label, "primary", "box")}
	switch st.Video.Mode {
	case settings.ModeCopy:
		pills = append(pills, components.Pill("Video copied", "success", "zap"))
	case settings.ModeEncode:
		label := catalog.Codec(st.Video.Codec, "").Label + " · " + s.VideoProfile().Label
		tone := "muted"
		if s.VideoProfile().Hardware != "" {
			tone = "success"
		}
		pills = append(pills, components.Pill(label, tone, "film"))
	}
	switch st.Audio.Mode {
	case settings.ModeCopy:
		pills = append(pills, components.Pill("Audio copied", "success", "zap"))
	case settings.ModeEncode:
		label := catalog.Codec(st.Audio.Codec, "").Label
		if rc := s.AudioProfile().RateControl(st.Audio.RateControl); rc != nil && rc.Bitrate {
			label += " · " + kbps(float64(st.Audio.Bitrate))
		}
		pills = append(pills, components.Pill(label, "muted", "music"))
	}
	return giode.Stack(theme.Card().With(giode.Styles{Gap: theme.S2, Width: -1}),
		giode.Row(giode.Styles{Width: -1, Align: giode.AlignCenter, Wrap: giode.WrapNoWrap},
			giode.Box(giode.Styles{FlexGrow: 1}, giode.Text("Recipe", theme.Label)),
			components.Button("customize", components.ButtonSpec{Label: "Customize", Icon: "tune", Kind: components.Ghost, Small: true,
				Tooltip: "Open the in-depth settings", OnClick: func() { s.SetAdvanced(true) }})),
		giode.Row(giode.Styles{Gap: 6, Width: -1}, pills...),
	)
}
