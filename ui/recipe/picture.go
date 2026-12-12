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

// pictureCard holds size, frame rate, and pixel format.
func pictureCard(env *session.Env) giode.Element {
	s := env.Store
	st := s.Settings
	enc := s.VideoProfile().Label

	resLabels, resValues := []string{}, []string{}
	for _, r := range resolutions {
		resLabels, resValues = append(resLabels, r.label), append(resValues, strconv.Itoa(r.height))
	}
	fpsLabels, fpsValues := []string{}, []string{}
	for _, f := range frameRates {
		fpsLabels, fpsValues = append(fpsLabels, f.label), append(fpsValues, strconv.FormatFloat(f.rate, 'f', -1, 64))
	}
	var formats []string
	if h := s.EncoderHelp(st.Video.Encoder); h != nil {
		formats = h.PixelFormats
	}
	pixLabels, pixValues := []string{"Automatic"}, []string{""}
	for _, f := range formats {
		pixLabels, pixValues = append(pixLabels, f), append(pixValues, f)
	}

	rows := []giode.Element{
		fields.OptionRow(fields.InfoLabel("v-res", "Resolution", catalog.HelpResolution(enc)),
			fields.Select("v-res", resLabels, resValues, strconv.Itoa(st.Video.Height),
				func(v string) { s.Update(func(x *settings.Settings) { x.Video.Height, _ = strconv.Atoi(v) }) })),
		fields.OptionRow(fields.InfoLabel("v-fps", "Frame rate", catalog.HelpFrameRate(enc)),
			fields.Select("v-fps", fpsLabels, fpsValues, strconv.FormatFloat(st.Video.FrameRate, 'f', -1, 64),
				func(v string) {
					s.Update(func(x *settings.Settings) { x.Video.FrameRate, _ = strconv.ParseFloat(v, 64) })
				})),
	}
	if len(formats) > 1 {
		rows = append(rows, fields.OptionRow(fields.InfoLabel("v-pix/"+st.Video.Encoder, "Pixel format", catalog.HelpPixelFormat(enc, formats)),
			fields.Select("v-pix/"+st.Video.Encoder, pixLabels, pixValues, st.Video.PixelFormat,
				func(v string) { s.Update(func(x *settings.Settings) { x.Video.PixelFormat = v }) })))
	}
	rows = append(rows, fields.OptionRow(fields.InfoLabel("v-hwdec", "Hardware decoding", catalog.HelpHWDecode()),
		fields.Switch("v-hwdec", st.Video.HWDecode, func(on bool) { s.Update(func(x *settings.Settings) { x.Video.HWDecode = on }) })))
	return components.SectionCard("image", "Picture", "Size, motion and color", nil, rows...)
}
