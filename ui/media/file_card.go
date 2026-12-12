package media

import (
	"fmt"

	"gioui.org/layout"
	"github.com/xmhrnx/giode/v2"

	"github.com/xmhrnx/goencode/internal/jobs"
	"github.com/xmhrnx/goencode/internal/settings"
	"github.com/xmhrnx/goencode/ui/components"
	"github.com/xmhrnx/goencode/ui/theme"
)

// FileCardProps is what a file card shows and does.
type FileCardProps struct {
	Item     *jobs.Item
	Plan     *settings.Plan
	Selected bool
	Compact  bool
	CanOpen  bool // the result plays in another app
	CanShow  bool // the result can be shown in a file manager; otherwise it's shared
	OnSelect func()
	OnRemove func()
	OnCancel func()
	OnOpen   func()
	OnReveal func() // shows the result in the file manager, or shares it
}

type fileCard struct {
	press *giode.PressableElement
	props FileCardProps
}

// FileCard is one file in the batch: thumbnail, streams, what the recipe
// will do with it, and its progress or result.
func FileCard(p FileCardProps) giode.Element {
	c := giode.Keyed("file-card", p.Item.ID, func() *fileCard {
		c := &fileCard{}
		c.press = giode.Pressable(c.content).OnClick(func(giode.ClickEvent) {
			if c.props.OnSelect != nil {
				c.props.OnSelect()
			}
		})
		return c
	})
	c.props = p
	c.press.Label(p.Item.Name)
	return c
}

func (c *fileCard) Layout(gtx layout.Context) layout.Dimensions { return c.press.Layout(gtx) }

func (c *fileCard) content(s giode.PressState) giode.Element {
	p := c.props
	it := p.Item
	st := theme.Card().With(giode.Styles{Padding: giode.UniformInset(theme.S3), Gap: theme.S3, Width: -1, Wrap: giode.WrapNoWrap,
		Transition: giode.StyleTransition{Duration: 120e6}})
	if s.Hovered {
		st.Background = theme.Hover
	}
	if p.Selected {
		st.BorderColor, st.BorderWidth = theme.PrimaryLine, 1
		st.Background = theme.PrimarySoft
	}

	thumbW, thumbH := 124, 70
	if p.Compact {
		thumbW, thumbH = 88, 50
	}
	icon := "film"
	if it.Info != nil {
		if _, ok := it.Info.Video(); !ok {
			icon = "music"
		}
	}
	thumb := Thumbnail(it.Thumb, thumbW, thumbH, icon)
	if it.Status == jobs.Running {
		pct := fmt.Sprintf("%d%%", int(it.Progress.Fraction*100))
		thumb = giode.Box(giode.Styles{Position: giode.PositionRelative}, thumb,
			giode.Box(giode.Styles{Position: giode.PositionAbsolute, Left: giode.Flush, Top: giode.Flush, Right: giode.Flush, Bottom: giode.Flush,
				Background: "#0008", BorderRadius: theme.RadiusMd, Align: giode.AlignCenter, Justify: giode.JustifyCenter},
				giode.Text(pct, giode.Styles{Color: "#fff", FontSize: 15, FontWeight: giode.FontWeightBold})))
	}

	actions := []giode.Element{StatusPill(it.Status)}
	if it.Status.Active() {
		actions = append(actions, components.Button(fmt.Sprint("cancel", it.ID), components.ButtonSpec{Icon: "stop", Kind: components.Ghost, Small: true, Tooltip: "Stop this file", OnClick: p.OnCancel}))
	} else {
		actions = append(actions, components.Button(fmt.Sprint("remove", it.ID), components.ButtonSpec{Icon: "x", Kind: components.Ghost, Small: true, Tooltip: "Remove from the list", OnClick: p.OnRemove}))
	}

	title := giode.Row(giode.Styles{Gap: theme.S2, Align: giode.AlignCenter, Width: -1, Wrap: giode.WrapNoWrap},
		giode.Box(giode.Styles{FlexGrow: 1},
			giode.Text(it.Name, giode.Styles{FontSize: 13.5, FontWeight: giode.FontWeightSemiBold, Color: "theme.text", TextOverflow: giode.TextOverflowEllipsis})),
		giode.Row(giode.Styles{Gap: 2, Align: giode.AlignCenter, Wrap: giode.WrapNoWrap}, actions...),
	)

	body := []giode.Element{title}
	if chips := streamChips(it.Info); len(chips) > 0 {
		body = append(body, giode.Row(giode.Styles{Gap: 6, Wrap: giode.WrapWrap}, chips...))
	}
	body = append(body, c.detail()...)

	return giode.Row(st, thumb, giode.Stack(giode.Styles{Gap: 7, FlexGrow: 1}, body...))
}
