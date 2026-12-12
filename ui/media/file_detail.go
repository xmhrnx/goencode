package media

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/xmhrnx/giode/v2"

	"github.com/xmhrnx/goencode/internal/ffmpeg"
	"github.com/xmhrnx/goencode/internal/jobs"
	"github.com/xmhrnx/goencode/internal/store"
	"github.com/xmhrnx/goencode/ui/components"
	"github.com/xmhrnx/goencode/ui/theme"
)

// detail is the line under the chips: what will happen, the progress, the
// result or the error.
func (c *fileCard) detail() []giode.Element {
	p := c.props
	it := p.Item
	var out []giode.Element
	meta := []string{store.FormatBytes(it.Size)}
	if it.Info != nil && it.Info.Duration > 0 {
		meta = append([]string{ffmpeg.FormatDuration(it.Info.Duration)}, meta...)
	}

	switch it.Status {
	case jobs.Running:
		pr := it.Progress
		line := fmt.Sprintf("%s / %s", ffmpeg.FormatDuration(pr.Position), ffmpeg.FormatDuration(it.Info.Duration))
		if pr.Speed > 0 {
			line += fmt.Sprintf(" · %.1f×", pr.Speed)
		}
		if pr.ETA > 0 {
			line += " · " + ffmpeg.FormatDuration(pr.ETA) + " left"
		}
		if pr.Size > 0 {
			line += " · " + store.FormatBytes(pr.Size)
		}
		out = append(out, components.ProgressBar(pr.Fraction, 5), giode.Text(line, theme.Caption))
	case jobs.Done:
		ratio := ""
		if r := it.Ratio(); r > 0 {
			ratio = fmt.Sprintf(" (%+.0f%%)", (r-1)*100)
		}
		res := fmt.Sprintf("→ %s · %s%s · %s", filepath.Base(it.Output), store.FormatBytes(it.OutSize), ratio, ffmpeg.FormatDuration(it.Elapsed()))
		row := []giode.Element{giode.Box(giode.Styles{FlexGrow: 1}, giode.Text(res, theme.Caption.With(giode.Styles{Color: "theme.success", TextOverflow: giode.TextOverflowEllipsis})))}
		if p.CanOpen {
			row = append(row, components.Button(fmt.Sprint("open", it.ID), components.ButtonSpec{Icon: "play", Kind: components.Ghost, Small: true, Tooltip: "Play the result", OnClick: p.OnOpen}))
		}
		revealTip, revealIcon := "Show in folder", "folder"
		if !p.CanShow {
			revealTip, revealIcon = "Share or save", "share"
		}
		row = append(row, components.Button(fmt.Sprint("reveal", it.ID), components.ButtonSpec{Icon: revealIcon, Kind: components.Ghost, Small: true, Tooltip: revealTip, OnClick: p.OnReveal}))
		out = append(out, giode.Row(giode.Styles{Gap: 2, Align: giode.AlignCenter, Width: -1, Wrap: giode.WrapNoWrap}, row...))
	case jobs.Failed, jobs.Invalid:
		out = append(out, giode.Text(it.Err, theme.Caption.With(giode.Styles{Color: "theme.danger", MaxLines: 3})))
	default:
		if p.Plan != nil {
			if sum := p.Plan.Summary(); sum != "" {
				meta = append(meta, sum)
			}
		}
		out = append(out, giode.Text(strings.Join(meta, "  ·  "), theme.Caption.With(giode.Styles{MaxLines: 2})))
		if p.Plan != nil && it.Status != jobs.Queued {
			for _, w := range p.Plan.Warnings() {
				out = append(out, giode.Row(giode.Styles{Gap: 6, Align: giode.AlignCenter, Wrap: giode.WrapNoWrap},
					giode.Icon("alert", giode.Styles{Width: 12, Color: "theme.warning"}),
					giode.Text(w, theme.Caption.With(giode.Styles{Color: "theme.warning", MaxLines: 2}))))
			}
		}
	}
	return out
}
