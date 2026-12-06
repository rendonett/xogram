package providers

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"xogram-music-api/internal/model"
	"xogram-music-api/internal/store"
)

type fakeProvider struct {
	name  string
	calls atomic.Int32
	fn    func(ctx context.Context, query, kind string, limit int) (model.ProviderSearchGroup, error)
}

func (f *fakeProvider) Name() string { return f.name }
func (f *fakeProvider) Search(ctx context.Context, query, kind string, limit int) (model.ProviderSearchGroup, error) {
	f.calls.Add(1)
	return f.fn(ctx, query, kind, limit)
}

func TestOrchestratorTimeoutAndNoErrorCache(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	fast := &fakeProvider{
		name: "deezer",
		fn: func(ctx context.Context, query, kind string, limit int) (model.ProviderSearchGroup, error) {
			return model.ProviderSearchGroup{
				Provider: "deezer",
				Status:   "ok",
				Tracks: []model.CanonicalTrack{
					{
						Ref:        model.TrackRef{Provider: "deezer", ExternalID: "1"},
						Title:      "Numb",
						Artists:    []string{"Linkin Park"},
						DurationMs: 187000,
					},
				},
			}, nil
		},
	}

	slow := &fakeProvider{
		name: "slowprov",
		fn: func(ctx context.Context, query, kind string, limit int) (model.ProviderSearchGroup, error) {
			select {
			case <-ctx.Done():
				return model.ProviderSearchGroup{Provider: "slowprov"}, ctx.Err()
			case <-time.After(5 * time.Second):
				return model.ProviderSearchGroup{Provider: "slowprov", Status: "ok"}, nil
			}
		},
	}

	flaky := &fakeProvider{
		name: "flaky",
		fn: func(ctx context.Context, query, kind string, limit int) (model.ProviderSearchGroup, error) {
			if fl := 0; fl == 0 {
				return model.ProviderSearchGroup{Provider: "flaky"}, errors.New("upstream 503")
			}
			return model.ProviderSearchGroup{}, nil
		},
	}

	orch := &Orchestrator{
		Store:     st,
		Providers: []SearchProvider{fast, slow, flaky},
	}

	// 1st call: slow times out (3s), flaky fails, fast succeeds
	res1 := orch.Search(context.Background(), "Linkin Park - Numb", "all", 10)
	if len(res1.Merged) != 1 || res1.Merged[0].Title != "Numb" {
		t.Fatalf("expected fast provider result despite timeout/failure, got %#v", res1.Merged)
	}
	statuses := map[string]string{}
	for _, g := range res1.Groups {
		statuses[g.Provider] = g.Status
	}
	if statuses["deezer"] != "ok" || statuses["slowprov"] != "timeout" || statuses["flaky"] != "failed" {
		t.Fatalf("unexpected group statuses: %#v", statuses)
	}

	// 2nd call: fast MUST come from cache (calls stays 1), while flaky MUST be re-queried (errors are NOT cached!)
	orch.Providers = []SearchProvider{fast, flaky}
	_ = orch.Search(context.Background(), "Linkin Park - Numb", "all", 10)
	if fast.calls.Load() != 1 {
		t.Fatalf("expected ok provider to be cached (calls=1), got %d", fast.calls.Load())
	}
	if flaky.calls.Load() != 2 {
		t.Fatalf("expected failed provider NOT to be cached (calls=2), got %d", flaky.calls.Load())
	}
}
