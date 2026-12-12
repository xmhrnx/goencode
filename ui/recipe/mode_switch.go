package recipe

import (
	"github.com/xmhrnx/giode/v2"

	"github.com/xmhrnx/goencode/ui/fields"
	"github.com/xmhrnx/goencode/ui/session"
)

// ModeSwitch flips between the simple settings (presets and one quality
// slider) and the advanced ones (every option of every codec). key keeps
// the header's and the phone layout's switches apart.
func ModeSwitch(env *session.Env, key string) giode.Element {
	s := env.Store
	mode := "simple"
	if s.Prefs.Advanced {
		mode = "advanced"
	}
	return fields.Segmented("mode-"+key, []string{"Simple", "Advanced"}, []string{"simple", "advanced"}, []string{"sparkle", "tune"}, mode,
		func(v string) { s.SetAdvanced(v == "advanced") })
}
