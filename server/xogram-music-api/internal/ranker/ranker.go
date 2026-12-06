package ranker

import (
	"math"
	"regexp"
	"sort"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"

	"xogram-music-api/internal/model"
)

var (
	reParensSuffix = regexp.MustCompile(`(?i)[\(\[\{]\s*(official(\s+(music|lyric|audio|hd|4k))?\s*(video|audio|visualizer)?|audio|lyrics?|lyric\s+video|hd|hq|4k|explicit|clean|remaster(ed)?(\s+\d{2,4})?|radio\s+edit|album\s+version|original\s+mix|full\s+version)\s*[\)\]\}]`)
	reRemasterTail = regexp.MustCompile(`(?i)\s*[-–—]\s*(remaster(ed)?(\s+\d{2,4})?|official\s+(video|audio)|lyrics?)\s*$`)
	reFeatSplit    = regexp.MustCompile(`(?i)(?:\s*(?:,|&|\+)\s*|\s+(?:feat\.?|ft\.?|featuring|w/|with|vs\.?|x)\s+)`)
	reFeatBracket  = regexp.MustCompile(`(?i)[\(\[]\s*(?:feat\.?|ft\.?|featuring|with|w/)\s+([^\)\]]+)[\)\]]`)
	reDashSep      = regexp.MustCompile(`\s+[-–—]\s+`)
	reMultiSpace   = regexp.MustCompile(`\s+`)
)

// Junk keywords penalized (-40) ONLY when absent from the user's query.
var junkKeywords = []string{
	"karaoke", "instrumental", "minus", "минус", "cover", "tribute",
	"8d", "slowed", "reverb", "sped up", "nightcore", "ringtone",
	"remix", "live", "acoustic", "mashup",
}

// NormalizeText applies NFKC, lowercases, replaces ё->е, strips extra punctuation,
// and collapses whitespace.
func NormalizeText(s string) string {
	s = norm.NFKC.String(s)
	s = strings.ToLower(s)
	s = strings.ReplaceAll(s, "ё", "е")

	var b strings.Builder
	b.Grow(len(s))
	lastSpace := true
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			lastSpace = false
		} else if !lastSpace {
			b.WriteByte(' ')
			lastSpace = true
		}
	}
	return strings.TrimSpace(b.String())
}

// CleanTitle strips noisy video/audio/remaster suffixes before normalization.
func CleanTitle(title string) string {
	s := norm.NFKC.String(title)
	s = reParensSuffix.ReplaceAllString(s, " ")
	s = reRemasterTail.ReplaceAllString(s, "")
	// Also remove bracketed "(feat. X)" from title when comparing pure title
	s = reFeatBracket.ReplaceAllString(s, " ")
	return NormalizeText(s)
}

// SplitArtists splits collaboration strings (", & + feat. ft. featuring w/ with x")
// into normalized deduplicated artist tokens.
func SplitArtists(artists []string) []string {
	seen := make(map[string]struct{})
	out := make([]string, 0, len(artists)+2)
	addRaw := func(raw string) {
		for _, part := range reFeatSplit.Split(raw, -1) {
			n := NormalizeText(part)
			if n == "" {
				continue
			}
			if _, ok := seen[n]; !ok {
				seen[n] = struct{}{}
				out = append(out, n)
			}
		}
	}
	for _, a := range artists {
		addRaw(a)
	}
	return out
}

// ExtractTitleArtists pulls featured artists from "(feat. X)" inside a track title.
func ExtractTitleArtists(title string) []string {
	matches := reFeatBracket.FindAllStringSubmatch(title, -1)
	if len(matches) == 0 {
		return nil
	}
	raw := make([]string, 0, len(matches))
	for _, m := range matches {
		if len(m) > 1 {
			raw = append(raw, m[1])
		}
	}
	return SplitArtists(raw)
}

type ParsedQuery struct {
	Raw          string
	Normalized   string
	Tokens       []string
	HasDash      bool
	LeftNorm     string
	RightNorm    string
	CleanFull    string
	AllowedJunks map[string]bool
}

func ParseQuery(query string) ParsedQuery {
	q := ParsedQuery{
		Raw:          strings.TrimSpace(query),
		AllowedJunks: make(map[string]bool),
	}
	q.Normalized = NormalizeText(q.Raw)
	q.CleanFull = CleanTitle(q.Raw)
	if q.Normalized != "" {
		q.Tokens = strings.Fields(q.Normalized)
	}

	if loc := reDashSep.FindStringIndex(q.Raw); loc != nil {
		q.HasDash = true
		q.LeftNorm = CleanTitle(q.Raw[:loc[0]])
		q.RightNorm = CleanTitle(q.Raw[loc[1]:])
	}

	padded := " " + q.Normalized + " "
	for _, jk := range junkKeywords {
		if strings.Contains(padded, " "+jk+" ") {
			q.AllowedJunks[jk] = true
		}
	}
	return q
}

func containsWord(haystackNorm, phrase string) bool {
	return strings.Contains(" "+haystackNorm+" ", " "+phrase+" ")
}

// ScoreTrack scores a CanonicalTrack against a ParsedQuery according to the spec:
//   +50 exact match of normalized title or artist+title (both "Artist - Title" and "Title - Artist")
//   +30 exact match of one of artists
//   +20 all query tokens present in artists + title (any order)
//   -40 junk keyword penalty (only if absent from query)
//   -25 duration < 35s or > 15m (when duration_ms > 0)
func ScoreTrack(t model.CanonicalTrack, pq ParsedQuery) float64 {
	if pq.Normalized == "" {
		return 0
	}

	cleanTitle := CleanTitle(t.Title)
	rawTitleNorm := NormalizeText(t.Title)
	allArtists := SplitArtists(t.Artists)
	allArtists = append(allArtists, ExtractTitleArtists(t.Title)...)
	// Dedup allArtists
	artistSet := make(map[string]struct{}, len(allArtists))
	uniqArtists := make([]string, 0, len(allArtists))
	for _, a := range allArtists {
		if _, ok := artistSet[a]; !ok {
			artistSet[a] = struct{}{}
			uniqArtists = append(uniqArtists, a)
		}
	}

	primaryArtist := ""
	if len(uniqArtists) > 0 {
		primaryArtist = uniqArtists[0]
	}
	joinedArtists := strings.Join(uniqArtists, " ")
	combined := strings.TrimSpace(joinedArtists + " " + cleanTitle)
	combinedRaw := strings.TrimSpace(joinedArtists + " " + rawTitleNorm)

	score := 0.0

	// +50: exact match of normalized title or artist+title (supports "Artist - Title" & "Title - Artist")
	exactTitleOrPair := false
	if cleanTitle != "" && (cleanTitle == pq.Normalized || cleanTitle == pq.CleanFull || rawTitleNorm == pq.Normalized) {
		exactTitleOrPair = true
	}
	if !exactTitleOrPair && primaryArtist != "" && cleanTitle != "" {
		at := primaryArtist + " " + cleanTitle
		ta := cleanTitle + " " + primaryArtist
		allAt := joinedArtists + " " + cleanTitle
		if pq.Normalized == at || pq.Normalized == ta || pq.Normalized == allAt || pq.CleanFull == at || pq.CleanFull == ta {
			exactTitleOrPair = true
		}
		if pq.HasDash {
			for _, a := range uniqArtists {
				if (pq.LeftNorm == a && pq.RightNorm == cleanTitle) || (pq.RightNorm == a && pq.LeftNorm == cleanTitle) {
					exactTitleOrPair = true
					break
				}
			}
		}
	}
	if exactTitleOrPair {
		score += 50
	}

	// +30: exact match of one of artists (either full query or one side of "Artist - Title")
	artistExact := false
	for _, a := range uniqArtists {
		if a == pq.Normalized || a == pq.CleanFull {
			artistExact = true
			break
		}
		if pq.HasDash && (a == pq.LeftNorm || a == pq.RightNorm) {
			artistExact = true
			break
		}
		// Multi-word query containing exact artist name alongside title
		if !pq.HasDash && len(a) >= 2 && containsWord(pq.Normalized, a) && cleanTitle != "" && containsWord(pq.Normalized, cleanTitle) {
			artistExact = true
			break
		}
	}
	if artistExact {
		score += 30
	}

	// +20: all query tokens found in artists + title (any order)
	if len(pq.Tokens) > 0 {
		matchedTokens := 0
		for _, tok := range pq.Tokens {
			if containsWord(combined, tok) || containsWord(combinedRaw, tok) {
				matchedTokens++
			}
		}
		if matchedTokens == len(pq.Tokens) {
			score += 20
		} else if matchedTokens > 0 {
			// Partial token coverage tie-breaker (strictly < 15 so never beats full coverage)
			score += 12.0 * float64(matchedTokens) / float64(len(pq.Tokens))
		}
	}

	// Tie-breaker: slight boost for clean metadata (ISRC / cover)
	if t.ISRC != "" {
		score += 1.5
	}
	if t.CoverURL != "" {
		score += 0.5
	}

	// -40: junk keywords penalty (only if the word is NOT in the query)
	junkHaystack := rawTitleNorm + " " + NormalizeText(t.Album)
	penalizedJunk := false
	for _, jk := range junkKeywords {
		if pq.AllowedJunks[jk] {
			continue
		}
		if containsWord(junkHaystack, jk) {
			score -= 40
			penalizedJunk = true
			break // apply -40 once per junk track to keep score scale predictable
		}
	}
	_ = penalizedJunk

	// -25: duration < 35s or > 15m
	if t.DurationMs > 0 && (t.DurationMs < 35_000 || t.DurationMs > 900_000) {
		score -= 25
	}

	return math.Round(score*100) / 100
}

// TrackMatchConfidence returns a normalized 0..1 similarity confidence for ImportEngine TrackMatcher.
func TrackMatchConfidence(expectedArtist, expectedTitle string, expectedDurMs int, expectedISRC string, cand model.CanonicalTrack) float64 {
	if expectedISRC != "" && cand.ISRC != "" && strings.EqualFold(strings.TrimSpace(expectedISRC), strings.TrimSpace(cand.ISRC)) {
		return 1.0
	}
	q := strings.TrimSpace(expectedArtist + " - " + expectedTitle)
	if expectedArtist == "" {
		q = strings.TrimSpace(expectedTitle)
	}
	pq := ParseQuery(q)
	raw := ScoreTrack(cand, pq)
	// Max realistic positive score for exact pair + exact artist + all tokens is ~100 (+2 metadata).
	conf := raw / 100.0
	if expectedDurMs > 0 && cand.DurationMs > 0 {
		diff := absInt(expectedDurMs - cand.DurationMs)
		if diff <= 3000 {
			conf += 0.05
		} else if diff > 15000 {
			conf -= 0.20
		}
	}
	if conf < 0 {
		conf = 0
	}
	if conf > 1 {
		conf = 1
	}
	return math.Round(conf*1000) / 1000
}

// PrimaryArtist returns the normalized primary artist for deduplication.
func PrimaryArtist(artists []string) string {
	split := SplitArtists(artists)
	if len(split) == 0 {
		return ""
	}
	return split[0]
}

// DeduplicateAndRank scores all tracks, merges duplicates (by ISRC OR normalized (primary_artist, clean_title)
// with |duration_a - duration_b| <= 3000ms), and returns them sorted by descending score.
func DeduplicateAndRank(query string, tracks []model.CanonicalTrack) []model.CanonicalTrack {
	pq := ParseQuery(query)
	scored := make([]model.CanonicalTrack, len(tracks))
	for i, t := range tracks {
		t.Score = ScoreTrack(t, pq)
		if len(t.Sources) == 0 && t.Ref.Provider != "" {
			t.Sources = []model.TrackRef{t.Ref}
		}
		scored[i] = t
	}

	sort.SliceStable(scored, func(i, j int) bool {
		if scored[i].Score != scored[j].Score {
			return scored[i].Score > scored[j].Score
		}
		return scored[i].DurationMs > scored[j].DurationMs
	})

	merged := make([]model.CanonicalTrack, 0, len(scored))
	for _, cand := range scored {
		candISRC := strings.ToUpper(strings.TrimSpace(cand.ISRC))
		candArtist := PrimaryArtist(cand.Artists)
		candTitle := CleanTitle(cand.Title)

		idx := -1
		for i := range merged {
			ex := &merged[i]
			exISRC := strings.ToUpper(strings.TrimSpace(ex.ISRC))
			if candISRC != "" && exISRC != "" && candISRC == exISRC {
				idx = i
				break
			}
			exArtist := PrimaryArtist(ex.Artists)
			exTitle := CleanTitle(ex.Title)
			if candArtist != "" && candTitle != "" && candArtist == exArtist && candTitle == exTitle {
				if cand.DurationMs == 0 || ex.DurationMs == 0 || absInt(cand.DurationMs-ex.DurationMs) <= 3000 {
					idx = i
					break
				}
			}
		}

		if idx >= 0 {
			dst := &merged[idx]
			for _, src := range cand.Sources {
				if !hasRef(dst.Sources, src) {
					dst.Sources = append(dst.Sources, src)
				}
			}
			if dst.ISRC == "" && cand.ISRC != "" {
				dst.ISRC = cand.ISRC
			}
			if dst.CoverURL == "" && cand.CoverURL != "" {
				dst.CoverURL = cand.CoverURL
			}
			if dst.Album == "" && cand.Album != "" {
				dst.Album = cand.Album
			}
			if dst.PreviewURL == "" && cand.PreviewURL != "" {
				dst.PreviewURL = cand.PreviewURL
			}
			if dst.DurationMs == 0 && cand.DurationMs > 0 {
				dst.DurationMs = cand.DurationMs
			}
			if dst.LyricsSnippet == "" && cand.LyricsSnippet != "" {
				dst.LyricsSnippet = cand.LyricsSnippet
			}
		} else {
			merged = append(merged, cand)
		}
	}

	return merged
}

// SelectTopResult returns an exact-matching artist if present, else the best track above threshold.
func SelectTopResult(query string, artists []model.CanonicalArtist, rankedTracks []model.CanonicalTrack) *model.TopResult {
	pq := ParseQuery(query)
	if pq.Normalized == "" {
		return nil
	}
	if !pq.HasDash {
		var bestArtist *model.CanonicalArtist
		for i := range artists {
			a := &artists[i]
			if NormalizeText(a.Name) == pq.Normalized {
				if bestArtist == nil || a.Fans > bestArtist.Fans {
					bestArtist = a
				}
			}
		}
		if bestArtist != nil {
			cp := *bestArtist
			return &model.TopResult{Kind: "artist", Artist: &cp}
		}
	}
	if len(rankedTracks) > 0 && rankedTracks[0].Score >= 20 {
		cp := rankedTracks[0]
		return &model.TopResult{Kind: "track", Track: &cp}
	}
	return nil
}

// TrackExcludeKey builds a normalized "primary_artist|clean_title" key for excludes/dedup.
func TrackExcludeKey(artist, title string) string {
	return PrimaryArtist([]string{artist}) + "|" + CleanTitle(title)
}

func hasRef(refs []model.TrackRef, target model.TrackRef) bool {
	for _, r := range refs {
		if r.Provider == target.Provider && r.ExternalID == target.ExternalID {
			return true
		}
	}
	return false
}

func absInt(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
