package providers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"xogram-music-api/internal/model"
	"xogram-music-api/internal/ranker"
	"xogram-music-api/internal/store"
)

const (
	ProviderTimeout = 3 * time.Second
	SearchCacheTTL  = 20 * time.Minute
	MetaCacheTTL    = 7 * 24 * time.Hour
	LyricsCacheTTL  = 30 * 24 * time.Hour
)

type SearchProvider interface {
	Name() string
	Search(ctx context.Context, query, kind string, limit int) (model.ProviderSearchGroup, error)
}

type Orchestrator struct {
	Store       *store.Store
	HTTP        *http.Client
	Providers   []SearchProvider
	Deezer      *DeezerProvider
	ITunes      *ITunesProvider
	LRCLib      *LRCLibProvider
	MusicBrainz *MusicBrainzProvider
	LastFM      *LastFMProvider
}

func NewOrchestrator(st *store.Store, lastFMKey string) *Orchestrator {
	hc := &http.Client{
		Timeout: 6 * time.Second,
		Transport: &http.Transport{
			MaxIdleConns:        32,
			MaxIdleConnsPerHost: 8,
			IdleConnTimeout:     60 * time.Second,
		},
	}
	dz := NewDeezerProvider(hc, st)
	it := NewITunesProvider(hc)
	lrc := NewLRCLibProvider(hc, st)
	mb := NewMusicBrainzProvider(hc, st)
	lfm := NewLastFMProvider(hc, st, lastFMKey)

	return &Orchestrator{
		Store:       st,
		HTTP:        hc,
		Providers:   []SearchProvider{dz, it, lrc, mb},
		Deezer:      dz,
		ITunes:      it,
		LRCLib:      lrc,
		MusicBrainz: mb,
		LastFM:      lfm,
	}
}

// Search runs all configured providers in parallel with a strict per-provider 3s timeout.
// A failed/timed-out provider never fails the whole response and is never cached.
func (o *Orchestrator) Search(ctx context.Context, query, kind string, limit int) model.SearchResponse {
	query = strings.TrimSpace(query)
	if kind == "" {
		kind = "all"
	}
	if limit <= 0 || limit > 50 {
		limit = 20
	}

	resp := model.SearchResponse{
		Query:  query,
		Type:   kind,
		Merged: []model.CanonicalTrack{},
		Groups: make([]model.ProviderSearchGroup, len(o.Providers)),
	}
	if query == "" {
		return resp
	}

	var wg sync.WaitGroup
	for i, p := range o.Providers {
		wg.Add(1)
		go func(idx int, prov SearchProvider) {
			defer wg.Done()
			resp.Groups[idx] = o.runProviderSearch(ctx, prov, query, kind, limit)
		}(i, p)
	}
	wg.Wait()

	var allTracks []model.CanonicalTrack
	var allArtists []model.CanonicalArtist
	var allAlbums []model.CanonicalAlbum
	var allPlaylists []model.CanonicalPlaylist

	seenArtist := make(map[string]bool)
	seenAlbum := make(map[string]bool)
	seenPlaylist := make(map[string]bool)

	for _, g := range resp.Groups {
		if g.Status != "ok" {
			continue
		}
		allTracks = append(allTracks, g.Tracks...)
		for _, a := range g.Artists {
			k := ranker.NormalizeText(a.Name)
			if k != "" && !seenArtist[k] {
				seenArtist[k] = true
				allArtists = append(allArtists, a)
			}
		}
		for _, al := range g.Albums {
			k := ranker.NormalizeText(al.Artist + "|" + al.Title)
			if k != "" && !seenAlbum[k] {
				seenAlbum[k] = true
				allAlbums = append(allAlbums, al)
			}
		}
		for _, pl := range g.Playlists {
			k := pl.Ref.Provider + ":" + pl.Ref.ExternalID
			if !seenPlaylist[k] {
				seenPlaylist[k] = true
				allPlaylists = append(allPlaylists, pl)
			}
		}
	}

	resp.Merged = ranker.DeduplicateAndRank(query, allTracks)
	if len(resp.Merged) > limit {
		resp.Merged = resp.Merged[:limit]
	}
	resp.Artists = allArtists
	resp.Albums = allAlbums
	resp.Playlists = allPlaylists
	resp.TopResult = ranker.SelectTopResult(query, allArtists, resp.Merged)
	return resp
}

func (o *Orchestrator) runProviderSearch(ctx context.Context, prov SearchProvider, query, kind string, limit int) model.ProviderSearchGroup {
	cacheKey := fmt.Sprintf("search:%s:%s:%d:%s", prov.Name(), kind, limit, ranker.NormalizeText(query))
	if o.Store != nil {
		if ent, ok := o.Store.CacheGet(ctx, cacheKey); ok {
			var g model.ProviderSearchGroup
			if json.Unmarshal(ent.Value, &g) == nil && g.Status == "ok" {
				return g
			}
		}
	}

	pCtx, cancel := context.WithTimeout(ctx, ProviderTimeout)
	defer cancel()

	g, err := prov.Search(pCtx, query, kind, limit)
	if g.Provider == "" {
		g.Provider = prov.Name()
	}
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(pCtx.Err(), context.DeadlineExceeded) {
			g.Status = "timeout"
			g.Error = "provider timed out after 3s"
		} else {
			g.Status = "failed"
			g.Error = err.Error()
		}
		// Never cache failed or timed-out responses!
		return g
	}
	if g.Status == "" {
		g.Status = "ok"
	}

	hasData := len(g.Tracks) > 0 || len(g.Artists) > 0 || len(g.Albums) > 0 || len(g.Playlists) > 0
	if g.Status == "ok" && hasData && o.Store != nil {
		if b, mErr := json.Marshal(g); mErr == nil {
			o.Store.CacheSet(ctx, cacheKey, "search", b, SearchCacheTTL)
		}
	}
	return g
}

func (o *Orchestrator) Suggest(ctx context.Context, query string) model.SuggestResponse {
	q := strings.TrimSpace(query)
	out := model.SuggestResponse{Query: q, Suggestions: []string{}}
	if q == "" {
		return out
	}
	res := o.Search(ctx, q, "all", 10)
	seen := make(map[string]bool)
	add := func(s string) {
		s = strings.TrimSpace(s)
		n := ranker.NormalizeText(s)
		if n == "" || seen[n] || len(out.Suggestions) >= 10 {
			return
		}
		seen[n] = true
		out.Suggestions = append(out.Suggestions, s)
	}
	for _, a := range res.Artists {
		add(a.Name)
		if len(out.Suggestions) >= 3 {
			break
		}
	}
	for _, t := range res.Merged {
		if len(t.Artists) > 0 {
			add(t.Artists[0] + " - " + t.Title)
		} else {
			add(t.Title)
		}
	}
	return out
}

func (o *Orchestrator) LookupByRef(ctx context.Context, ref model.TrackRef) (*model.CanonicalTrack, error) {
	switch strings.ToLower(ref.Provider) {
	case "deezer":
		return o.Deezer.GetTrackByID(ctx, ref.ExternalID)
	case "itunes":
		return o.ITunes.LookupTrack(ctx, ref.ExternalID)
	case "musicbrainz":
		return o.MusicBrainz.LookupRecording(ctx, ref.ExternalID)
	default:
		return nil, fmt.Errorf("unsupported ref provider %q", ref.Provider)
	}
}
