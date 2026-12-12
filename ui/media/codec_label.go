package media

import (
	"fmt"
	"strings"

	"github.com/xmhrnx/goencode/internal/catalog"
)

func shortCodec(id string) string {
	l := catalog.Codec(id, "").Label
	if i := strings.Index(l, " / "); i > 0 {
		return l[:i]
	}
	if i := strings.Index(l, " ("); i > 0 {
		return l[:i]
	}
	return l
}

func channels(n int) string {
	switch n {
	case 1:
		return "mono"
	case 2:
		return "stereo"
	case 6:
		return "5.1"
	case 8:
		return "7.1"
	}
	return fmt.Sprintf("%dch", n)
}
