package views

import (
	"strings"

	"github.com/xmhrnx/giode/v2"

	"github.com/xmhrnx/goencode/ui/session"
	"github.com/xmhrnx/goencode/ui/theme"
)

// hardwareInfo names the GPU encoders that passed their test.
func hardwareInfo(env *session.Env) giode.Element {
	s := env.Store
	if !s.HWReady {
		return giode.Row(giode.Styles{Gap: 6, Align: giode.AlignCenter},
			giode.Spinner(giode.Styles{Width: 12, Color: "theme.muted"}),
			giode.Text("Checking hardware acceleration…", theme.Caption))
	}
	hw := s.Caps.WorkingHardware()
	if len(hw) == 0 {
		return giode.Row(giode.Styles{Gap: 6, Align: giode.AlignCenter},
			giode.Icon("chip", giode.Styles{Width: 13, Color: "theme.muted"}),
			giode.Text("No GPU encoder available · encoding on the CPU", theme.Caption))
	}
	return giode.Tooltip(
		giode.Row(giode.Styles{Gap: 6, Align: giode.AlignCenter},
			giode.Icon("chip", giode.Styles{Width: 13, Color: "theme.success"}),
			giode.Text("GPU ready · "+strings.Join(hw, ", "), giode.Styles{FontSize: 12, Color: "theme.text", MaxLines: 1})),
		"These hardware encoders passed a test encode on this machine. Pick one as the encoder (marked GPU) or use the GPU preset; ffmpeg "+s.Bins.Version+".",
		giode.Styles{MaxWidth: 280})
}
