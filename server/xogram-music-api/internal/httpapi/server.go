package httpapi

import (
	"crypto/subtle"
	"encoding/json"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/time/rate"

	"xogram-music-api/internal/importer"
	"xogram-music-api/internal/model"
	"xogram-music-api/internal/providers"
	"xogram-music-api/internal/store"
	"xogram-music-api/internal/wave"
)

type Server struct {
	Store    *store.Store
	Orch     *providers.Orchestrator
	Importer *importer.Engine
	Wave     *wave.Engine
	APIKey   string

	rlMu     sync.Mutex
	limiters map[string]*ipLimiter
}

type ipLimiter struct {
	lim      *rate.Limiter
	lastSeen time.Time
}

func NewServer(st *store.Store, orch *providers.Orchestrator, imp *importer.Engine, wv *wave.Engine, apiKey string) *Server {
	s := &Server{
		Store:    st,
		Orch:     orch,
		Importer: imp,
		Wave:     wv,
		APIKey:   strings.TrimSpace(apiKey),
		limiters: make(map[string]*ipLimiter),
	}
	return s
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.handleHealth)
	mux.HandleFunc("GET /v1/search", s.authAndLimit(s.handleSearch))
	mux.HandleFunc("GET /v1/suggest", s.authAndLimit(s.handleSuggest))
	mux.HandleFunc("GET /v1/lyrics", s.authAndLimit(s.handleLyrics))
	mux.HandleFunc("POST /v1/imports", s.authAndLimit(s.handleCreateImport))
	mux.HandleFunc("GET /v1/imports/{id}", s.authAndLimit(s.handleGetImport))
	mux.HandleFunc("PATCH /v1/imports/{id}/items/{index}", s.authAndLimit(s.handlePatchImportItem))
	mux.HandleFunc("POST /v1/wave", s.authAndLimit(s.handleWave))
	return mux
}

func (s *Server) authAndLimit(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.allowIP(clientIP(r)) {
			w.Header().Set("Retry-After", "2")
			writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": "rate limit exceeded"})
			return
		}
		if s.APIKey != "" {
			got := strings.TrimSpace(r.Header.Get("X-Xogram-Api-Key"))
			if got == "" {
				auth := strings.TrimSpace(r.Header.Get("Authorization"))
				if strings.HasPrefix(strings.ToLower(auth), "bearer ") {
					got = strings.TrimSpace(auth[7:])
				}
			}
			if subtle.ConstantTimeCompare([]byte(got), []byte(s.APIKey)) != 1 {
				writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid or missing API key"})
				return
			}
		}
		next(w, r)
	}
}

func clientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		return strings.TrimSpace(strings.Split(xff, ",")[0])
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil {
		return host
	}
	return r.RemoteAddr
}

func (s *Server) allowIP(ip string) bool {
	s.rlMu.Lock()
	defer s.rlMu.Unlock()
	now := time.Now()
	if len(s.limiters) > 1024 {
		for k, v := range s.limiters {
			if now.Sub(v.lastSeen) > 5*time.Minute {
				delete(s.limiters, k)
			}
		}
	}
	ent, ok := s.limiters[ip]
	if !ok {
		ent = &ipLimiter{lim: rate.NewLimiter(rate.Limit(10), 30)}
		s.limiters[ip] = ent
	}
	ent.lastSeen = now
	return ent.lim.Allow()
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status": "ok",
		"service": "xogram-music-api",
		"lastfm_enabled": s.Orch != nil && s.Orch.LastFM != nil && s.Orch.LastFM.Enabled(),
	})
}

func (s *Server) handleSearch(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	kind := strings.TrimSpace(r.URL.Query().Get("type"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if q == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "query parameter q is required"})
		return
	}

	res := s.Orch.Search(r.Context(), q, kind, limit)
	writeJSONWithETag(w, r, res)
}

func (s *Server) handleSuggest(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	res := s.Orch.Suggest(r.Context(), q)
	writeJSONWithETag(w, r, res)
}

func (s *Server) handleLyrics(w http.ResponseWriter, r *http.Request) {
	artist := strings.TrimSpace(r.URL.Query().Get("artist"))
	title := strings.TrimSpace(r.URL.Query().Get("title"))
	album := strings.TrimSpace(r.URL.Query().Get("album"))
	durSec, _ := strconv.Atoi(r.URL.Query().Get("duration"))
	if title == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "title parameter is required"})
		return
	}
	res, err := s.Orch.LRCLib.GetLyrics(r.Context(), artist, title, album, durSec)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
		return
	}
	writeJSONWithETag(w, r, res)
}

func (s *Server) handleCreateImport(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, importer.MaxImportFileBytes+512*1024)
	var req model.CreateImportRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json body: " + err.Error()})
		return
	}
	job, err := s.Importer.CreateJob(r.Context(), req)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusAccepted, job)
}

func (s *Server) handleGetImport(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	after, _ := strconv.Atoi(r.URL.Query().Get("after"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	waitSec, _ := strconv.Atoi(r.URL.Query().Get("wait"))

	job, err := s.Store.GetImportJob(r.Context(), id, after, limit)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "import job not found"})
		return
	}
	if waitSec > 0 && (job.Status == "pending" || job.Status == "running") {
		s.Importer.WaitForUpdate(r.Context(), id, waitSec)
		if updated, uErr := s.Store.GetImportJob(r.Context(), id, after, limit); uErr == nil {
			job = updated
		}
	}
	writeJSON(w, http.StatusOK, job)
}

func (s *Server) handlePatchImportItem(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	idx, err := strconv.Atoi(r.PathValue("index"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid index"})
		return
	}
	var req model.PatchImportItemRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json body"})
		return
	}
	item, err := s.Store.PatchImportItem(r.Context(), id, idx, req)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) handleWave(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 256*1024)
	var req model.WaveRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json body"})
		return
	}
	res := s.Wave.Generate(r.Context(), req)
	writeJSON(w, http.StatusOK, res)
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeJSONWithETag(w http.ResponseWriter, r *http.Request, v any) {
	b, err := json.Marshal(v)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "marshal error"})
		return
	}
	etag := store.ComputeETag(b)
	w.Header().Set("ETag", etag)
	w.Header().Set("Cache-Control", "private, max-age=60")
	if inm := strings.TrimSpace(r.Header.Get("If-None-Match")); inm != "" && inm == etag {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(b)
}
