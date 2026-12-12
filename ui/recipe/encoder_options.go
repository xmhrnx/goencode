package recipe

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/accordion"

	"github.com/xmhrnx/goencode/internal/catalog"
	"github.com/xmhrnx/goencode/internal/ffmpeg"
	"github.com/xmhrnx/goencode/internal/settings"
	"github.com/xmhrnx/goencode/ui/components"
	"github.com/xmhrnx/goencode/ui/fields"
	"github.com/xmhrnx/goencode/ui/session"
	"github.com/xmhrnx/goencode/ui/theme"
)

// EncoderOptions lists the options of the chosen video or audio encoder:
// GoEncode's curated ones first, then under "More" the rest of what ffmpeg
// reports for that encoder, each with its explanation on hover.
func EncoderOptions(env *session.Env, kind ffmpeg.MediaKind) giode.Element {
	s := env.Store
	p, enc, get, set := s.VideoProfile(), s.Settings.Video.Encoder, (*settings.Settings).VideoOption, (*settings.Settings).SetVideoOption
	if kind == ffmpeg.KindAudio {
		p, enc, get, set = s.AudioProfile(), s.Settings.Audio.Encoder, (*settings.Settings).AudioOption, (*settings.Settings).SetAudioOption
	}
	control := func(o catalog.Option) giode.Element {
		key := o.Key
		return fields.OptionControl("opt/"+enc, o, get(&s.Settings, key), func(v string) {
			s.Update(func(x *settings.Settings) { set(x, key, v) })
		})
	}

	var simple []giode.Element
	more := 0
	for _, o := range p.Options {
		if o.Simple {
			simple = append(simple, control(o))
		} else {
			more++
		}
	}
	help := s.EncoderHelp(enc)
	extra := 0
	if help != nil {
		for _, av := range help.Options {
			if !p.IsManaged(av.Name) {
				extra++
			}
		}
	}

	rows := simple
	if len(rows) == 0 && more == 0 && extra == 0 {
		msg := p.Label + " has no options of its own."
		if help == nil {
			msg = "Reading " + p.Label + "'s options from ffmpeg…"
		}
		rows = append(rows, giode.Text(msg, theme.Caption))
	}
	if more > 0 || extra > 0 {
		acc := giode.Keyed("enc-more", enc, func() *accordion.Accordion {
			a := giode.Accordion(giode.Styles{Width: -1})
			if more > 0 {
				a.Item("More "+p.Label+" options", func() giode.Element {
					return giode.Stack(giode.Styles{Gap: theme.S3, Width: -1, Padding: giode.SymmetricInset(0, theme.S2)}, moreRows(env, kind, false)...)
				})
			}
			a.Item("All ffmpeg options", func() giode.Element {
				return giode.Stack(giode.Styles{Gap: theme.S3, Width: -1, Padding: giode.SymmetricInset(0, theme.S2)}, moreRows(env, kind, true)...)
			})
			return a
		})
		rows = append(rows, acc)
	}

	title, icon := "Encoder options", "tune"
	if kind == ffmpeg.KindAudio {
		title = "Audio encoder options"
	}
	return components.SectionCard(icon, title, p.Label+" · hover a name to learn what it does", nil, rows...)
}
