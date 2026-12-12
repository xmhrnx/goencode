package recipe

import (
	"github.com/xmhrnx/goencode/internal/catalog"
	"github.com/xmhrnx/goencode/internal/ffmpeg"
	"github.com/xmhrnx/goencode/internal/settings"
	"github.com/xmhrnx/goencode/internal/store"
)

// Helpers shared by the settings views: the label/value lists their
// dropdowns show, built from what the container and ffmpeg allow.

func codecChoices(s *store.Store, kind ffmpeg.MediaKind) (labels, values []string) {
	c := catalog.ContainerByID(s.Settings.Container)
	for _, id := range settings.Codecs(s.Caps, c, kind) {
		desc := ""
		if cd := s.Caps.Codecs[id]; cd != nil {
			desc = cd.Description
		}
		labels = append(labels, catalog.Codec(id, desc).Label)
		values = append(values, id)
	}
	return
}

func codecHelp(s *store.Store, id string) string {
	desc := ""
	if cd := s.Caps.Codecs[id]; cd != nil {
		desc = cd.Description
	}
	c := catalog.ContainerByID(s.Settings.Container)
	return catalog.Codec(id, desc).Help + " Only codecs " + c.Label + " can hold are listed."
}

func encoderChoices(s *store.Store, codec string, kind ffmpeg.MediaKind) (labels, values []string) {
	for _, e := range settings.Encoders(s.Caps, codec) {
		p := settings.ProfileOf(s.Caps, e, kind)
		label := p.Label
		if p.Hardware != "" {
			label += "  ·  GPU"
		}
		labels = append(labels, label)
		values = append(values, e)
	}
	return
}
