package recipe

import (
	"strconv"

	"github.com/xmhrnx/giode/v2"

	"github.com/xmhrnx/goencode/internal/catalog"
	"github.com/xmhrnx/goencode/internal/settings"
	"github.com/xmhrnx/goencode/ui/components"
	"github.com/xmhrnx/goencode/ui/fields"
	"github.com/xmhrnx/goencode/ui/session"
	"github.com/xmhrnx/goencode/ui/theme"
)

// qualityRows are the rate control and its value.
func qualityRows(env *session.Env) []giode.Element {
	s := env.Store
	st := s.Settings
	p := s.VideoProfile()
	rc := p.RateControl(st.Video.RateControl)
	if rc == nil {
		return nil
	}
	labels, values := rateChoices(p)
	rows := []giode.Element{}
	if len(values) > 1 {
		rows = append(rows, fields.OptionRow(fields.InfoLabel("v-rc", "Rate control", catalog.HelpRateControl(p.Label)),
			fields.Select("v-rc/"+st.Video.Encoder, labels, values, rc.ID, s.SetVideoRateControl)))
	}
	switch {
	case rc.None:
		rows = append(rows, components.Notice("info", "info", rc.Help))
	case rc.Bitrate:
		rows = append(rows,
			giode.Stack(giode.Styles{Gap: theme.S2, Width: -1},
				fields.InfoLabel("v-bitrate", "Bitrate", rc.Help),
				fields.Slider("v-bitrate/"+st.Video.Encoder, float64(st.Video.Bitrate),
					fields.SliderSpec{Min: rc.Min, Max: min(rc.Max, 40000), Step: rc.Step, Format: kbps, LeftLabel: "Smaller file", RightLabel: "Higher quality"},
					func(v float64) { s.Update(func(x *settings.Settings) { x.Video.Bitrate = int(v) }) })),
			fields.OptionRow(fields.InfoLabel("v-maxrate", "Maximum bitrate",
				"Caps short peaks of the bitrate for streaming or devices with limited bandwidth. Empty: no cap."),
				fields.Number("v-maxrate", intText(st.Video.MaxBitrate), "No limit", "kb/s", 0, 0,
					func(t string) { s.Update(func(x *settings.Settings) { x.Video.MaxBitrate, _ = strconv.Atoi(t) }) })))
	default:
		spec := rateSlider(rc)
		spec.Hint = markFor(rc, st.Video.Quality)
		rows = append(rows, giode.Stack(giode.Styles{Gap: theme.S2, Width: -1},
			fields.InfoLabel("v-quality/"+st.Video.Encoder, "Quality", rc.Help),
			fields.Slider("v-quality/"+st.Video.Encoder+"/"+rc.ID, st.Video.Quality, spec,
				func(v float64) { s.Update(func(x *settings.Settings) { x.Video.Quality = v }) })))
	}
	return rows
}
