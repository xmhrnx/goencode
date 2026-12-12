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

var vobPattern = regexp.MustCompile(`^VTS_(\d\d)_([1-9])\.VOB$`)

// openDVD picks the title set with the most video: the film. Its VOBs
// after VTS_NN_0 (the menus) are the film in order.
func openDVD(videoTS string) (*Title, error) {
	ents, err := os.ReadDir(videoTS)
	if err != nil {
		return nil, err
	}
	type set struct {
		files []string
		size  int64
	}
	sets := map[string]*set{}
	for _, e := range ents {
		m := vobPattern.FindStringSubmatch(strings.ToUpper(e.Name()))
		if m == nil {
			continue
		}
		fi, err := e.Info()
		if err != nil {
			continue
		}
		s := sets[m[1]]
		if s == nil {
			s = &set{}
			sets[m[1]] = s
		}
		s.files = append(s.files, filepath.Join(videoTS, e.Name()))
		s.size += fi.Size()
	}
	best := ""
	for id, s := range sets {
		if best == "" || s.size > sets[best].size || (s.size == sets[best].size && id < best) {
			best = id
		}
	}
	if best == "" {
		return nil, fmt.Errorf("no playable title on this DVD")
	}
	files := sets[best].files
	sort.Slice(files, func(i, j int) bool { return strings.ToUpper(files[i]) < strings.ToUpper(files[j]) })
	t := &Title{Kind: DVD, Files: files, Source: "VTS_" + best}
	if ifo := child(videoTS, "VTS_"+best+"_0.IFO"); ifo != "" {
		if data, err := os.ReadFile(ifo); err == nil {
			t.Duration, _ = ParseIFO(data)
		}
	}
	return t, nil
}

// ParseIFO reads a DVD title set's IFO and returns the running time of
// its longest program chain: the film's length.
func ParseIFO(b []byte) (time.Duration, error) {
	if len(b) < 0xD0 || string(b[:12]) != "DVDVIDEO-VTS" {
		return 0, fmt.Errorf("not a DVD title set")
	}
	sector := binary.BigEndian.Uint32(b[0xCC:])
	if sector == 0 || uint64(sector) > uint64(len(b)-8)/2048 {
		return 0, fmt.Errorf("title set has no program chains")
	}
	base := int(sector) * 2048
	n := int(binary.BigEndian.Uint16(b[base:]))
	var longest time.Duration
	for i := 0; i < n; i++ {
		srp := base + 8 + i*8
		if srp+8 > len(b) {
			break
		}
		offset := int(binary.BigEndian.Uint32(b[srp+4:]))
		if offset < 0 || offset > len(b)-base-8 {
			continue
		}
		pgc := base + offset
		if d := bcdTime(b[pgc+4 : pgc+8]); d > longest {
			longest = d
		}
	}
	return longest, nil
}

// bcdTime decodes a DVD playback time: hours, minutes, seconds and
// frames in BCD, with the frame rate in the top bits of the last byte.
func bcdTime(t []byte) time.Duration {
	bcd := func(v byte) int { return int(v>>4)*10 + int(v&0x0f) }
	d := time.Duration(bcd(t[0]))*time.Hour + time.Duration(bcd(t[1]))*time.Minute + time.Duration(bcd(t[2]))*time.Second
	fps := 25.0
	if t[3]>>6 == 3 {
		fps = 29.97
	}
	return d + time.Duration(float64(bcd(t[3]&0x3f))/fps*float64(time.Second))
}
