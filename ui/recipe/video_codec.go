package recipe

import (
	"github.com/xmhrnx/giode/v2"

	"github.com/xmhrnx/goencode/internal/catalog"
	"github.com/xmhrnx/goencode/internal/ffmpeg"
	"github.com/xmhrnx/goencode/ui/fields"
	"github.com/xmhrnx/goencode/ui/session"
	"github.com/xmhrnx/goencode/ui/theme"
)

// codecRows are the codec and encoder dropdowns.
func codecRows(env *session.Env) []giode.Element {
	s := env.Store
	st := s.Settings
	labels, values := codecChoices(s, ffmpeg.KindVideo)
	encLabels, encValues := encoderChoices(s, st.Video.Codec, ffmpeg.KindVideo)
	codecName := catalog.Codec(st.Video.Codec, "").Label
	p := s.VideoProfile()
	rows := []giode.Element{
		fields.OptionRow(fields.InfoLabel("v-codec", "Codec", codecHelp(s, st.Video.Codec)),
			fields.Select("v-codec", labels, values, st.Video.Codec, s.SetVideoCodec)),
		fields.OptionRow(fields.InfoLabel("v-encoder", "Encoder", p.Summary+" "+catalog.HelpEncoder(codecName)),
			fields.Select("v-encoder", encLabels, encValues, st.Video.Encoder, s.SetVideoEncoder)),
	}
	if !s.HWReady {
		rows = append(rows, giode.Row(giode.Styles{Gap: 6, Align: giode.AlignCenter},
			giode.Spinner(giode.Styles{Width: 12, Color: "theme.muted"}),
			giode.Text("Testing GPU encoders…", theme.Caption)))
	}
	return rows
}
