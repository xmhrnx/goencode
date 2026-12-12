package recipe

import (
	"github.com/xmhrnx/giode/v2"

	"github.com/xmhrnx/goencode/internal/catalog"
	"github.com/xmhrnx/goencode/internal/ffmpeg"
	"github.com/xmhrnx/goencode/internal/settings"
	"github.com/xmhrnx/goencode/ui/fields"
	"github.com/xmhrnx/goencode/ui/session"
	"github.com/xmhrnx/goencode/ui/theme"
)

// moreRows builds the rows inside the accordion each frame, so they show
// current values: the curated non-simple options, or the raw ffmpeg ones.
func moreRows(env *session.Env, kind ffmpeg.MediaKind, raw bool) []giode.Element {
	s := env.Store
	p, enc, get, set := s.VideoProfile(), s.Settings.Video.Encoder, (*settings.Settings).VideoOption, (*settings.Settings).SetVideoOption
	if kind == ffmpeg.KindAudio {
		p, enc, get, set = s.AudioProfile(), s.Settings.Audio.Encoder, (*settings.Settings).AudioOption, (*settings.Settings).SetAudioOption
	}
	var opts []catalog.Option
	if raw {
		if help := s.EncoderHelp(enc); help != nil {
			for _, av := range help.Options {
				if !p.IsManaged(av.Name) {
					opts = append(opts, catalog.FromAVOption(av))
				}
			}
		}
		if len(opts) == 0 {
			return []giode.Element{giode.Text("ffmpeg reports no further options for "+p.Label+".", theme.Caption)}
		}
	} else {
		for _, o := range p.Options {
			if !o.Simple {
				opts = append(opts, o)
			}
		}
	}
	rows := make([]giode.Element, 0, len(opts))
	for _, o := range opts {
		key := o.Key
		rows = append(rows, fields.OptionControl("opt/"+enc, o, get(&s.Settings, key), func(v string) {
			s.Update(func(x *settings.Settings) { set(x, key, v) })
		}))
	}
	return rows
}
