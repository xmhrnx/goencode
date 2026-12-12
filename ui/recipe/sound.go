package recipe

import (
	"strconv"

	"github.com/xmhrnx/giode/v2"

	"github.com/xmhrnx/goencode/internal/catalog"
	"github.com/xmhrnx/goencode/internal/settings"
	"github.com/xmhrnx/goencode/ui/components"
	"github.com/xmhrnx/goencode/ui/fields"
	"github.com/xmhrnx/goencode/ui/session"
)

// soundCard holds channels, sample rate and loudness normalization.
func soundCard(env *session.Env) giode.Element {
	s := env.Store
	st := s.Settings
	enc := s.AudioProfile().Label

	chLabels, chValues := []string{}, []string{}
	for _, c := range channelChoices {
		chLabels, chValues = append(chLabels, c.label), append(chValues, strconv.Itoa(c.n))
	}
	srLabels, srValues := []string{"Same as source"}, []string{"0"}
	rates := []string{"8000", "16000", "22050", "24000", "32000", "44100", "48000", "88200", "96000", "192000"}
	if h := s.EncoderHelp(st.Audio.Encoder); h != nil && len(h.SampleRates) > 0 {
		rates = h.SampleRates
	}
	for _, r := range rates {
		n, _ := strconv.Atoi(r)
		srLabels = append(srLabels, strconv.FormatFloat(float64(n)/1000, 'f', -1, 64)+" kHz")
		srValues = append(srValues, r)
	}

	return components.SectionCard("speaker", "Sound", "Channels, sample rate and loudness", nil,
		fields.OptionRow(fields.InfoLabel("a-ch", "Channels", catalog.HelpChannels(enc)),
			fields.Select("a-ch", chLabels, chValues, strconv.Itoa(st.Audio.Channels),
				func(v string) { s.Update(func(x *settings.Settings) { x.Audio.Channels, _ = strconv.Atoi(v) }) })),
		fields.OptionRow(fields.InfoLabel("a-sr/"+st.Audio.Encoder, "Sample rate", catalog.HelpSampleRate(enc)),
			fields.Select("a-sr/"+st.Audio.Encoder, srLabels, srValues, strconv.Itoa(st.Audio.SampleRate),
				func(v string) { s.Update(func(x *settings.Settings) { x.Audio.SampleRate, _ = strconv.Atoi(v) }) })),
		fields.OptionRow(fields.InfoLabel("a-loud", "Normalize loudness", catalog.HelpLoudness()),
			fields.Switch("a-loud", st.Audio.Loudnorm, func(on bool) { s.Update(func(x *settings.Settings) { x.Audio.Loudnorm = on }) })),
	)
}
