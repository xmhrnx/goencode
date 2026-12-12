package recipe

import (
	"github.com/xmhrnx/giode/v2"

	"github.com/xmhrnx/goencode/internal/catalog"
	"github.com/xmhrnx/goencode/internal/settings"
	"github.com/xmhrnx/goencode/ui/fields"
	"github.com/xmhrnx/goencode/ui/session"
	"github.com/xmhrnx/goencode/ui/theme"
)

// trackRows picks all tracks, the first one, or tracks by language.
func trackRows(env *session.Env, prefix string, rule settings.TrackRule, langs string, onRule func(settings.TrackRule), onLangs func(string)) []giode.Element {
	kind := "audio"
	if prefix == "s" {
		kind = "subtitle"
	}
	// Stacked, with the full width: "Language" doesn't fit a third of
	// the narrow column beside the label.
	rows := []giode.Element{
		giode.Stack(giode.Styles{Gap: theme.S2, Width: -1},
			fields.InfoLabel(prefix+"-tracks", "Tracks", catalog.HelpTrackSelection(kind)),
			giode.Box(giode.Styles{Width: -1}, fields.Segmented(prefix+"-tracks", []string{"All", "First", "Language"},
				[]string{"all", "first", "languages"}, nil, string(rule), func(v string) { onRule(settings.TrackRule(v)) }))),
	}
	if rule == settings.TracksLanguages {
		rows = append(rows, fields.OptionRow(
			fields.InfoLabel(prefix+"-langs", "Languages", "Language codes to keep, separated by commas, as tagged in the file: eng, jpn, fre. If no tracks match, none of this type are kept."),
			fields.TextInput(prefix+"-langs", langs, "eng, jpn", onLangs)))
	}
	return rows
}
