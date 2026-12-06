package wave

import (
	"context"
	"math/rand"
	"sort"
	"strings"
	"sync"
	"unicode"

	"xogram-music-api/internal/model"
	"xogram-music-api/internal/providers"
	"xogram-music-api/internal/ranker"
)

type Engine struct {
	Orch *providers.Orchestrator
}

func NewEngine(orch *providers.Orchestrator) *Engine {
	return &Engine{Orch: orch}
}

func hasCyrillic(s string) bool {
	for _, r := range s {
		if unicode.In(r, unicode.Cyrillic) {
			return true
		}
	}
	return false
}

func matchesLanguage(t model.CanonicalTrack, lang string) bool {
	switch strings.ToLower(strings.TrimSpace(lang)) {
	case "ru":
		if hasCyrillic(t.Title) {
			return true
		}
		for _, a := range t.Artists {
			if hasCyrillic(a) {
				return true
			}
		}
		return false
	case "foreign":
		if hasCyrillic(t.Title) {
			return false
		}
		for _, a := range t.Artists {
			if hasCyrillic(a) {
				return false
			}
		}
		return true
	default:
		return true
	}
}

var moodSeeds = map[string][]string{
	"chill":     {"lofi chill", "ambient chillhop", "bonobo"},
	"energetic": {"phonk drift", "electronic workout", "the prodigy"},
	"focus":     {"ludovico einaudi", "instrumental piano", "tycho"},
	"phonk":     {"kordhell", "dvrst", "playaphonk"},
	"sad":       {"cigarette after sex", "joji", "billie eilish"},
}

func (e *Engine) Generate(ctx context.Context, req model.WaveRequest) model.WaveResponse {
	mode := strings.ToLower(strings.TrimSpace(req.Mode))
	if mode == "" {
		mode = "seeds"
	}
	limit := req.Limit
	if limit <= 0 || limit > 50 {
		limit = 20
	}

	// Build exclude sets (cap to 100 explicit excludes + all seed tracks)
	excludedKeys := make(map[string]bool)
	excludedRefs := make(map[string]bool)
	maxEx := min(100, len(req.Excludes))
	for _, ex := range req.Excludes[:maxEx] {
		ex = strings.TrimSpace(ex)
		if ex == "" {
			continue
		}
		if strings.Contains(ex, "|") {
			parts := strings.SplitN(ex, "|", 2)
			excludedKeys[ranker.TrackExcludeKey(parts[0], parts[1])] = true
		} else if strings.Contains(ex, ":") {
			excludedRefs[strings.ToLower(ex)] = true
		} else {
			excludedKeys[ranker.NormalizeText(ex)] = true
		}
	}

	seeds := req.Seeds
	if len(seeds) > 5 {
		seeds = seeds[:5]
	}
	// In "seeds" (and "queue") mode, never repeat starting seed tracks!
	for _, sd := range seeds {
		if sd.Title != "" {
			excludedKeys[ranker.TrackExcludeKey(sd.Artist, sd.Title)] = true
		}
		if sd.Ref.Provider != "" && sd.Ref.ExternalID != "" {
			excludedRefs[strings.ToLower(sd.Ref.Provider+":"+sd.Ref.ExternalID)] = true
		}
	}

	// Build artist targets from seeds + taste weights + mood
	type weightedArtist struct {
		Name   string
		Weight float64
	}
	var seedArtists []weightedArtist
	for _, sd := range seeds {
		if strings.TrimSpace(sd.Artist) != "" {
			seedArtists = append(seedArtists, weightedArtist{Name: strings.TrimSpace(sd.Artist), Weight: 1.5})
		}
	}
	if mode == "now" || len(seeds) == 0 {
		for art, w := range req.ArtistWeights {
			if w > 0.1 {
				seedArtists = append(seedArtists, weightedArtist{Name: art, Weight: w})
			}
		}
		sort.Slice(seedArtists, func(i, j int) bool { return seedArtists[i].Weight > seedArtists[j].Weight })
		if len(seedArtists) > 5 {
			seedArtists = seedArtists[:5]
		}
	}

	var mu sync.Mutex
	var rawPool []model.CanonicalTrack
	sourceSet := make(map[string]bool)
	addTracks := func(src string, tracks []model.CanonicalTrack) {
		if len(tracks) == 0 {
			return
		}
		mu.Lock()
		sourceSet[src] = true
		rawPool = append(rawPool, tracks...)
		mu.Unlock()
	}

	var wg sync.WaitGroup
	// 1. Seed-level similarity: Last.fm track.getSimilar + ListenBrainz similar-recordings
	for _, sd := range seeds {
		sd := sd
		if e.Orch != nil && e.Orch.LastFM != nil && e.Orch.LastFM.Enabled() && sd.Artist != "" && sd.Title != "" {
			wg.Add(1)
			go func() {
				defer wg.Done()
				if trs, err := e.Orch.LastFM.GetSimilarTracks(ctx, sd.Artist, sd.Title, 15); err == nil {
					addTracks("lastfm", trs)
				}
			}()
		}
		if e.Orch != nil && e.Orch.MusicBrainz != nil && sd.Artist != "" && sd.Title != "" {
			wg.Add(1)
			go func() {
				defer wg.Done()
				if trs, err := e.Orch.MusicBrainz.GetSimilarFromListenBrainz(ctx, sd.Artist, sd.Title); err == nil {
					addTracks("listenbrainz", trs)
				}
			}()
		}
	}

	// 2. Artist-level similarity: Deezer Related Artists/Top Tracks + Last.fm artist.getSimilar
	for _, wa := range seedArtists {
		artName := wa.Name
		if e.Orch != nil && e.Orch.Deezer != nil {
			wg.Add(1)
			go func() {
				defer wg.Done()
				if trs, err := e.Orch.Deezer.GetArtistRelatedTracks(ctx, artName, 12); err == nil {
					addTracks("deezer_related", trs)
				}
			}()
		}
		if e.Orch != nil && e.Orch.LastFM != nil && e.Orch.LastFM.Enabled() {
			wg.Add(1)
			go func() {
				defer wg.Done()
				if simArts, err := e.Orch.LastFM.GetSimilarArtists(ctx, artName, 3); err == nil && e.Orch.Deezer != nil {
					for _, sa := range simArts {
						if trs, err := e.Orch.Deezer.GetArtistRelatedTracks(ctx, sa, 4); err == nil {
							addTracks("lastfm_artists", trs)
						}
					}
				}
			}()
		}
	}

	// 3. Mood / genre fallback for "now" mode when seeds/weights are sparse
	if (mode == "now" || len(seedArtists) == 0) && e.Orch != nil && e.Orch.Deezer != nil {
		moodKey := strings.ToLower(strings.TrimSpace(req.Mood))
		queries := moodSeeds[moodKey]
		if len(queries) == 0 {
			for g, w := range req.GenreWeights {
				if w > 0.2 {
					queries = append(queries, g)
				}
			}
		}
		if len(queries) == 0 {
			if strings.EqualFold(req.Language, "ru") {
				queries = []string{"miyagi", "кино", "земфира"}
			} else {
				queries = []string{"the weeknd", "daft punk", "kordhell"}
			}
		}
		for i, mq := range queries {
			if i >= 2 {
				break
			}
			mq := mq
			wg.Add(1)
			go func() {
				defer wg.Done()
				if grp, err := e.Orch.Deezer.Search(ctx, mq, "tracks", 12); err == nil {
					addTracks("deezer_mood", grp.Tracks)
				}
			}()
		}
	}

	wg.Wait()

	// Deduplicate, apply excludes, language filter, hidden artist weights (< 0)
	deduped := ranker.DeduplicateAndRank("", rawPool)
	filtered := make([]model.CanonicalTrack, 0, len(deduped))
	for _, tr := range deduped {
		// Drop junk remixes/karaoke/short tracks from wave
		if tr.DurationMs > 0 && (tr.DurationMs < 45_000 || tr.DurationMs > 900_000) {
			continue
		}
		if !matchesLanguage(tr, req.Language) {
			continue
		}
		primaryArt := ""
		if len(tr.Artists) > 0 {
			primaryArt = tr.Artists[0]
		}
		key := ranker.TrackExcludeKey(primaryArt, tr.Title)
		if excludedKeys[key] {
			continue
		}
		if tr.Ref.Provider != "" && tr.Ref.ExternalID != "" {
			if excludedRefs[strings.ToLower(tr.Ref.Provider+":"+tr.Ref.ExternalID)] {
				continue
			}
		}
		// Check negative artist weights (hidden/disliked)
		blocked := false
		for _, a := range ranker.SplitArtists(tr.Artists) {
			for wa, w := range req.ArtistWeights {
				if w < -0.5 && ranker.NormalizeText(wa) == a {
					blocked = true
					break
				}
			}
			if blocked {
				break
			}
		}
		if blocked {
			continue
		}
		filtered = append(filtered, tr)
	}

	// Mild shuffle while keeping diversity (limit max 2 consecutive tracks by same primary artist)
	if len(filtered) > 1 {
		rng := rand.New(rand.NewSource(int64(len(filtered)*31 + len(req.Excludes)*17 + 7)))
		rng.Shuffle(len(filtered), func(i, j int) { filtered[i], filtered[j] = filtered[j], filtered[i] })
	}

	diverse := make([]model.CanonicalTrack, 0, min(limit, len(filtered)))
	artistCount := make(map[string]int)
	for _, tr := range filtered {
		pa := ranker.PrimaryArtist(tr.Artists)
		if pa != "" && artistCount[pa] >= 2 {
			continue
		}
		artistCount[pa]++
		diverse = append(diverse, tr)
		if len(diverse) >= limit {
			break
		}
	}

	sources := make([]string, 0, len(sourceSet))
	for s := range sourceSet {
		sources = append(sources, s)
	}
	sort.Strings(sources)

	return model.WaveResponse{
		Mode:    mode,
		Tracks:  diverse,
		Sources: sources,
	}
}
