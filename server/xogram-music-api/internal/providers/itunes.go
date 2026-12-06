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
)

type ITunesProvider struct {
	http    *http.Client
	baseURL string
}

func NewITunesProvider(hc *http.Client) *ITunesProvider {
	return &ITunesProvider{
		http:    hc,
		baseURL: "https://itunes.apple.com",
	}
}

func (p *ITunesProvider) Name() string { return "itunes" }

type itunesItem struct {
	TrackID         int64  `json:"trackId"`
	CollectionID    int64  `json:"collectionId"`
	ArtistID        int64  `json:"artistId"`
	TrackName       string `json:"trackName"`
	ArtistName      string `json:"artistName"`
	CollectionName  string `json:"collectionName"`
	TrackTimeMillis int    `json:"trackTimeMillis"`
	ArtworkUrl100   string `json:"artworkUrl100"`
	PreviewUrl      string `json:"previewUrl"`
	TrackExplicit   string `json:"trackExplicitness"`
	TrackCount      int    `json:"trackCount"`
}

func (it itunesItem) toCanonicalTrack() model.CanonicalTrack {
	cov := strings.ReplaceAll(it.ArtworkUrl100, "100x100bb", "600x600bb")
	id := strconv.FormatInt(it.TrackID, 10)
	ref := model.TrackRef{Provider: "itunes", ExternalID: id}
	artists := []string{}
	if strings.TrimSpace(it.ArtistName) != "" {
		artists = append(artists, strings.TrimSpace(it.ArtistName))
	}
	return model.CanonicalTrack{
		Ref:        ref,
		Sources:    []model.TrackRef{ref},
		Title:      strings.TrimSpace(it.TrackName),
		Artists:    artists,
		Album:      strings.TrimSpace(it.CollectionName),
		DurationMs: it.TrackTimeMillis,
		CoverURL:   cov,
		PreviewURL: it.PreviewUrl,
		Explicit:   it.TrackExplicit == "explicit",
	}
}

func (p *ITunesProvider) Search(ctx context.Context, query, kind string, limit int) (model.ProviderSearchGroup, error) {
	grp := model.ProviderSearchGroup{Provider: "itunes", Status: "ok"}
	if kind == "lyrics" || kind == "playlists" {
		grp.Status = "unsupported"
		return grp, nil
	}

	entity := "song"
	switch kind {
	case "albums":
		entity = "album"
	case "artists":
		entity = "musicArtist"
	}

	u := fmt.Sprintf("%s/search?term=%s&media=music&entity=%s&limit=%d",
		p.baseURL, url.QueryEscape(query), entity, limit)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return grp, err
	}
	req.Header.Set("User-Agent", "xogram-music-api/1.0")
	resp, err := p.http.Do(req)
	if err != nil {
		return grp, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return grp, fmt.Errorf("itunes http %d", resp.StatusCode)
	}
	var body struct {
		Results []itunesItem `json:"results"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return grp, err
	}

	for _, it := range body.Results {
		switch entity {
		case "album":
			if it.CollectionName != "" {
				grp.Albums = append(grp.Albums, model.CanonicalAlbum{
					Ref:        model.TrackRef{Provider: "itunes", ExternalID: strconv.FormatInt(it.CollectionID, 10)},
					Title:      it.CollectionName,
					Artist:     it.ArtistName,
					CoverURL:   strings.ReplaceAll(it.ArtworkUrl100, "100x100bb", "600x600bb"),
					TrackCount: it.TrackCount,
				})
			}
		case "musicArtist":
			if it.ArtistName != "" {
				grp.Artists = append(grp.Artists, model.CanonicalArtist{
					Ref:  model.TrackRef{Provider: "itunes", ExternalID: strconv.FormatInt(it.ArtistID, 10)},
					Name: it.ArtistName,
				})
			}
		default:
			if it.TrackName != "" && it.TrackID != 0 {
				grp.Tracks = append(grp.Tracks, it.toCanonicalTrack())
			}
		}
	}
	return grp, nil
}

func (p *ITunesProvider) LookupTrack(ctx context.Context, id string) (*model.CanonicalTrack, error) {
	u := fmt.Sprintf("%s/lookup?id=%s", p.baseURL, url.QueryEscape(id))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	resp, err := p.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var body struct {
		Results []itunesItem `json:"results"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return nil, err
	}
	for _, it := range body.Results {
		if it.TrackID != 0 {
			ct := it.toCanonicalTrack()
			return &ct, nil
		}
	}
	return nil, fmt.Errorf("itunes track %s not found", id)
}
