package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"xogram-music-api/internal/httpapi"
	"xogram-music-api/internal/importer"
	"xogram-music-api/internal/providers"
	"xogram-music-api/internal/store"
	"xogram-music-api/internal/wave"
)

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func main() {
	listenAddr := envOr("LISTEN_ADDR", "127.0.0.1:8780")
	dbPath := envOr("DB_PATH", "/var/lib/xogram-music-api/music.db")
	apiKey := os.Getenv("XOGRAM_API_KEY")
	lastFMKey := os.Getenv("LASTFM_API_KEY")

	st, err := store.Open(dbPath)
	if err != nil {
		log.Fatalf("open store (%s): %v", dbPath, err)
	}
	defer st.Close()

	rootCtx, cancel := context.WithCancel(context.Background())
	defer cancel()

	st.StartJanitor(rootCtx, 15*time.Minute)

	orch := providers.NewOrchestrator(st, lastFMKey)
	imp := importer.NewEngine(st, orch)
	imp.ResumePendingJobs(rootCtx)
	wv := wave.NewEngine(orch)

	api := httpapi.NewServer(st, orch, imp, wv, apiKey)
	srv := &http.Server{
		Addr:              listenAddr,
		Handler:           api.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       20 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		log.Printf("xogram-music-api listening on %s (db=%s, auth=%v, lastfm=%v)",
			listenAddr, dbPath, apiKey != "", lastFMKey != "")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("http server: %v", err)
		}
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh
	log.Printf("shutting down xogram-music-api...")
	cancel()

	shutCtx, shutCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutCancel()
	_ = srv.Shutdown(shutCtx)
}
