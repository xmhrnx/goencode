package recipe

import (
	"github.com/xmhrnx/giode/v2"

	"github.com/xmhrnx/goencode/internal/catalog"
	"github.com/xmhrnx/goencode/internal/settings"
	"github.com/xmhrnx/goencode/ui/components"
	"github.com/xmhrnx/goencode/ui/fields"
	"github.com/xmhrnx/goencode/ui/session"
)

// ExtrasSettings keeps or strips chapters and metadata.
func ExtrasSettings(env *session.Env) giode.Element {
	s := env.Store
	st := s.Settings
	return components.SectionCard("bookmark", "Chapters & metadata", "What travels with the streams", nil,
		fields.OptionRow(fields.InfoLabel("x-chapters", "Keep chapters", catalog.HelpChapters()),
			fields.Switch("x-chapters", st.Chapters.Keep, func(on bool) { s.Update(func(x *settings.Settings) { x.Chapters.Keep = on }) })),
		fields.OptionRow(fields.InfoLabel("x-meta", "Keep metadata", catalog.HelpMetadata()),
			fields.Switch("x-meta", st.Metadata.Keep, func(on bool) { s.Update(func(x *settings.Settings) { x.Metadata.Keep = on }) })),
	)
}
