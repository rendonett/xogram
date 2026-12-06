package providers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"xogram-music-api/internal/model"
	"xogram-music-api/internal/store"
)

type LastFMProvider struct {
	http    *http.Client
	store   *store.Store
	apiKey  string
	baseURL string
}

func NewLastFMProvider(hc *http.Client, st *store.Store, apiKey string) *LastFMProvider {
	return &LastFMProvider{
		http:    hc,
		store:   st,
		apiKey:  strings.TrimSpace(apiKey),
		baseURL: "https://ws.audioscrobbler.com/2.0/",
	}
}

func (l *LastFMProvider) Enabled() bool { return l.apiKey != "" }

func (l *LastFMProvider) GetSimilarTracks(ctx context.Context, artist, title string, limit int) ([]model.CanonicalTrack, error) {
	if !l.Enabled() || artist == "" || title == "" {
		return nil, nil
	}
	key := "sim:lastfm:trk:" + strings.ToLower(strings.TrimSpace(artist+"|"+title))
	if l.store != nil {
		if ent, ok := l.store.CacheGet(ctx, key); ok {
			var cached []model.CanonicalTrack
			if json.Unmarshal(ent.Value, &cached) == nil {
				return cached, nil
			}
		}
	}
	if limit <= 0 {
		limit = 15
	}
	u := fmt.Sprintf("%s?method=track.getSimilar&artist=%s&track=%s&api_key=%s&format=json&limit=%d&autocorrect=1",
		l.baseURL, url.QueryEscape(artist), url.QueryEscape(title), url.QueryEscape(l.apiKey), limit)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "xogram-music-api/1.0")
	resp, err := l.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("lastfm http %d", resp.StatusCode)
	}
	var body struct {
		SimilarTracks struct {
			Track []struct {
				Name     string `json:"name"`
				Duration int    `json:"duration"`
				MBID     string `json:"mbid"`
				Artist   struct {
					Name string `json:"name"`
				} `json:"artist"`
			} `json:"track"`
		} `json:"similartracks"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return nil, err
	}
	out := make([]model.CanonicalTrack, 0, len(body.SimilarTracks.Track))
	for _, tr := range body.SimilarTracks.Track {
		if tr.Name == "" || tr.Artist.Name == "" {
			continue
		}
		id := tr.MBID
		if id == "" {
			id = strings.ToLower(tr.Artist.Name + ":" + tr.Name)
		}
		ref := model.TrackRef{Provider: "lastfm", ExternalID: id}
		out = append(out, model.CanonicalTrack{
			Ref:        ref,
			Sources:    []model.TrackRef{ref},
			Title:      strings.TrimSpace(tr.Name),
			Artists:    []string{strings.TrimSpace(tr.Artist.Name)},
			DurationMs: tr.Duration * 1000,
		})
	}
	if len(out) > 0 && l.store != nil {
		if b, err := json.Marshal(out); err == nil {
			l.store.CacheSet(ctx, key, "similar", b, MetaCacheTTL)
		}
	}
	return out, nil
}

func (l *LastFMProvider) GetSimilarArtists(ctx context.Context, artist string, limit int) ([]string, error) {
	if !l.Enabled() || artist == "" {
		return nil, nil
	}
	key := "sim:lastfm:art:" + strings.ToLower(strings.TrimSpace(artist))
	if l.store != nil {
		if ent, ok := l.store.CacheGet(ctx, key); ok {
			var cached []string
			if json.Unmarshal(ent.Value, &cached) == nil {
				return cached, nil
			}
		}
	}
	if limit <= 0 {
		limit = 8
	}
	u := fmt.Sprintf("%s?method=artist.getSimilar&artist=%s&api_key=%s&format=json&limit=%d&autocorrect=1",
		l.baseURL, url.QueryEscape(artist), url.QueryEscape(l.apiKey), limit)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "xogram-music-api/1.0")
	resp, err := l.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("lastfm http %d", resp.StatusCode)
	}
	var body struct {
		SimilarArtists struct {
			Artist []struct {
				Name string `json:"name"`
			} `json:"artist"`
		} `json:"similarartists"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return nil, err
	}
	out := make([]string, 0, len(body.SimilarArtists.Artist))
	for _, a := range body.SimilarArtists.Artist {
		if strings.TrimSpace(a.Name) != "" {
			out = append(out, strings.TrimSpace(a.Name))
		}
	}
	if len(out) > 0 && l.store != nil {
		if b, err := json.Marshal(out); err == nil {
			l.store.CacheSet(ctx, key, "similar", b, MetaCacheTTL)
		}
	}
	return out, nil
}
