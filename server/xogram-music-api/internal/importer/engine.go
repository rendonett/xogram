package importer

import (
	"context"
	"encoding/base64"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	"xogram-music-api/internal/model"
	"xogram-music-api/internal/providers"
	"xogram-music-api/internal/ranker"
	"xogram-music-api/internal/store"
)

const (
	MatchedThreshold       = 0.80
	LowConfidenceThreshold = 0.50
	DefaultWorkerCount     = 4
)

type Engine struct {
	Store   *store.Store
	Orch    *providers.Orchestrator
	Workers int

	mu       sync.Mutex
	active   map[string]context.CancelFunc
	waiters  map[string][]chan struct{}
}

func NewEngine(st *store.Store, orch *providers.Orchestrator) *Engine {
	return &Engine{
		Store:   st,
		Orch:    orch,
		Workers: DefaultWorkerCount,
		active:  make(map[string]context.CancelFunc),
		waiters: make(map[string][]chan struct{}),
	}
}

func (e *Engine) ResumePendingJobs(ctx context.Context) {
	ids, err := e.Store.ListResumableImportJobs(ctx)
	if err != nil {
		return
	}
	for _, id := range ids {
		e.startJobAsync(ctx, id)
	}
}

func (e *Engine) CreateJob(ctx context.Context, req model.CreateImportRequest) (*model.ImportJob, error) {
	var rawItems []model.ImportRawItem
	sourceType := "items"
	name := strings.TrimSpace(req.Name)

	switch {
	case len(req.Items) > 0:
		rawItems = req.Items
		sourceType = "items"
	case req.FileContent != "":
		sourceType = "file"
		var b []byte
		if req.FileBase64 {
			dec, err := base64.StdEncoding.DecodeString(req.FileContent)
			if err != nil {
				return nil, fmt.Errorf("invalid base64 file_content: %w", err)
			}
			b = dec
		} else {
			b = []byte(req.FileContent)
		}
		parsed, err := ParseImportFile(req.FileName, b)
		if err != nil {
			return nil, err
		}
		rawItems = parsed
		if name == "" && req.FileName != "" {
			name = req.FileName
		}
	case strings.TrimSpace(req.URL) != "":
		sourceType = "url"
		det, ok := DetectPublicURL(req.URL)
		if !ok {
			return nil, fmt.Errorf("unsupported public URL (supported: Deezer playlist/album/artist)")
		}
		switch det.Kind {
		case "playlist":
			plName, items, err := e.Orch.Deezer.GetPublicPlaylistTracks(ctx, det.ID)
			if err != nil {
				return nil, err
			}
			rawItems = items
			if name == "" {
				name = plName
			}
		case "album":
			alName, items, err := e.Orch.Deezer.GetPublicAlbumTracks(ctx, det.ID)
			if err != nil {
				return nil, err
			}
			rawItems = items
			if name == "" {
				name = alName
			}
		case "artist":
			tracks, err := e.Orch.Deezer.GetArtistRelatedTracks(ctx, det.ID, 25)
			if err != nil {
				return nil, err
			}
			for _, tr := range tracks {
				artist := ""
				if len(tr.Artists) > 0 {
					artist = tr.Artists[0]
				}
				rawItems = append(rawItems, model.ImportRawItem{
					Artist: artist, Title: tr.Title, Album: tr.Album, DurationMs: tr.DurationMs, ISRC: tr.ISRC,
				})
			}
		}
	case len(req.Refs) > 0:
		sourceType = "refs"
		for _, r := range req.Refs {
			rawItems = append(rawItems, model.ImportRawItem{RawLine: "ref:" + strings.TrimSpace(r)})
		}
	default:
		return nil, fmt.Errorf("provide file_content, url, refs, or items")
	}

	if len(rawItems) == 0 {
		return nil, fmt.Errorf("no tracks found in import input")
	}
	if len(rawItems) > 2000 {
		rawItems = rawItems[:2000]
	}
	if name == "" {
		name = "Imported Playlist"
	}

	now := time.Now().Unix()
	job := model.ImportJob{
		ID:         uuid.NewString(),
		Name:       name,
		SourceType: sourceType,
		Status:     "pending",
		Progress:   model.ImportProgress{Total: len(rawItems)},
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	if err := e.Store.CreateImportJob(ctx, job, rawItems); err != nil {
		return nil, err
	}
	e.startJobAsync(context.Background(), job.ID)
	return e.Store.GetImportJob(ctx, job.ID, 0, 50)
}

func (e *Engine) WaitForUpdate(ctx context.Context, jobID string, waitSec int) {
	if waitSec <= 0 {
		return
	}
	if waitSec > 20 {
		waitSec = 20
	}
	ch := make(chan struct{}, 1)
	e.mu.Lock()
	e.waiters[jobID] = append(e.waiters[jobID], ch)
	e.mu.Unlock()

	t := time.NewTimer(time.Duration(waitSec) * time.Second)
	defer t.Stop()
	select {
	case <-ctx.Done():
	case <-ch:
	case <-t.C:
	}
}

func (e *Engine) notify(jobID string) {
	e.mu.Lock()
	ws := e.waiters[jobID]
	delete(e.waiters, jobID)
	e.mu.Unlock()
	for _, ch := range ws {
		select {
		case ch <- struct{}{}:
		default:
		}
	}
}

func (e *Engine) startJobAsync(parentCtx context.Context, jobID string) {
	e.mu.Lock()
	if _, exists := e.active[jobID]; exists {
		e.mu.Unlock()
		return
	}
	jobCtx, cancel := context.WithCancel(parentCtx)
	e.active[jobID] = cancel
	e.mu.Unlock()

	go func() {
		defer func() {
			e.mu.Lock()
			delete(e.active, jobID)
			e.mu.Unlock()
			cancel()
			e.notify(jobID)
		}()

		_ = e.Store.UpdateImportJobStatus(jobCtx, jobID, "running", "")
		pending, err := e.Store.GetPendingImportItems(jobCtx, jobID)
		if err != nil {
			_ = e.Store.UpdateImportJobStatus(jobCtx, jobID, "error", err.Error())
			return
		}
		if len(pending) == 0 {
			_ = e.Store.UpdateImportJobStatus(jobCtx, jobID, "review", "")
			return
		}

		workers := e.Workers
		if workers < 1 {
			workers = 3
		}
		if workers > 5 {
			workers = 5
		}

		tasks := make(chan model.ImportItem, len(pending))
		for _, p := range pending {
			tasks <- p
		}
		close(tasks)

		var wg sync.WaitGroup
		for w := 0; w < workers; w++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for item := range tasks {
					if jobCtx.Err() != nil {
						return
					}
					res := e.matchOne(jobCtx, item)
					_ = e.Store.SaveImportItemResult(jobCtx, jobID, res)
					e.notify(jobID)
				}
			}()
		}
		wg.Wait()

		if jobCtx.Err() != nil {
			_ = e.Store.UpdateImportJobStatus(context.Background(), jobID, "canceled", "")
			return
		}
		_ = e.Store.UpdateImportJobStatus(jobCtx, jobID, "review", "")
	}()
}

func (e *Engine) matchOne(ctx context.Context, item model.ImportItem) model.ImportItem {
	// 1. Direct provider:id ref
	if strings.HasPrefix(item.Raw.RawLine, "ref:") {
		parts := strings.SplitN(strings.TrimPrefix(item.Raw.RawLine, "ref:"), ":", 2)
		if len(parts) == 2 && e.Orch != nil {
			if tr, err := e.Orch.LookupByRef(ctx, model.TrackRef{Provider: parts[0], ExternalID: parts[1]}); err == nil && tr != nil {
				item.Status = "matched"
				item.Confidence = 1.0
				item.Selected = tr
				item.Candidates = []model.CanonicalTrack{*tr}
				return item
			}
		}
	}

	// 2. ISRC match first (MusicBrainz / cached ISRC)
	if item.Raw.ISRC != "" && e.Orch != nil && e.Orch.MusicBrainz != nil {
		if tr, err := e.Orch.MusicBrainz.LookupByISRC(ctx, item.Raw.ISRC); err == nil && tr != nil {
			item.Status = "matched"
			item.Confidence = 1.0
			item.Selected = tr
			item.Candidates = []model.CanonicalTrack{*tr}
			return item
		}
	}

	// 3. SearchRanker match with exponential backoff on 429
	q := strings.TrimSpace(item.Raw.Artist + " - " + item.Raw.Title)
	if item.Raw.Artist == "" {
		q = strings.TrimSpace(item.Raw.Title)
	}
	if q == "" {
		q = strings.TrimSpace(item.Raw.RawLine)
	}
	if q == "" || e.Orch == nil {
		item.Status = "unmatched"
		return item
	}

	var searchRes model.SearchResponse
	backoff := 250 * time.Millisecond
	for attempt := 0; attempt < 3; attempt++ {
		searchRes = e.Orch.Search(ctx, q, "tracks", 8)
		rateLimited := false
		for _, g := range searchRes.Groups {
			if strings.Contains(g.Error, "429") {
				rateLimited = true
				break
			}
		}
		if !rateLimited || len(searchRes.Merged) > 0 {
			break
		}
		select {
		case <-ctx.Done():
			return item
		case <-time.After(backoff):
			backoff *= 2
		}
	}

	maxCands := min(5, len(searchRes.Merged))
	item.Candidates = searchRes.Merged[:maxCands]
	if maxCands == 0 {
		item.Status = "unmatched"
		item.Confidence = 0
		return item
	}

	bestIdx := 0
	bestConf := -1.0
	for i, c := range item.Candidates {
		conf := ranker.TrackMatchConfidence(item.Raw.Artist, item.Raw.Title, item.Raw.DurationMs, item.Raw.ISRC, c)
		if conf > bestConf {
			bestConf = conf
			bestIdx = i
		}
	}
	item.Confidence = bestConf
	best := item.Candidates[bestIdx]
	switch {
	case bestConf >= MatchedThreshold:
		item.Status = "matched"
		item.Selected = &best
	case bestConf >= LowConfidenceThreshold:
		item.Status = "low_confidence"
		item.Selected = &best
	default:
		item.Status = "unmatched"
		item.Selected = nil
	}
	return item
}
