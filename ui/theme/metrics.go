package theme

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/styles/properties"
)

// Spacing scale in dp.
const (
	S1 = 4
	S2 = 8
	S3 = 12
	S4 = 16
	S5 = 20
	S6 = 24
	S8 = 32
)

// Corner radii in dp.
const (
	RadiusSm = 8
	RadiusMd = 12
	RadiusLg = 16
	RadiusXl = 20
	Pill     = 999
)

// Layout breakpoints in dp.
const (
	// Compact is the phone layout: one column with tabs.
	Compact = 720
	// Wide puts the settings beside the file list.
	SidePanelWidth = 440
)

// Text styles.
var (
	Display = giode.Styles{FontSize: 22, FontWeight: giode.FontWeightBold, Color: "theme.text"}
	Title   = giode.Styles{FontSize: 16, FontWeight: giode.FontWeightSemiBold, Color: "theme.text"}
	Heading = giode.Styles{FontSize: 13.5, FontWeight: giode.FontWeightSemiBold, Color: "theme.text"}
	Body    = giode.Styles{FontSize: 13.5, Color: "theme.text"}
	Label   = giode.Styles{FontSize: 13, Color: "theme.text"}
	Caption = giode.Styles{FontSize: 12, Color: "theme.muted"}
	Micro   = giode.Styles{FontSize: 10.5, FontWeight: giode.FontWeightSemiBold, Color: "theme.muted", TextTransform: giode.TextTransformUppercase}
	Mono    = giode.Styles{FontSize: 12, FontFamily: "Go Mono", Color: "theme.muted"}
)

// Card is the style of a raised panel.
func Card() giode.Styles {
	return giode.Styles{
		Background:   Raised,
		BorderColor:  "theme.border",
		BorderWidth:  1,
		BorderRadius: RadiusLg,
		Padding:      giode.UniformInset(S4),
	}
}

// Field is the style of input fields and selects.
func Field() giode.Styles {
	return giode.Styles{
		Background:   Sunken,
		BorderColor:  "theme.border",
		BorderRadius: RadiusSm,
		Color:        "theme.text",
		FontSize:     13,
	}
}

// Panel fills its column and spaces the contents of a card.
func Panel(gap properties.Gap) giode.Styles {
	st := Card()
	st.Width, st.Gap = -1, gap
	return st
}

// TextField gives text and number inputs the same padding.
func TextField() giode.Styles {
	st := Field()
	st.Padding = giode.SymmetricInset(10, 7)
	return st
}

// SelectField fills the available control width.
func SelectField() giode.Styles {
	st := Field()
	st.Width = -1
	return st
}

// ScrollBar keeps the file and settings panels visually consistent.
func ScrollBar() giode.ScrollBar {
	return giode.ScrollBar{Width: 6, ThumbColor: Subtle, AutoHide: true}
}
