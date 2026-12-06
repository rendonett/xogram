package importer

import (
	"bytes"
	"encoding/binary"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf16"

	"xogram-music-api/internal/model"
)

const MaxImportFileBytes = 4 * 1024 * 1024 // 4 MiB hard cap

var (
	reExtInf     = regexp.MustCompile(`^#EXTINF:\s*(-?\d+)\s*,\s*(.+)$`)
	rePlsTitle   = regexp.MustCompile(`(?i)^Title(\d+)\s*=\s*(.+)$`)
	rePlsLen     = regexp.MustCompile(`(?i)^Length(\d+)\s*=\s*(-?\d+)$`)
	reDashPair   = regexp.MustCompile(`\s+[-–—]\s+`)
	reDzPlaylist = regexp.MustCompile(`(?i)deezer\.com/(?:[a-z]{2}/)?playlist/(\d+)`)
	reDzAlbum    = regexp.MustCompile(`(?i)deezer\.com/(?:[a-z]{2}/)?album/(\d+)`)
	reDzArtist   = regexp.MustCompile(`(?i)deezer\.com/(?:[a-z]{2}/)?artist/(\d+)`)
)

// DecodeTextAuto decodes UTF-8 (with or without BOM), UTF-16LE BOM, or UTF-16BE BOM.
func DecodeTextAuto(raw []byte) (string, error) {
	if len(raw) > MaxImportFileBytes {
		return "", fmt.Errorf("file exceeds 4 MB limit (%d bytes)", len(raw))
	}
	if len(raw) >= 2 && raw[0] == 0xFF && raw[1] == 0xFE {
		return decodeUTF16(raw[2:], binary.LittleEndian), nil
	}
	if len(raw) >= 2 && raw[0] == 0xFE && raw[1] == 0xFF {
		return decodeUTF16(raw[2:], binary.BigEndian), nil
	}
	if len(raw) >= 3 && raw[0] == 0xEF && raw[1] == 0xBB && raw[2] == 0xBF {
		raw = raw[3:]
	}
	return string(raw), nil
}

func decodeUTF16(b []byte, order binary.ByteOrder) string {
	n := len(b) / 2
	u16 := make([]uint16, n)
	for i := 0; i < n; i++ {
		u16[i] = order.Uint16(b[i*2 : i*2+2])
	}
	return string(utf16.Decode(u16))
}

func ParseImportFile(fileName string, raw []byte) ([]model.ImportRawItem, error) {
	text, err := DecodeTextAuto(raw)
	if err != nil {
		return nil, err
	}
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	ext := strings.ToLower(filepath.Ext(fileName))

	switch ext {
	case ".m3u", ".m3u8":
		return parseM3U(text), nil
	case ".pls":
		return parsePLS(text), nil
	case ".json", ".xgpl":
		return parseJSON(text)
	case ".csv":
		return parseCSV(text)
	case ".txt":
		return parseTXT(text), nil
	default:
		trimmed := strings.TrimSpace(text)
		if strings.HasPrefix(trimmed, "{") || strings.HasPrefix(trimmed, "[") {
			return parseJSON(text)
		}
		if strings.Contains(trimmed, "#EXTM3U") || strings.Contains(trimmed, "#EXTINF:") {
			return parseM3U(text), nil
		}
		if strings.Contains(strings.ToLower(trimmed), "[playlist]") {
			return parsePLS(text), nil
		}
		if strings.Contains(strings.Split(trimmed, "\n")[0], ",") && strings.Contains(strings.ToLower(strings.Split(trimmed, "\n")[0]), "track") {
			return parseCSV(text)
		}
		return parseTXT(text), nil
	}
}

func splitArtistTitle(line string) (string, string) {
	line = strings.TrimSpace(line)
	if loc := reDashPair.FindStringIndex(line); loc != nil {
		return strings.TrimSpace(line[:loc[0]]), strings.TrimSpace(line[loc[1]:])
	}
	return "", line
}

func parseM3U(text string) []model.ImportRawItem {
	var out []model.ImportRawItem
	lines := strings.Split(text, "\n")
	pending := false
	for _, rawLine := range lines {
		line := strings.TrimSpace(rawLine)
		if line == "" || strings.EqualFold(line, "#EXTM3U") {
			continue
		}
		if m := reExtInf.FindStringSubmatch(line); m != nil {
			sec, _ := strconv.Atoi(m[1])
			durMs := 0
			if sec > 0 {
				durMs = sec * 1000
			}
			artist, title := splitArtistTitle(m[2])
			out = append(out, model.ImportRawItem{
				Artist:     artist,
				Title:      title,
				DurationMs: durMs,
				RawLine:    m[2],
			})
			pending = true
			continue
		}
		if strings.HasPrefix(line, "#") {
			continue
		}
		if pending {
			pending = false
			continue
		}
		// Bare filename fallback
		base := filepath.Base(line)
		base = strings.TrimSuffix(base, filepath.Ext(base))
		artist, title := splitArtistTitle(base)
		if title != "" {
			out = append(out, model.ImportRawItem{Artist: artist, Title: title, RawLine: base})
		}
	}
	return out
}

func parsePLS(text string) []model.ImportRawItem {
	titles := map[int]string{}
	lens := map[int]int{}
	maxIdx := 0
	for _, rawLine := range strings.Split(text, "\n") {
		line := strings.TrimSpace(rawLine)
		if m := rePlsTitle.FindStringSubmatch(line); m != nil {
			idx, _ := strconv.Atoi(m[1])
			titles[idx] = strings.TrimSpace(m[2])
			if idx > maxIdx {
				maxIdx = idx
			}
		} else if m := rePlsLen.FindStringSubmatch(line); m != nil {
			idx, _ := strconv.Atoi(m[1])
			sec, _ := strconv.Atoi(m[2])
			if sec > 0 {
				lens[idx] = sec * 1000
			}
			if idx > maxIdx {
				maxIdx = idx
			}
		}
	}
	var out []model.ImportRawItem
	for i := 1; i <= maxIdx; i++ {
		if t, ok := titles[i]; ok && t != "" {
			artist, title := splitArtistTitle(t)
			out = append(out, model.ImportRawItem{
				Artist:     artist,
				Title:      title,
				DurationMs: lens[i],
				RawLine:    t,
			})
		}
	}
	return out
}

func parseJSON(text string) ([]model.ImportRawItem, error) {
	trimmed := bytes.TrimSpace([]byte(text))
	if len(trimmed) == 0 {
		return nil, errors.New("empty json")
	}
	type jsonTrack struct {
		Artist      string   `json:"artist"`
		Artists     []string `json:"artists"`
		Title       string   `json:"title"`
		Name        string   `json:"name"`
		Album       string   `json:"album"`
		DurationMs  int      `json:"duration_ms"`
		DurationSec int      `json:"durationSec"`
		ISRC        string   `json:"isrc"`
	}
	convert := func(arr []jsonTrack) []model.ImportRawItem {
		out := make([]model.ImportRawItem, 0, len(arr))
		for _, jt := range arr {
			title := strings.TrimSpace(jt.Title)
			if title == "" {
				title = strings.TrimSpace(jt.Name)
			}
			artist := strings.TrimSpace(jt.Artist)
			if artist == "" && len(jt.Artists) > 0 {
				artist = strings.Join(jt.Artists, ", ")
			}
			dur := jt.DurationMs
			if dur == 0 && jt.DurationSec > 0 {
				dur = jt.DurationSec * 1000
			}
			if title != "" || jt.ISRC != "" {
				out = append(out, model.ImportRawItem{
					Artist:     artist,
					Title:      title,
					Album:      jt.Album,
					DurationMs: dur,
					ISRC:       jt.ISRC,
				})
			}
		}
		return out
	}

	if trimmed[0] == '[' {
		var arr []jsonTrack
		if err := json.Unmarshal(trimmed, &arr); err != nil {
			return nil, err
		}
		return convert(arr), nil
	}
	var obj struct {
		Tracks []jsonTrack `json:"tracks"`
		Items  []jsonTrack `json:"items"`
	}
	if err := json.Unmarshal(trimmed, &obj); err != nil {
		return nil, err
	}
	if len(obj.Tracks) > 0 {
		return convert(obj.Tracks), nil
	}
	return convert(obj.Items), nil
}

func parseCSV(text string) ([]model.ImportRawItem, error) {
	r := csv.NewReader(strings.NewReader(text))
	r.FieldsPerRecord = -1
	r.LazyQuotes = true
	rows, err := r.ReadAll()
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, nil
	}
	titleCol, artistCol, albumCol, durCol, isrcCol := -1, -1, -1, -1, -1
	startRow := 0
	for i, h := range rows[0] {
		lh := strings.ToLower(strings.TrimSpace(h))
		switch {
		case lh == "track name" || lh == "title" || lh == "name" || lh == "track":
			titleCol = i
		case lh == "artist name(s)" || lh == "artist" || lh == "artists" || lh == "artist name":
			artistCol = i
		case lh == "album name" || lh == "album":
			albumCol = i
		case lh == "duration (ms)" || lh == "duration_ms" || lh == "duration":
			durCol = i
		case lh == "isrc":
			isrcCol = i
		}
	}
	if titleCol >= 0 || artistCol >= 0 {
		startRow = 1
	} else {
		artistCol = 0
		titleCol = 1
	}

	var out []model.ImportRawItem
	for i := startRow; i < len(rows); i++ {
		row := rows[i]
		get := func(c int) string {
			if c >= 0 && c < len(row) {
				return strings.TrimSpace(row[c])
			}
			return ""
		}
		title := get(titleCol)
		artist := strings.ReplaceAll(get(artistCol), ";", ", ")
		isrc := get(isrcCol)
		durMs, _ := strconv.Atoi(get(durCol))
		if durMs > 0 && durMs < 1500 {
			durMs *= 1000 // seconds -> ms
		}
		if title != "" || isrc != "" {
			out = append(out, model.ImportRawItem{
				Artist:     artist,
				Title:      title,
				Album:      get(albumCol),
				DurationMs: durMs,
				ISRC:       isrc,
			})
		}
	}
	return out, nil
}

func parseTXT(text string) []model.ImportRawItem {
	var out []model.ImportRawItem
	for _, rawLine := range strings.Split(text, "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		artist, title := splitArtistTitle(line)
		if title != "" {
			out = append(out, model.ImportRawItem{Artist: artist, Title: title, RawLine: line})
		}
	}
	return out
}

type DetectedURL struct {
	Provider string // deezer
	Kind     string // playlist | album | artist
	ID       string
}

func DetectPublicURL(u string) (DetectedURL, bool) {
	u = strings.TrimSpace(u)
	if m := reDzPlaylist.FindStringSubmatch(u); m != nil {
		return DetectedURL{Provider: "deezer", Kind: "playlist", ID: m[1]}, true
	}
	if m := reDzAlbum.FindStringSubmatch(u); m != nil {
		return DetectedURL{Provider: "deezer", Kind: "album", ID: m[1]}, true
	}
	if m := reDzArtist.FindStringSubmatch(u); m != nil {
		return DetectedURL{Provider: "deezer", Kind: "artist", ID: m[1]}, true
	}
	return DetectedURL{}, false
}
