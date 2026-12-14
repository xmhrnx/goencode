package components

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/goencode/ui/theme"
)

func (sp ButtonSpec) styles(s giode.PressState) (giode.Styles, giode.Styles, int) {
	pad := giode.SymmetricInset(16, 10)
	size := 15
	font := giode.Styles{FontSize: 13.5, FontWeight: giode.FontWeightSemiBold}
	if sp.Small {
		pad, size, font.FontSize = giode.SymmetricInset(11, 7), 14, 12.5
	}
	if sp.Label == "" {
		pad = giode.UniformInset(8)
		if sp.Small {
			pad = giode.UniformInset(6)
		}
	}
	st := giode.Styles{Padding: pad, BorderRadius: theme.RadiusMd, Gap: theme.S2, Align: giode.AlignCenter,
		Justify: giode.JustifyCenter, Wrap: giode.WrapNoWrap, Cursor: giode.CursorPointer}
	if sp.Grow {
		st.Width = -1
	}
	var fg giode.Color
	switch sp.Kind {
	case Primary:
		fg = "#FFFFFF"
		st.BackgroundGradient = theme.Gradient(100)
		st.BoxShadow = giode.BoxShadow{Y: 6, Blur: 18, Color: "#7C5CFF55"}
		if s.Hovered {
			st.BoxShadow = giode.BoxShadow{Y: 8, Blur: 24, Color: "#7C5CFF88"}
		}
		if s.Pressed {
			st.Opacity = 0.85
		}
	case Secondary:
		fg = "theme.text"
		st.Background, st.BorderColor, st.BorderWidth = theme.Raised, "theme.border", 1
		if s.Hovered {
			st.Background, st.BorderColor = theme.Hover, theme.PrimaryLine
		}
	case Ghost:
		fg = "theme.muted"
		if s.Hovered {
			st.Background, fg = theme.Hover, "theme.text"
		}
	case Danger:
		bg, strong := theme.Tone("danger")
		fg, st.Background = strong, bg
		if s.Hovered {
			st.Background, fg = strong, "#FFFFFF"
		}
	}
	if sp.Disabled {
		st.Opacity, st.Cursor, st.BoxShadow = 0.45, giode.CursorNotAllowed, giode.BoxShadow{}
	}
	font.Color = fg
	return st, font, size
}
