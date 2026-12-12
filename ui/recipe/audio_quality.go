package recipe

import (
	"github.com/xmhrnx/giode/v2"

	"github.com/xmhrnx/goencode/internal/catalog"
	"github.com/xmhrnx/goencode/internal/settings"
	"github.com/xmhrnx/goencode/ui/components"
	"github.com/xmhrnx/goencode/ui/fields"
	"github.com/xmhrnx/goencode/ui/session"
	"github.com/xmhrnx/goencode/ui/theme"
)

func audioQualityRows(env *session.Env) []giode.Element {
	s := env.Store
	st := s.Settings
	p := s.AudioProfile()
	rc := p.RateControl(st.Audio.RateControl)
	if rc == nil {
		return nil
	}
	var rows []giode.Element
	if labels, values := rateChoices(p); len(values) > 1 {
		rows = append(rows, fields.OptionRow(fields.InfoLabel("a-rc", "Rate control", catalog.HelpRateControl(p.Label)),
			fields.Select("a-rc/"+st.Audio.Encoder, labels, values, rc.ID, s.SetAudioRateControl)))
	}
	switch {
	case rc.None:
		rows = append(rows, components.Notice("info", "info", rc.Help))
	case rc.Bitrate:
		rows = append(rows, giode.Stack(giode.Styles{Gap: theme.S2, Width: -1},
			fields.InfoLabel("a-bitrate/"+st.Audio.Encoder, "Bitrate", rc.Help),
			fields.Slider("a-bitrate/"+st.Audio.Encoder, float64(st.Audio.Bitrate),
				fields.SliderSpec{Min: rc.Min, Max: min(rc.Max, 640), Step: rc.Step, Format: kbps, LeftLabel: "Smaller file", RightLabel: "Higher quality",
					Hint: markFor(rc, float64(st.Audio.Bitrate))},
				func(v float64) { s.Update(func(x *settings.Settings) { x.Audio.Bitrate = int(v) }) })))
	default:
		spec := rateSlider(rc)
		spec.Hint = markFor(rc, st.Audio.Quality)
		rows = append(rows, giode.Stack(giode.Styles{Gap: theme.S2, Width: -1},
			fields.InfoLabel("a-quality/"+st.Audio.Encoder, "Quality", rc.Help),
			fields.Slider("a-quality/"+st.Audio.Encoder+"/"+rc.ID, st.Audio.Quality, spec,
				func(v float64) { s.Update(func(x *settings.Settings) { x.Audio.Quality = v }) })))
	}
	return rows
}
