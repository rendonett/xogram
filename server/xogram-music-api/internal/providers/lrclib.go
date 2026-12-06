package providers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"xogram-music-api/internal/model"
	"xogram-music-api/internal/ranker"
	"xogram-music-api/internal/store"
)

type LRCLibProvider struct {
	http    *http.Client
	store   *store.Store
	baseURL string
}

func NewLRCLibProvider(hc *http.Client, st *store.Store) *LRCLibProvider {
	return &LRCLibProvider{
		http:    hc,
		store:   st,
		baseURL: "https://lrclib.net",
	}
}

func (l *LRCLibProvider) Name() string { return "lrclib" }

type lrcItem struct {
	ID           int64   `json:"id"`
	TrackName    string  `json:"trackName"`
	ArtistName   string  `json:"artistName"`
	AlbumName    string  `json:"albumName"`
	Duration     float64 `json:"duration"`
	Instrumental bool    `json:"instrumental"`
	PlainLyrics  string  `json:"plainLyrics"`
	SyncedLyrics string  `json:"syncedLyrics"`
}

func (l *LRCLibProvider) Search(ctx context.Context, query, kind string, limit int) (model.ProviderSearchGroup, error) {
	grp := model.ProviderSearchGroup{Provider: "lrclib", Status: "ok"}
	if kind != "lyrics" && kind != "all" {
		grp.Status = "unsupported"
		return grp, nil
	}
	u := fmt.Sprintf("%s/api/search?q=%s", l.baseURL, url.QueryEscape(query))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return grp, err
	}
	req.Header.Set("User-Agent", "xogram-music-api/1.0 (https://t.me/xogramo)")
	resp, err := l.http.Do(req)
	if err != nil {
		return grp, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return grp, fmt.Errorf("lrclib http %d", resp.StatusCode)
	}
	var items []lrcItem
	if err := json.NewDecoder(resp.Body).Decode(&items); err != nil {
		return grp, err
	}
	maxN := limit
	if kind == "all" && maxN > 8 {
		maxN = 8
	}
	for _, it := range items {
		if it.TrackName == "" {
			continue
		}
		ref := model.TrackRef{Provider: "lrclib", ExternalID: strconv.FormatInt(it.ID, 10)}
		snippet := extractSnippet(it.PlainLyrics, query)
		artists := []string{}
		if strings.TrimSpace(it.ArtistName) != "" {
			artists = append(artists, strings.TrimSpace(it.ArtistName))
		}
		grp.Tracks = append(grp.Tracks, model.CanonicalTrack{
			Ref:           ref,
			Sources:       []model.TrackRef{ref},
			Title:         strings.TrimSpace(it.TrackName),
			Artists:       artists,
			Album:         strings.TrimSpace(it.AlbumName),
			DurationMs:    int(it.Duration * 1000),
			LyricsSnippet: snippet,
		})
		if len(grp.Tracks) >= maxN {
			break
		}
	}
	return grp, nil
}

func (l *LRCLibProvider) GetLyrics(ctx context.Context, artist, title, album string, durationSec int) (model.LyricsResponse, error) {
	key := fmt.Sprintf("lyrics:%s|%s|%d", ranker.NormalizeText(artist), ranker.NormalizeText(title), durationSec/5)
	if l.store != nil {
		if ent, ok := l.store.CacheGet(ctx, key); ok {
			var cached model.LyricsResponse
			if json.Unmarshal(ent.Value, &cached) == nil {
				return cached, nil
			}
		}
	}

	params := url.Values{}
	if artist != "" {
		params.Set("artist_name", artist)
	}
	if title != "" {
		params.Set("track_name", title)
	}
	if album != "" {
		params.Set("album_name", album)
	}
	if durationSec > 0 {
		params.Set("duration", strconv.Itoa(durationSec))
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, l.baseURL+"/api/get?"+params.Encode(), nil)
	if err != nil {
		return model.LyricsResponse{}, err
	}
	req.Header.Set("User-Agent", "xogram-music-api/1.0 (https://t.me/xogramo)")
	resp, err := l.http.Do(req)
	if err != nil {
		return model.LyricsResponse{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK {
		var it lrcItem
		if err := json.NewDecoder(resp.Body).Decode(&it); err == nil && (it.PlainLyrics != "" || it.SyncedLyrics != "" || it.Instrumental) {
			out := model.LyricsResponse{
				Found:        true,
				TrackName:    it.TrackName,
				ArtistName:   it.ArtistName,
				AlbumName:    it.AlbumName,
				DurationMs:   int(it.Duration * 1000),
				Instrumental: it.Instrumental,
				PlainLyrics:  it.PlainLyrics,
				SyncedLyrics: it.SyncedLyrics,
				Source:       "lrclib",
			}
			if l.store != nil {
				if b, err := json.Marshal(out); err == nil {
					l.store.CacheSet(ctx, key, "lyrics", b, LyricsCacheTTL)
				}
			}
			return out, nil
		}
	}

	// Fallback: /api/search if exact /api/get returned 404
	sReq, err := http.NewRequestWithContext(ctx, http.MethodGet,
		l.baseURL+"/api/search?q="+url.QueryEscape(strings.TrimSpace(artist+" "+title)), nil)
	if err != nil {
		return model.LyricsResponse{Found: false}, nil
	}
	sReq.Header.Set("User-Agent", "xogram-music-api/1.0 (https://t.me/xogramo)")
	sResp, err := l.http.Do(sReq)
	if err != nil {
		return model.LyricsResponse{Found: false}, err
	}
	defer sResp.Body.Close()
	if sResp.StatusCode != http.StatusOK {
		return model.LyricsResponse{Found: false}, nil
	}
	var items []lrcItem
	if err := json.NewDecoder(sResp.Body).Decode(&items); err != nil || len(items) == 0 {
		return model.LyricsResponse{Found: false}, nil
	}
	best := items[0]
	for _, it := range items {
		if it.SyncedLyrics != "" && ranker.CleanTitle(it.TrackName) == ranker.CleanTitle(title) {
			best = it
			break
		}
	}
	out := model.LyricsResponse{
		Found:        best.PlainLyrics != "" || best.SyncedLyrics != "" || best.Instrumental,
		TrackName:    best.TrackName,
		ArtistName:   best.ArtistName,
		AlbumName:    best.AlbumName,
		DurationMs:   int(best.Duration * 1000),
		Instrumental: best.Instrumental,
		PlainLyrics:  best.PlainLyrics,
		SyncedLyrics: best.SyncedLyrics,
		Source:       "lrclib",
	}
	if out.Found && l.store != nil {
		if b, err := json.Marshal(out); err == nil {
			l.store.CacheSet(ctx, key, "lyrics", b, LyricsCacheTTL)
		}
	}
	return out, nil
}

func extractSnippet(lyrics, query string) string {
	if lyrics == "" {
		return ""
	}
	qNorm := ranker.NormalizeText(query)
	lines := strings.Split(lyrics, "\n")
	for _, ln := range lines {
		ln = strings.TrimSpace(ln)
		if ln == "" {
			continue
		}
		if qNorm != "" && strings.Contains(ranker.NormalizeText(ln), qNorm) {
			if len(ln) > 120 {
				return ln[:120] + "…"
			}
			return ln
		}
	}
	for _, ln := range lines {
		ln = strings.TrimSpace(ln)
		if ln != "" {
			if len(ln) > 120 {
				return ln[:120] + "…"
			}
			return ln
		}
	}
	return ""
}
