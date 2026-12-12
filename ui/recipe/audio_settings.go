package recipe

import (
	"github.com/xmhrnx/giode/v2"

	"github.com/xmhrnx/goencode/internal/catalog"
	"github.com/xmhrnx/goencode/internal/ffmpeg"
	"github.com/xmhrnx/goencode/internal/settings"
	"github.com/xmhrnx/goencode/ui/components"
	"github.com/xmhrnx/goencode/ui/fields"
	"github.com/xmhrnx/goencode/ui/session"
	"github.com/xmhrnx/goencode/ui/theme"
)

// AudioSettings is the advanced audio tab: which tracks, copy or encode,
// codec, encoder, bitrate or quality, channels, sample rate and loudness.
func AudioSettings(env *session.Env) giode.Element {
	s := env.Store
	st := s.Settings
	c := catalog.ContainerByID(st.Container)
	if !c.Holds(ffmpeg.KindAudio) {
		return components.SectionCard("music", "Audio", c.Label+" has no sound", nil,
			components.Notice("info", "info", c.Label+" can't hold audio, so it's left out."))
	}

	mode := fields.Segmented("audio-mode",
		[]string{"Encode", "Copy", "Off"}, []string{"encode", "copy", "drop"}, nil, string(st.Audio.Mode),
		func(v string) { s.Update(func(x *settings.Settings) { x.Audio.Mode = settings.StreamMode(v) }) })

	rows := []giode.Element{mode}
	if st.Audio.Mode != settings.ModeDrop {
		rows = append(rows, trackRows(env, "a", st.Audio.Tracks, st.Audio.Languages,
			func(r settings.TrackRule) { s.Update(func(x *settings.Settings) { x.Audio.Tracks = r }) },
			func(l string) { s.Update(func(x *settings.Settings) { x.Audio.Languages = l }) })...)
	}
	switch st.Audio.Mode {
	case settings.ModeCopy:
		rows = append(rows,
			components.Notice("success", "zap", "Audio is copied untouched."),
			fields.OptionRow(fields.InfoLabel("a-fallback", "Convert if it can't be copied", catalog.HelpCopyFallback("audio")),
				fields.Switch("a-fallback", st.Audio.CopyFallback, func(on bool) { s.Update(func(x *settings.Settings) { x.Audio.CopyFallback = on }) })))
		if st.Audio.CopyFallback {
			rows = append(rows, audioCodecRows(env)...)
		}
	case settings.ModeEncode:
		rows = append(rows, audioCodecRows(env)...)
		rows = append(rows, audioQualityRows(env)...)
	default:
		rows = append(rows, components.Notice("info", "info", "The output will be silent."))
	}

	cards := []giode.Element{components.SectionCard("music", "Audio", "Tracks, codec and sound", nil, rows...)}
	if st.Audio.Mode != settings.ModeDrop {
		// The selected file's tracks come first: picking them is what a
		// file with several is opened here for.
		if tracks := FileTracks(env, ffmpeg.KindAudio); tracks != nil {
			cards = append([]giode.Element{tracks}, cards...)
		}
	}
	if st.Audio.Mode == settings.ModeEncode {
		cards = append(cards, soundCard(env), EncoderOptions(env, ffmpeg.KindAudio))
	}
	return giode.Stack(giode.Styles{Gap: theme.S3, Width: -1}, cards...)
}
