package recipe

import (
	"github.com/xmhrnx/giode/v2"

	"github.com/xmhrnx/goencode/internal/catalog"
	"github.com/xmhrnx/goencode/ui/fields"
	"github.com/xmhrnx/goencode/ui/session"
	"github.com/xmhrnx/goencode/ui/theme"
)

// ContainerPicker chooses the output format. Changing it drops codecs and
// settings the new format can't hold, so every list below only shows what
// fits.
func ContainerPicker(env *session.Env) giode.Element {
	s := env.Store
	c := catalog.ContainerByID(s.Settings.Container)
	labels, values := []string{}, []string{}
	for _, ct := range catalog.Containers {
		label := ct.Label + "  ·  ." + ct.Ext
		if ct.AudioOnly {
			label += "  ·  audio"
		}
		labels, values = append(labels, label), append(values, ct.ID)
	}
	return giode.Stack(theme.Card().With(giode.Styles{Gap: theme.S2, Width: -1}),
		fields.OptionRow(fields.InfoLabel("container/"+c.ID, "Format", catalog.HelpContainer(c)),
			fields.Select("container", labels, values, c.ID, s.SetContainer)),
		giode.Text(c.Description, theme.Caption),
	)
}
