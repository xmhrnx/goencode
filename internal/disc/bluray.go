package disc

import (
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

// openBluRay picks the playlist with the most distinct video whose clips
// are all present: the film, rather than trailers, menus and extras. A
// clip played over and over (a menu's background, looped for hours)
// counts once. Discs that hide the film among decoy playlists of the same
// length play the first of them.
func openBluRay(bdmv string) (*Title, error) {
	plDir, streamDir := child(bdmv, "PLAYLIST"), child(bdmv, "STREAM")
	ents, err := os.ReadDir(plDir)
	if err != nil {
		return nil, err
	}
	sort.Slice(ents, func(i, j int) bool { return ents[i].Name() < ents[j].Name() })
	var best *Title
	var bestDistinct time.Duration
	for _, e := range ents {
		if !strings.EqualFold(filepath.Ext(e.Name()), ".mpls") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(plDir, e.Name()))
		if err != nil {
			continue
		}
		pl, err := ParseMPLS(data)
		if err != nil || len(pl.Clips) == 0 {
			continue
		}
		files := make([]string, 0, len(pl.Clips))
		for _, c := range pl.Clips {
			f := child(streamDir, c+".m2ts")
			if f == "" {
				f = child(streamDir, c+".mts")
			}
			if f == "" {
				files = nil
				break
			}
			files = append(files, f)
		}
		if files == nil {
			continue
		}
		if best == nil || pl.Distinct > bestDistinct {
			best = &Title{Kind: BluRay, Files: files, Duration: pl.Duration, Source: e.Name(), Languages: pl.Languages}
			bestDistinct = pl.Distinct
		}
	}
	if best == nil {
		return nil, fmt.Errorf("no playable title on this Blu-ray")
	}
	best.Name = bluRayName(bdmv)
	return best, nil
}

// Playlist is what a Blu-ray playlist plays.
type Playlist struct {
	Clips     []string // clip names, "00010", in order
	Duration  time.Duration
	Distinct  time.Duration  // the running time with each clip counted once
	Languages map[int]string // by PID, from the first play item
}

var clipID = regexp.MustCompile(`^[0-9]{5}$`)

// ParseMPLS reads a Blu-ray playlist: the clips it plays, in order, how
// long it runs and the languages of its audio and subtitle streams.
func ParseMPLS(b []byte) (Playlist, error) {
	var pl Playlist
	if len(b) < 20 || string(b[:4]) != "MPLS" {
		return pl, fmt.Errorf("not a Blu-ray playlist")
	}
	start := int(binary.BigEndian.Uint32(b[8:12]))
	if start < 0 || start > len(b)-10 {
		return pl, fmt.Errorf("playlist is cut short")
	}
	n := int(binary.BigEndian.Uint16(b[start+6:]))
	p := start + 10
	var ticks, distinct uint64 // 45 kHz
	seen := map[string]bool{}
	for i := 0; i < n; i++ {
		if p > len(b)-22 {
			return pl, fmt.Errorf("playlist is cut short")
		}
		size := int(binary.BigEndian.Uint16(b[p:]))
		if size < 20 || size > len(b)-p-2 {
			return pl, fmt.Errorf("invalid play item length %d", size)
		}
		end := p + 2 + size
		clip := string(b[p+2 : p+7])
		if !clipID.MatchString(clip) {
			return pl, fmt.Errorf("invalid Blu-ray clip identifier %q", clip)
		}
		pl.Clips = append(pl.Clips, clip)
		in := binary.BigEndian.Uint32(b[p+14:])
		out := binary.BigEndian.Uint32(b[p+18:])
		if out > in {
			ticks += uint64(out - in)
			if !seen[clip] {
				distinct += uint64(out - in)
			}
		}
		seen[clip] = true
		if i == 0 {
			pl.Languages = stnLanguages(b[:end], p)
		}
		p = end
	}
	pl.Duration = clipDuration(ticks)
	pl.Distinct = clipDuration(distinct)
	return pl, nil
}

// Split 45 kHz timestamps before scaling to avoid overflow on long loops.
func clipDuration(ticks uint64) time.Duration {
	return time.Duration(ticks/45000)*time.Second + time.Duration(ticks%45000)*time.Second/45000
}

// stnLanguages reads the stream table of the play item at p: each
// stream's PID and, for audio and subtitles, its language code.
func stnLanguages(b []byte, p int) map[int]string {
	q := p + 34 // past the play item's fixed fields
	if q > len(b) {
		return nil
	}
	if b[p+12]&0x10 != 0 { // multi-angle: skip the other angles' clips
		if q+2 > len(b) {
			return nil
		}
		if b[q] == 0 {
			return nil
		}
		q += 2 + (int(b[q])-1)*10
	}
	if q+16 > len(b) {
		return nil
	}
	count := 0
	for _, c := range b[q+4 : q+11] {
		count += int(c)
	}
	q += 16
	langs := map[int]string{}
	for i := 0; i < count && q < len(b); i++ {
		// stream_entry: its type, then the PID at a type-dependent place.
		entry := q + 1
		size := int(b[q])
		if size < 3 || size > len(b)-entry {
			break
		}
		pid := -1
		switch b[entry] {
		case 1:
			pid = int(binary.BigEndian.Uint16(b[entry+1:]))
		case 2:
			if size < 5 {
				return langs
			}
			pid = int(binary.BigEndian.Uint16(b[entry+3:]))
		case 3, 4:
			if size < 4 {
				return langs
			}
			pid = int(binary.BigEndian.Uint16(b[entry+2:]))
		}
		q = entry + size
		// stream_attributes: the coding type, then the language for
		// audio (after a format byte), subtitles and menus.
		if q >= len(b) {
			break
		}
		attr, alen := q+1, int(b[q])
		if attr+alen > len(b) || alen < 1 {
			break
		}
		lang := ""
		switch t := b[attr]; {
		case (t >= 0x80 && t <= 0x86) || t == 0xA1 || t == 0xA2:
			if alen >= 5 {
				lang = string(b[attr+2 : attr+5])
			}
		case t == 0x90 || t == 0x91:
			if alen >= 4 {
				lang = string(b[attr+1 : attr+4])
			}
		case t == 0x92:
			if alen >= 5 {
				lang = string(b[attr+2 : attr+5])
			}
		}
		if pid >= 0 && lang != "" && strings.Trim(lang, "\x00 ") != "" {
			langs[pid] = strings.ToLower(lang)
		}
		q = attr + alen
	}
	return langs
}

var bdName = regexp.MustCompile(`<di:name>([^<]+)</di:name>`)

// bluRayName is the title in the disc's metadata, when it has some.
func bluRayName(bdmv string) string {
	meta := child(bdmv, "META")
	if meta == "" {
		return ""
	}
	dl := child(meta, "DL")
	if dl == "" {
		return ""
	}
	ents, _ := os.ReadDir(dl)
	for _, e := range ents {
		if !strings.HasPrefix(strings.ToLower(e.Name()), "bdmt_") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dl, e.Name()))
		if err != nil {
			continue
		}
		if m := bdName.FindSubmatch(data); m != nil {
			return strings.TrimSpace(string(m[1]))
		}
	}
	return ""
}
