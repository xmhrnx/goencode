package media

import (
	"fmt"

	"github.com/xmhrnx/giode/v2"

	"github.com/xmhrnx/goencode/internal/ffmpeg"
	"github.com/xmhrnx/goencode/ui/components"
)

// streamChips summarizes a file's streams: "HEVC 2160p", "2 audio" ...
func streamChips(info *ffmpeg.MediaInfo) []giode.Element {
	if info == nil {
		return nil
	}
	var chips []giode.Element
	if v, ok := info.Video(); ok {
		label := shortCodec(v.Codec)
		if v.Height > 0 {
			label += fmt.Sprintf(" · %dp", v.Height)
		}
		if v.FrameRate > 0 {
			label += fmt.Sprintf(" · %.3g fps", v.FrameRate)
		}
		if v.HDR {
			label += " · HDR"
		} else if v.BitDepth >= 10 {
			label += " · 10-bit"
		}
		chips = append(chips, components.Pill(label, "primary", "video"))
	}
	if a := info.StreamsOf(ffmpeg.KindAudio); len(a) > 0 {
		label := shortCodec(a[0].Codec)
		if a[0].Channels > 0 {
			label += " " + channels(a[0].Channels)
		}
		if len(a) > 1 {
			label += fmt.Sprintf(" +%d", len(a)-1)
		}
		chips = append(chips, components.Pill(label, "info", "speaker"))
	}
	if s := info.StreamsOf(ffmpeg.KindSubtitle); len(s) > 0 {
		chips = append(chips, components.Pill(fmt.Sprintf("%d subs", len(s)), "", "captions"))
	}
	if info.Chapters > 0 {
		chips = append(chips, components.Pill(fmt.Sprintf("%d chapters", info.Chapters), "", "bookmark"))
	}
	return chips
}
