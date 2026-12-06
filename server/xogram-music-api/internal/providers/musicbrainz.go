package providers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"golang.org/x/time/rate"

	"xogram-music-api/internal/model"
	"xogram-music-api/internal/store"
)

type MusicBrainzProvider struct {
	http        *http.Client
	store       *store.Store
	limiter     *rate.Limiter
	mbBaseURL   string
	lbBaseURL   string
}

func NewMusicBrainzProvider(hc *http.Client, st *store.Store) *MusicBrainzProvider {
	return &MusicBrainzProvider{
		http:      hc,
		store:     st,
		limiter:   rate.NewLimiter(rate.Limit(1), 1), // Strict MusicBrainz 1 req/s policy
		mbBaseURL: "https://musicbrainz.org/ws/2",
		lbBaseURL: "https://labs.api.listenbrainz.org",
	}
}

func (m *MusicBrainzProvider) Name() string { return "musicbrainz" }

type mbRecording struct {
	ID           string   `json:"id"`
	Title        string   `json:"title"`
	Length       int      `json:"length"`
	ISRCs        []string `json:"isrcs"`
	ArtistCredit []struct {
		Name   string `json:"name"`
		Artist struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"artist"`
	} `json:"artist-credit"`
	Releases []struct {
		Title string `json:"title"`
	} `json:"releases"`
}

func (r mbRecording) toCanonical() model.CanonicalTrack {
	ref := model.TrackRef{Provider: "musicbrainz", ExternalID: r.ID}
	artists := make([]string, 0, len(r.ArtistCredit))
	for _, ac := range r.ArtistCredit {
		n := strings.TrimSpace(ac.Name)
		if n == "" {
			n = strings.TrimSpace(ac.Artist.Name)
		}
		if n != "" {
			artists = append(artists, n)
		}
	}
	album := ""
	if len(r.Releases) > 0 {
		album = strings.TrimSpace(r.Releases[0].Title)
	}
	isrc := ""
	if len(r.ISRCs) > 0 {
		isrc = strings.TrimSpace(r.ISRCs[0])
	}
	return model.CanonicalTrack{
		Ref:        ref,
		Sources:    []model.TrackRef{ref},
		Title:      strings.TrimSpace(r.Title),
		Artists:    artists,
		Album:      album,
		DurationMs: r.Length,
		ISRC:       isrc,
	}
}

func (m *MusicBrainzProvider) Search(ctx context.Context, query, kind string, limit int) (model.ProviderSearchGroup, error) {
	grp := model.ProviderSearchGroup{Provider: "musicbrainz", Status: "ok"}
	if kind != "all" && kind != "tracks" {
		grp.Status = "unsupported"
		return grp, nil
	}
	if err := m.limiter.Wait(ctx); err != nil {
		return grp, err
	}
	lim := limit
	if lim > 15 {
		lim = 15
	}
	u := fmt.Sprintf("%s/recording/?query=%s&fmt=json&limit=%d", m.mbBaseURL, url.QueryEscape(query), lim)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return grp, err
	}
	req.Header.Set("User-Agent", "xogram-music-api/1.0 ( https://t.me/xogramo )")
	req.Header.Set("Accept", "application/json")
	resp, err := m.http.Do(req)
	if err != nil {
		return grp, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return grp, fmt.Errorf("musicbrainz http %d", resp.StatusCode)
	}
	var body struct {
		Recordings []mbRecording `json:"recordings"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return grp, err
	}
	for _, r := range body.Recordings {
		if r.Title != "" && r.ID != "" {
			grp.Tracks = append(grp.Tracks, r.toCanonical())
		}
	}
	return grp, nil
}

func (m *MusicBrainzProvider) LookupByISRC(ctx context.Context, isrc string) (*model.CanonicalTrack, error) {
	isrc = strings.ToUpper(strings.TrimSpace(isrc))
	if isrc == "" {
		return nil, fmt.Errorf("empty isrc")
	}
	key := "meta:isrc:" + isrc
	if m.store != nil {
		if ent, ok := m.store.CacheGet(ctx, key); ok {
			var ct model.CanonicalTrack
			if json.Unmarshal(ent.Value, &ct) == nil {
				return &ct, nil
			}
		}
	}
	if err := m.limiter.Wait(ctx); err != nil {
		return nil, err
	}
	u := fmt.Sprintf("%s/isrc/%s?fmt=json&inc=artist-credits+releases", m.mbBaseURL, url.PathEscape(isrc))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "xogram-music-api/1.0 ( https://t.me/xogramo )")
	resp, err := m.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("musicbrainz isrc http %d", resp.StatusCode)
	}
	var body struct {
		Recordings []mbRecording `json:"recordings"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil || len(body.Recordings) == 0 {
		return nil, fmt.Errorf("isrc %s not found", isrc)
	}
	ct := body.Recordings[0].toCanonical()
	ct.ISRC = isrc
	if m.store != nil {
		if b, err := json.Marshal(ct); err == nil {
			m.store.CacheSet(ctx, key, "meta", b, MetaCacheTTL)
		}
	}
	return &ct, nil
}

func (m *MusicBrainzProvider) LookupRecording(ctx context.Context, mbid string) (*model.CanonicalTrack, error) {
	key := "meta:mb:rec:" + mbid
	if m.store != nil {
		if ent, ok := m.store.CacheGet(ctx, key); ok {
			var ct model.CanonicalTrack
			if json.Unmarshal(ent.Value, &ct) == nil {
				return &ct, nil
			}
		}
	}
	if err := m.limiter.Wait(ctx); err != nil {
		return nil, err
	}
	u := fmt.Sprintf("%s/recording/%s?fmt=json&inc=artist-credits+releases+isrcs", m.mbBaseURL, url.PathEscape(mbid))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "xogram-music-api/1.0 ( https://t.me/xogramo )")
	resp, err := m.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("musicbrainz recording http %d", resp.StatusCode)
	}
	var rec mbRecording
	if err := json.NewDecoder(resp.Body).Decode(&rec); err != nil {
		return nil, err
	}
	ct := rec.toCanonical()
	if m.store != nil {
		if b, err := json.Marshal(ct); err == nil {
			m.store.CacheSet(ctx, key, "meta", b, MetaCacheTTL)
		}
	}
	return &ct, nil
}

// GetSimilarFromListenBrainz resolves an artist/recording MBID and queries ListenBrainz similar artists/recordings.
func (m *MusicBrainzProvider) GetSimilarFromListenBrainz(ctx context.Context, artist, title string) ([]model.CanonicalTrack, error) {
	key := "sim:lb:" + strings.ToLower(strings.TrimSpace(artist+"|"+title))
	if m.store != nil {
		if ent, ok := m.store.CacheGet(ctx, key); ok {
			var cached []model.CanonicalTrack
			if json.Unmarshal(ent.Value, &cached) == nil {
				return cached, nil
			}
		}
	}

	// Step 1: Lookup recording MBID via open MusicBrainz recording search (cached + 1 req/s limiter)
	if err := m.limiter.Wait(ctx); err != nil {
		return nil, err
	}
	mbQ := fmt.Sprintf("recording:\"%s\" AND artist:\"%s\"", strings.ReplaceAll(title, "\"", ""), strings.ReplaceAll(artist, "\"", ""))
	lu := fmt.Sprintf("%s/recording/?query=%s&fmt=json&limit=1", m.mbBaseURL, url.QueryEscape(mbQ))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, lu, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "xogram-music-api/1.0 ( https://t.me/xogramo )")
	req.Header.Set("Accept", "application/json")
	resp, err := m.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return nil, nil
	}
	var mbRes struct {
		Recordings []struct {
			ID string `json:"id"`
		} `json:"recordings"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&mbRes); err != nil || len(mbRes.Recordings) == 0 || mbRes.Recordings[0].ID == "" {
		return nil, nil
	}
	recMBID := mbRes.Recordings[0].ID

	// Step 2: Query open ListenBrainz Labs similar-recordings endpoint
	su := fmt.Sprintf("%s/similar-recordings/json?recording_mbids=%s&algorithm=session_based_days_7500_session_300_contribution_5_threshold_15_limit_50_skip_30_top_n_listeners_1000",
		m.lbBaseURL, url.QueryEscape(recMBID))
	sReq, err := http.NewRequestWithContext(ctx, http.MethodGet, su, nil)
	if err != nil {
		return nil, err
	}
	sReq.Header.Set("User-Agent", "xogram-music-api/1.0 ( https://t.me/xogramo )")
	sResp, err := m.http.Do(sReq)
	if err != nil {
		return nil, err
	}
	defer sResp.Body.Close()
	if sResp.StatusCode >= 400 {
		return nil, nil
	}
	var simItems []struct {
		RecordingMBID string `json:"recording_mbid"`
		RecordingName string `json:"recording_name"`
		ArtistCredit  string `json:"artist_credit_name"`
		ReleaseName   string `json:"release_name"`
	}
	if err := json.NewDecoder(sResp.Body).Decode(&simItems); err != nil {
		return nil, err
	}

	var out []model.CanonicalTrack
	for _, s := range simItems {
		if s.RecordingName == "" || s.ArtistCredit == "" {
			continue
		}
		ref := model.TrackRef{Provider: "musicbrainz", ExternalID: s.RecordingMBID}
		out = append(out, model.CanonicalTrack{
			Ref:     ref,
			Sources: []model.TrackRef{ref},
			Title:   s.RecordingName,
			Artists: []string{s.ArtistCredit},
			Album:   s.ReleaseName,
		})
		if len(out) >= 15 {
			break
		}
	}
	if len(out) > 0 && m.store != nil {
		if b, err := json.Marshal(out); err == nil {
			m.store.CacheSet(ctx, key, "similar", b, MetaCacheTTL)
		}
	}
	return out, nil
}
