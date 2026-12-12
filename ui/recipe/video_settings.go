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

// VideoSettings is the advanced video tab: copy or encode, codec, encoder,
// quality, picture size and rate, and the encoder's own options.
func VideoSettings(env *session.Env) giode.Element {
	s := env.Store
	st := s.Settings
	c := catalog.ContainerByID(st.Container)
	if !c.Holds(ffmpeg.KindVideo) {
		return components.SectionCard("video", "Video", c.Label+" is an audio format", nil,
			components.Notice("info", "info", c.Label+" can't hold video, so the video is left out. Pick a video format to keep it."))
	}

	mode := fields.Segmented("video-mode",
		[]string{"Encode", "Copy", "Off"}, []string{"encode", "copy", "drop"}, nil, string(st.Video.Mode),
		func(v string) { s.Update(func(x *settings.Settings) { x.Video.Mode = settings.StreamMode(v) }) })

	rows := []giode.Element{mode}
	switch st.Video.Mode {
	case settings.ModeCopy:
		rows = append(rows,
			components.Notice("success", "zap", "The video is copied bit for bit: no quality loss, and remuxing takes seconds."),
			fields.OptionRow(fields.InfoLabel("v-fallback", "Convert if it can't be copied", catalog.HelpCopyFallback("video")),
				fields.Switch("v-fallback", st.Video.CopyFallback, func(on bool) { s.Update(func(x *settings.Settings) { x.Video.CopyFallback = on }) })))
		if st.Video.CopyFallback {
			rows = append(rows, codecRows(env)...)
		}
	case settings.ModeEncode:
		rows = append(rows, codecRows(env)...)
		rows = append(rows, qualityRows(env)...)
	default:
		rows = append(rows, components.Notice("info", "info", "No video in the output: only audio and subtitles are kept."))
	}

	cards := []giode.Element{components.SectionCard("video", "Video", "How the picture is stored", nil, rows...)}
	if st.Video.Mode == settings.ModeEncode {
		cards = append(cards, pictureCard(env), EncoderOptions(env, ffmpeg.KindVideo))
	}
	return giode.Stack(giode.Styles{Gap: theme.S3, Width: -1}, cards...)
}
