package panels

import (
	"fmt"

	"github.com/xmhrnx/giode/v2"

	"github.com/xmhrnx/goencode/internal/ffmpeg"
	"github.com/xmhrnx/goencode/internal/platform"
	"github.com/xmhrnx/goencode/internal/store"
	"github.com/xmhrnx/goencode/ui/components"
	"github.com/xmhrnx/goencode/ui/media"
	"github.com/xmhrnx/goencode/ui/theme"
)

func (p *PreviewPanel) results(sourceSize int64) []giode.Element {
	env := p.env
	pv := &env.Store.Preview
	speed := "—"
	if pv.Took > 0 {
		speed = fmt.Sprintf("%.1f×", pv.Length.Seconds()/pv.Took.Seconds())
	}
	ratio := ""
	if sourceSize > 0 && pv.Projected > 0 {
		ratio = fmt.Sprintf("%.0f%% of the source", float64(pv.Projected)/float64(sourceSize)*100)
	}
	out := pv.Output
	actions := []giode.Element{}
	if platform.CanOpen(out) {
		actions = append(actions, components.Button("pv-open", components.ButtonSpec{Label: "Play clip", Icon: "play", Kind: components.Secondary, Small: true,
			OnClick: func() { env.Open(out) }}))
	}
	shareLabel := "Show in folder"
	if !env.Desktop() {
		shareLabel = "Share clip"
	}
	actions = append(actions, components.Button("pv-share", components.ButtonSpec{Label: shareLabel, Icon: "share", Kind: components.Ghost, Small: true,
		OnClick: func() { env.Reveal(out) }}))

	rows := []giode.Element{
		giode.Row(giode.Styles{Gap: theme.S2, Width: -1},
			components.StatTile("gauge", "Speed", speed, "of real time"),
			components.StatTile("file", "Clip size", store.FormatBytes(pv.Size), ffmpeg.FormatDuration(pv.Length)),
			components.StatTile("layers", "Full file ≈", store.FormatBytes(pv.Projected), ratio)),
	}
	if pv.Before != nil || pv.After != nil {
		rows = append(rows, media.CompareView(pv.Before, pv.After))
	}
	rows = append(rows, giode.Row(giode.Styles{Gap: theme.S2}, actions...))
	return rows
}
