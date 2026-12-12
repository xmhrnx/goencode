package recipe

import (
	"github.com/xmhrnx/giode/v2"

	"github.com/xmhrnx/goencode/internal/catalog"
	"github.com/xmhrnx/goencode/internal/ffmpeg"
	"github.com/xmhrnx/goencode/ui/fields"
	"github.com/xmhrnx/goencode/ui/session"
)

func audioCodecRows(env *session.Env) []giode.Element {
	s := env.Store
	st := s.Settings
	labels, values := codecChoices(s, ffmpeg.KindAudio)
	encLabels, encValues := encoderChoices(s, st.Audio.Codec, ffmpeg.KindAudio)
	p := s.AudioProfile()
	return []giode.Element{
		fields.OptionRow(fields.InfoLabel("a-codec", "Codec", codecHelp(s, st.Audio.Codec)),
			fields.Select("a-codec", labels, values, st.Audio.Codec, s.SetAudioCodec)),
		fields.OptionRow(fields.InfoLabel("a-encoder", "Encoder", p.Summary+" "+catalog.HelpEncoder(catalog.Codec(st.Audio.Codec, "").Label)),
			fields.Select("a-encoder", encLabels, encValues, st.Audio.Encoder, s.SetAudioEncoder)),
	}
}
