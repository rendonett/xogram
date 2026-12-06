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
	"xogram-music-api/internal/store"
)

type DeezerProvider struct {
	http    *http.Client
	store   *store.Store
	baseURL string
}

func NewDeezerProvider(hc *http.Client, st *store.Store) *DeezerProvider {
	return &DeezerProvider{
		http:    hc,
		store:   st,
		baseURL: "https://api.deezer.com",
	}
}

func (d *DeezerProvider) Name() string { return "deezer" }

func (d *DeezerProvider) getJSON(ctx context.Context, endpoint string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "xogram-music-api/1.0")
	resp, err := d.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return fmt.Errorf("deezer http %d", resp.StatusCode)
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

type dzTrack struct {
	ID              int64  `json:"id"`
	Title           string `json:"title"`
	Duration        int    `json:"duration"`
	ISRC            string `json:"isrc"`
	Preview         string `json:"preview"`
	ExplicitLyrics  bool   `json:"explicit_lyrics"`
	Artist          struct {
		ID            int64  `json:"id"`
		Name          string `json:"name"`
		PictureMedium string `json:"picture_medium"`
	} `json:"artist"`
	Album struct {
		ID          int64  `json:"id"`
		Title       string `json:"title"`
		CoverMedium string `json:"cover_medium"`
		CoverBig    string `json:"cover_big"`
	} `json:"album"`
}

func (t dzTrack) toCanonical() model.CanonicalTrack {
	cov := t.Album.CoverBig
	if cov == "" {
		cov = t.Album.CoverMedium
	}
	idStr := strconv.FormatInt(t.ID, 10)
	ref := model.TrackRef{Provider: "deezer", ExternalID: idStr}
	artists := []string{}
	if strings.TrimSpace(t.Artist.Name) != "" {
		artists = append(artists, strings.TrimSpace(t.Artist.Name))
	}
	return model.CanonicalTrack{
		Ref:        ref,
		Sources:    []model.TrackRef{ref},
		Title:      strings.TrimSpace(t.Title),
		Artists:    artists,
		Album:      strings.TrimSpace(t.Album.Title),
		DurationMs: t.Duration * 1000,
		ISRC:       strings.TrimSpace(t.ISRC),
		CoverURL:   cov,
		PreviewURL: t.Preview,
		Explicit:   t.ExplicitLyrics,
	}
}

func (d *DeezerProvider) Search(ctx context.Context, query, kind string, limit int) (model.ProviderSearchGroup, error) {
	grp := model.ProviderSearchGroup{Provider: "deezer", Status: "ok"}
	if kind == "lyrics" {
		grp.Status = "unsupported"
		return grp, nil
	}

	encQ := url.QueryEscape(query)
	if kind == "all" || kind == "tracks" {
		var body struct {
			Data []dzTrack `json:"data"`
		}
		if err := d.getJSON(ctx, fmt.Sprintf("%s/search/track?q=%s&limit=%d", d.baseURL, encQ, limit), &body); err != nil {
			return grp, err
		}
		for _, t := range body.Data {
			if t.Title != "" {
				grp.Tracks = append(grp.Tracks, t.toCanonical())
			}
		}
	}

	if kind == "all" || kind == "artists" {
		var body struct {
			Data []struct {
				ID            int64  `json:"id"`
				Name          string `json:"name"`
				PictureMedium string `json:"picture_medium"`
				NbFan         int    `json:"nb_fan"`
				NbAlbum       int    `json:"nb_album"`
			} `json:"data"`
		}
		lim := limit
		if kind == "all" && lim > 6 {
			lim = 6
		}
		if err := d.getJSON(ctx, fmt.Sprintf("%s/search/artist?q=%s&limit=%d", d.baseURL, encQ, lim), &body); err == nil {
			for _, a := range body.Data {
				grp.Artists = append(grp.Artists, model.CanonicalArtist{
					Ref:      model.TrackRef{Provider: "deezer", ExternalID: strconv.FormatInt(a.ID, 10)},
					Name:     a.Name,
					CoverURL: a.PictureMedium,
					Fans:     a.NbFan,
					Albums:   a.NbAlbum,
				})
			}
		}
	}

	if kind == "all" || kind == "albums" {
		var body struct {
			Data []struct {
				ID          int64  `json:"id"`
				Title       string `json:"title"`
				CoverMedium string `json:"cover_medium"`
				NbTracks    int    `json:"nb_tracks"`
				Artist      struct {
					Name string `json:"name"`
				} `json:"artist"`
			} `json:"data"`
		}
		lim := limit
		if kind == "all" && lim > 6 {
			lim = 6
		}
		if err := d.getJSON(ctx, fmt.Sprintf("%s/search/album?q=%s&limit=%d", d.baseURL, encQ, lim), &body); err == nil {
			for _, al := range body.Data {
				grp.Albums = append(grp.Albums, model.CanonicalAlbum{
					Ref:        model.TrackRef{Provider: "deezer", ExternalID: strconv.FormatInt(al.ID, 10)},
					Title:      al.Title,
					Artist:     al.Artist.Name,
					CoverURL:   al.CoverMedium,
					TrackCount: al.NbTracks,
				})
			}
		}
	}

	if kind == "all" || kind == "playlists" {
		var body struct {
			Data []struct {
				ID            int64  `json:"id"`
				Title         string `json:"title"`
				PictureMedium string `json:"picture_medium"`
				NbTracks      int    `json:"nb_tracks"`
				Link          string `json:"link"`
				User          struct {
					Name string `json:"name"`
				} `json:"user"`
			} `json:"data"`
		}
		lim := limit
		if kind == "all" && lim > 6 {
			lim = 6
		}
		if err := d.getJSON(ctx, fmt.Sprintf("%s/search/playlist?q=%s&limit=%d", d.baseURL, encQ, lim), &body); err == nil {
			for _, pl := range body.Data {
				grp.Playlists = append(grp.Playlists, model.CanonicalPlaylist{
					Ref:        model.TrackRef{Provider: "deezer", ExternalID: strconv.FormatInt(pl.ID, 10)},
					Title:      pl.Title,
					Creator:    pl.User.Name,
					CoverURL:   pl.PictureMedium,
					TrackCount: pl.NbTracks,
					PublicURL:  pl.Link,
				})
			}
		}
	}

	return grp, nil
}

func (d *DeezerProvider) GetTrackByID(ctx context.Context, id string) (*model.CanonicalTrack, error) {
	key := "meta:deezer:track:" + id
	if d.store != nil {
		if ent, ok := d.store.CacheGet(ctx, key); ok {
			var ct model.CanonicalTrack
			if json.Unmarshal(ent.Value, &ct) == nil {
				return &ct, nil
			}
		}
	}
	var raw dzTrack
	if err := d.getJSON(ctx, fmt.Sprintf("%s/track/%s", d.baseURL, url.PathEscape(id)), &raw); err != nil {
		return nil, err
	}
	if raw.ID == 0 {
		return nil, fmt.Errorf("deezer track %s not found", id)
	}
	ct := raw.toCanonical()
	if d.store != nil {
		if b, err := json.Marshal(ct); err == nil {
			d.store.CacheSet(ctx, key, "meta", b, MetaCacheTTL)
		}
	}
	return &ct, nil
}

func (d *DeezerProvider) GetPublicPlaylistTracks(ctx context.Context, playlistID string) (string, []model.ImportRawItem, error) {
	var body struct {
		Title  string `json:"title"`
		Tracks struct {
			Data []dzTrack `json:"data"`
		} `json:"tracks"`
	}
	if err := d.getJSON(ctx, fmt.Sprintf("%s/playlist/%s", d.baseURL, url.PathEscape(playlistID)), &body); err != nil {
		return "", nil, err
	}
	items := make([]model.ImportRawItem, 0, len(body.Tracks.Data))
	for _, t := range body.Tracks.Data {
		items = append(items, model.ImportRawItem{
			Artist:     t.Artist.Name,
			Title:      t.Title,
			Album:      t.Album.Title,
			DurationMs: t.Duration * 1000,
			ISRC:       t.ISRC,
		})
	}
	return body.Title, items, nil
}

func (d *DeezerProvider) GetPublicAlbumTracks(ctx context.Context, albumID string) (string, []model.ImportRawItem, error) {
	var body struct {
		Title  string `json:"title"`
		Tracks struct {
			Data []dzTrack `json:"data"`
		} `json:"tracks"`
	}
	if err := d.getJSON(ctx, fmt.Sprintf("%s/album/%s", d.baseURL, url.PathEscape(albumID)), &body); err != nil {
		return "", nil, err
	}
	items := make([]model.ImportRawItem, 0, len(body.Tracks.Data))
	for _, t := range body.Tracks.Data {
		items = append(items, model.ImportRawItem{
			Artist:     t.Artist.Name,
			Title:      t.Title,
			Album:      body.Title,
			DurationMs: t.Duration * 1000,
			ISRC:       t.ISRC,
		})
	}
	return body.Title, items, nil
}

func (d *DeezerProvider) GetArtistRelatedTracks(ctx context.Context, artistName string, limit int) ([]model.CanonicalTrack, error) {
	key := "sim:deezer:" + strings.ToLower(strings.TrimSpace(artistName))
	if d.store != nil {
		if ent, ok := d.store.CacheGet(ctx, key); ok {
			var out []model.CanonicalTrack
			if json.Unmarshal(ent.Value, &out) == nil {
				return out, nil
			}
		}
	}

	var sBody struct {
		Data []struct {
			ID int64 `json:"id"`
		} `json:"data"`
	}
	if err := d.getJSON(ctx, fmt.Sprintf("%s/search/artist?q=%s&limit=1", d.baseURL, url.QueryEscape(artistName)), &sBody); err != nil {
		return nil, err
	}
	if len(sBody.Data) == 0 {
		return nil, nil
	}
	aid := sBody.Data[0].ID

	var relBody struct {
		Data []struct {
			ID int64 `json:"id"`
		} `json:"data"`
	}
	_ = d.getJSON(ctx, fmt.Sprintf("%s/artist/%d/related?limit=6", d.baseURL, aid), &relBody)

	artistIDs := []int64{aid}
	for _, r := range relBody.Data {
		artistIDs = append(artistIDs, r.ID)
	}

	var out []model.CanonicalTrack
	for _, id := range artistIDs {
		var topBody struct {
			Data []dzTrack `json:"data"`
		}
		if err := d.getJSON(ctx, fmt.Sprintf("%s/artist/%d/top?limit=5", d.baseURL, id), &topBody); err != nil {
			continue
		}
		for _, t := range topBody.Data {
			if t.Title != "" {
				out = append(out, t.toCanonical())
			}
		}
		if len(out) >= limit && limit > 0 {
			break
		}
	}
	if len(out) > 0 && d.store != nil {
		if b, err := json.Marshal(out); err == nil {
			d.store.CacheSet(ctx, key, "similar", b, MetaCacheTTL)
		}
	}
	return out, nil
}
