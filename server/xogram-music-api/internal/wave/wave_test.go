package wave

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"xogram-music-api/internal/model"
	"xogram-music-api/internal/providers"
	"xogram-music-api/internal/store"
)

func TestWaveSeedsExcludesStartTrackAndFiltersLanguage(t *testing.T) {
	// Mock Last.fm HTTP server returning the seed track itself + 2 other tracks (one RU, one EN)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"similartracks": map[string]any{
				"track": []map[string]any{
					{"name": "Numb", "duration": 187, "mbid": "seed-1", "artist": map[string]any{"name": "Linkin Park"}},
					{"name": "In The End", "duration": 216, "mbid": "sim-2", "artist": map[string]any{"name": "Linkin Park"}},
					{"name": "Группа крови", "duration": 280, "mbid": "sim-3", "artist": map[string]any{"name": "Кино"}},
				},
			},
		})
	}))
	defer srv.Close()

	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	orch := providers.NewOrchestrator(st, "test-key")
	// Point LastFM to mock and disable external Deezer/MB for unit test determinism
	orch.Deezer = nil
	orch.MusicBrainz = nil
	// Swap LastFM base URL using exported helper via NewLastFMProviderWithURL? Let's test via custom HTTP transport!
	orch.HTTP.Transport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
		req2 := req.Clone(req.Context())
		req2.URL.Scheme = "http"
		req2.URL.Host = srv.Listener.Addr().String()
		return http.DefaultTransport.RoundTrip(req2)
	})

	eng := NewEngine(orch)
	resp := eng.Generate(context.Background(), model.WaveRequest{
		Mode: "seeds",
		Seeds: []model.WaveSeed{
			{Artist: "Linkin Park", Title: "Numb", Ref: model.TrackRef{Provider: "lastfm", ExternalID: "seed-1"}},
		},
		Language: "foreign",
		Limit:    10,
	})

	if len(resp.Tracks) != 1 {
		t.Fatalf("expected exactly 1 track (seed excluded, RU filtered out), got %#v", resp.Tracks)
	}
	if resp.Tracks[0].Title != "In The End" {
		t.Fatalf("expected 'In The End', got %q", resp.Tracks[0].Title)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
