package store

import (
	"container/list"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	_ "modernc.org/sqlite"

	"xogram-music-api/internal/model"
)

const (
	MaxDBSizeBytes = 1024 * 1024 * 1024 // 1 GiB hard cap
	DefaultLRUCap  = 512
)

type CacheEntry struct {
	Value     []byte
	ETag      string
	ExpiresAt int64
}

type lruItem struct {
	key   string
	entry CacheEntry
}

type Store struct {
	db     *sql.DB
	dbPath string

	lruMu  sync.Mutex
	lruCap int
	lruMap map[string]*list.Element
	lruLst *list.List
}

func Open(dbPath string) (*Store, error) {
	if dbPath != ":memory:" {
		if err := os.MkdirAll(filepath.Dir(dbPath), 0o750); err != nil {
			return nil, fmt.Errorf("mkdir db dir: %w", err)
		}
	}
	dsn := dbPath
	if dbPath != ":memory:" {
		dsn = fmt.Sprintf("file:%s?_pragma=journal_mode(WAL)&_pragma=synchronous(NORMAL)&_pragma=busy_timeout(5000)&_pragma=temp_store(MEMORY)&_pragma=cache_size(-16000)", dbPath)
	}
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	if dbPath == ":memory:" {
		db.SetMaxOpenConns(1)
		db.SetMaxIdleConns(1)
	} else {
		// Single writer / small pool avoids SQLITE_BUSY under moderate load.
		db.SetMaxOpenConns(4)
		db.SetMaxIdleConns(2)
	}

	if err := migrate(db); err != nil {
		_ = db.Close()
		return nil, err
	}

	return &Store{
		db:     db,
		dbPath: dbPath,
		lruCap: DefaultLRUCap,
		lruMap: make(map[string]*list.Element, DefaultLRUCap),
		lruLst: list.New(),
	}, nil
}

func migrate(db *sql.DB) error {
	stmts := []string{
		`PRAGMA journal_mode=WAL;`,
		`CREATE TABLE IF NOT EXISTS kv_cache (
			cache_key  TEXT PRIMARY KEY,
			category   TEXT NOT NULL,
			payload    BLOB NOT NULL,
			etag       TEXT NOT NULL,
			created_at INTEGER NOT NULL,
			expires_at INTEGER NOT NULL
		);`,
		`CREATE INDEX IF NOT EXISTS idx_kv_cache_expires ON kv_cache(expires_at);`,
		`CREATE INDEX IF NOT EXISTS idx_kv_cache_category ON kv_cache(category, created_at);`,
		`CREATE TABLE IF NOT EXISTS import_jobs (
			id          TEXT PRIMARY KEY,
			name        TEXT NOT NULL,
			source_type TEXT NOT NULL,
			status      TEXT NOT NULL,
			error_msg   TEXT NOT NULL DEFAULT '',
			total       INTEGER NOT NULL DEFAULT 0,
			done        INTEGER NOT NULL DEFAULT 0,
			matched     INTEGER NOT NULL DEFAULT 0,
			low_conf    INTEGER NOT NULL DEFAULT 0,
			unmatched   INTEGER NOT NULL DEFAULT 0,
			created_at  INTEGER NOT NULL,
			updated_at  INTEGER NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS import_items (
			job_id      TEXT NOT NULL,
			item_index  INTEGER NOT NULL,
			raw_json    TEXT NOT NULL,
			status      TEXT NOT NULL,
			confidence  REAL NOT NULL DEFAULT 0,
			selected_json   TEXT NOT NULL DEFAULT '',
			candidates_json TEXT NOT NULL DEFAULT '[]',
			PRIMARY KEY (job_id, item_index),
			FOREIGN KEY (job_id) REFERENCES import_jobs(id) ON DELETE CASCADE
		);`,
		`CREATE INDEX IF NOT EXISTS idx_import_jobs_status ON import_jobs(status, updated_at);`,
	}
	for _, s := range stmts {
		if _, err := db.Exec(s); err != nil {
			return fmt.Errorf("migrate %q: %w", s[:min(40, len(s))], err)
		}
	}
	return nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func ComputeETag(payload []byte) string {
	sum := sha256.Sum256(payload)
	return `"` + hex.EncodeToString(sum[:12]) + `"`
}

func (s *Store) CacheGet(ctx context.Context, key string) (CacheEntry, bool) {
	now := time.Now().Unix()

	s.lruMu.Lock()
	if el, ok := s.lruMap[key]; ok {
		it := el.Value.(*lruItem)
		if it.entry.ExpiresAt > now {
			s.lruLst.MoveToFront(el)
			ent := it.entry
			s.lruMu.Unlock()
			return ent, true
		}
		s.lruLst.Remove(el)
		delete(s.lruMap, key)
	}
	s.lruMu.Unlock()

	var payload []byte
	var etag string
	var expiresAt int64
	err := s.db.QueryRowContext(ctx,
		`SELECT payload, etag, expires_at FROM kv_cache WHERE cache_key = ? AND expires_at > ?`,
		key, now,
	).Scan(&payload, &etag, &expiresAt)
	if err != nil {
		return CacheEntry{}, false
	}
	ent := CacheEntry{Value: payload, ETag: etag, ExpiresAt: expiresAt}
	s.lruPut(key, ent)
	return ent, true
}

func (s *Store) CacheSet(ctx context.Context, key, category string, payload []byte, ttl time.Duration) string {
	now := time.Now().Unix()
	exp := now + int64(ttl.Seconds())
	etag := ComputeETag(payload)

	_, _ = s.db.ExecContext(ctx, `
		INSERT INTO kv_cache (cache_key, category, payload, etag, created_at, expires_at)
		VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT(cache_key) DO UPDATE SET
			category=excluded.category,
			payload=excluded.payload,
			etag=excluded.etag,
			created_at=excluded.created_at,
			expires_at=excluded.expires_at
	`, key, category, payload, etag, now, exp)

	s.lruPut(key, CacheEntry{Value: payload, ETag: etag, ExpiresAt: exp})
	return etag
}

func (s *Store) lruPut(key string, ent CacheEntry) {
	s.lruMu.Lock()
	defer s.lruMu.Unlock()
	if el, ok := s.lruMap[key]; ok {
		el.Value.(*lruItem).entry = ent
		s.lruLst.MoveToFront(el)
		return
	}
	el := s.lruLst.PushFront(&lruItem{key: key, entry: ent})
	s.lruMap[key] = el
	for s.lruLst.Len() > s.lruCap {
		back := s.lruLst.Back()
		if back == nil {
			break
		}
		it := back.Value.(*lruItem)
		delete(s.lruMap, it.key)
		s.lruLst.Remove(back)
	}
}

// Cleanup removes expired cache rows, old finished import jobs (>7 days),
// and evicts oldest cache entries if the SQLite file approaches the 1 GiB cap.
func (s *Store) Cleanup(ctx context.Context) error {
	now := time.Now().Unix()
	if _, err := s.db.ExecContext(ctx, `DELETE FROM kv_cache WHERE expires_at <= ?`, now); err != nil {
		return err
	}
	jobCutoff := now - int64((7 * 24 * time.Hour).Seconds())
	_, _ = s.db.ExecContext(ctx, `DELETE FROM import_items WHERE job_id IN (SELECT id FROM import_jobs WHERE status IN ('saved','canceled','error','review') AND updated_at < ?)`, jobCutoff)
	_, _ = s.db.ExecContext(ctx, `DELETE FROM import_jobs WHERE status IN ('saved','canceled','error','review') AND updated_at < ?`, jobCutoff)

	if s.dbPath != ":memory:" {
		if fi, err := os.Stat(s.dbPath); err == nil && fi.Size() > (MaxDBSizeBytes*85)/100 {
			// Evict oldest 25% of cache rows
			_, _ = s.db.ExecContext(ctx, `DELETE FROM kv_cache WHERE cache_key IN (SELECT cache_key FROM kv_cache ORDER BY created_at ASC LIMIT (SELECT MAX(100, COUNT(*)/4) FROM kv_cache))`)
			_, _ = s.db.ExecContext(ctx, `PRAGMA wal_checkpoint(TRUNCATE);`)
		}
	}
	return nil
}

func (s *Store) StartJanitor(ctx context.Context, interval time.Duration) {
	go func() {
		t := time.NewTicker(interval)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				_ = s.Cleanup(ctx)
			}
		}
	}()
}

// ============================================================================
// Import Job Persistence
// ============================================================================

func (s *Store) CreateImportJob(ctx context.Context, job model.ImportJob, rawItems []model.ImportRawItem) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	_, err = tx.ExecContext(ctx, `
		INSERT INTO import_jobs (id, name, source_type, status, error_msg, total, done, matched, low_conf, unmatched, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, 0, 0, 0, 0, ?, ?)
	`, job.ID, job.Name, job.SourceType, job.Status, job.Error, len(rawItems), job.CreatedAt, job.UpdatedAt)
	if err != nil {
		return err
	}

	stmt, err := tx.PrepareContext(ctx, `
		INSERT INTO import_items (job_id, item_index, raw_json, status, confidence, selected_json, candidates_json)
		VALUES (?, ?, ?, 'pending', 0, '', '[]')
	`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for i, it := range rawItems {
		rawB, _ := json.Marshal(it)
		if _, err := stmt.ExecContext(ctx, job.ID, i, string(rawB)); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) UpdateImportJobStatus(ctx context.Context, jobID, status, errMsg string) error {
	_, err := s.db.ExecContext(ctx, `
		UPDATE import_jobs SET status = ?, error_msg = ?, updated_at = ? WHERE id = ?
	`, status, errMsg, time.Now().Unix(), jobID)
	return err
}

func (s *Store) SaveImportItemResult(ctx context.Context, jobID string, item model.ImportItem) error {
	selB := ""
	if item.Selected != nil {
		b, _ := json.Marshal(item.Selected)
		selB = string(b)
	}
	candB, _ := json.Marshal(item.Candidates)

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	_, err = tx.ExecContext(ctx, `
		UPDATE import_items
		SET status = ?, confidence = ?, selected_json = ?, candidates_json = ?
		WHERE job_id = ? AND item_index = ?
	`, item.Status, item.Confidence, selB, string(candB), jobID, item.Index)
	if err != nil {
		return err
	}

	if err := recomputeJobProgressTx(ctx, tx, jobID); err != nil {
		return err
	}
	return tx.Commit()
}

func recomputeJobProgressTx(ctx context.Context, tx *sql.Tx, jobID string) error {
	var total, done, matched, lowConf, unmatched int
	err := tx.QueryRowContext(ctx, `
		SELECT
			COUNT(*),
			SUM(CASE WHEN status != 'pending' THEN 1 ELSE 0 END),
			SUM(CASE WHEN status = 'matched' THEN 1 ELSE 0 END),
			SUM(CASE WHEN status = 'low_confidence' THEN 1 ELSE 0 END),
			SUM(CASE WHEN status = 'unmatched' THEN 1 ELSE 0 END)
		FROM import_items WHERE job_id = ?
	`, jobID).Scan(&total, &done, &matched, &lowConf, &unmatched)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `
		UPDATE import_jobs
		SET total = ?, done = ?, matched = ?, low_conf = ?, unmatched = ?, updated_at = ?
		WHERE id = ?
	`, total, done, matched, lowConf, unmatched, time.Now().Unix(), jobID)
	return err
}

func (s *Store) GetImportJob(ctx context.Context, jobID string, after, limit int) (*model.ImportJob, error) {
	var job model.ImportJob
	err := s.db.QueryRowContext(ctx, `
		SELECT id, name, source_type, status, error_msg, total, done, matched, low_conf, unmatched, created_at, updated_at
		FROM import_jobs WHERE id = ?
	`, jobID).Scan(
		&job.ID, &job.Name, &job.SourceType, &job.Status, &job.Error,
		&job.Progress.Total, &job.Progress.Done, &job.Progress.Matched, &job.Progress.LowConfidence, &job.Progress.Unmatched,
		&job.CreatedAt, &job.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	if limit <= 0 {
		limit = 100
	}
	if limit > 500 {
		limit = 500
	}

	rows, err := s.db.QueryContext(ctx, `
		SELECT item_index, raw_json, status, confidence, selected_json, candidates_json
		FROM import_items
		WHERE job_id = ? AND item_index >= ?
		ORDER BY item_index ASC
		LIMIT ?
	`, jobID, after, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	job.Items = make([]model.ImportItem, 0)
	for rows.Next() {
		var it model.ImportItem
		var rawS, selS, candS string
		if err := rows.Scan(&it.Index, &rawS, &it.Status, &it.Confidence, &selS, &candS); err != nil {
			return nil, err
		}
		_ = json.Unmarshal([]byte(rawS), &it.Raw)
		if selS != "" {
			var sel model.CanonicalTrack
			if json.Unmarshal([]byte(selS), &sel) == nil {
				it.Selected = &sel
			}
		}
		if candS != "" {
			_ = json.Unmarshal([]byte(candS), &it.Candidates)
		}
		job.Items = append(job.Items, it)
	}
	return &job, nil
}

func (s *Store) ListResumableImportJobs(ctx context.Context) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id FROM import_jobs WHERE status IN ('pending', 'running') ORDER BY created_at ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err == nil {
			ids = append(ids, id)
		}
	}
	return ids, nil
}

func (s *Store) GetPendingImportItems(ctx context.Context, jobID string) ([]model.ImportItem, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT item_index, raw_json FROM import_items
		WHERE job_id = ? AND status = 'pending'
		ORDER BY item_index ASC
	`, jobID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.ImportItem
	for rows.Next() {
		var it model.ImportItem
		var rawS string
		if err := rows.Scan(&it.Index, &rawS); err != nil {
			return nil, err
		}
		_ = json.Unmarshal([]byte(rawS), &it.Raw)
		it.Status = "pending"
		out = append(out, it)
	}
	return out, nil
}

func (s *Store) PatchImportItem(ctx context.Context, jobID string, index int, req model.PatchImportItemRequest) (*model.ImportItem, error) {
	var it model.ImportItem
	var rawS, selS, candS string
	err := s.db.QueryRowContext(ctx, `
		SELECT item_index, raw_json, status, confidence, selected_json, candidates_json
		FROM import_items WHERE job_id = ? AND item_index = ?
	`, jobID, index).Scan(&it.Index, &rawS, &it.Status, &it.Confidence, &selS, &candS)
	if err != nil {
		return nil, err
	}
	_ = json.Unmarshal([]byte(rawS), &it.Raw)
	_ = json.Unmarshal([]byte(candS), &it.Candidates)

	switch req.Action {
	case "skip":
		it.Status = "skipped"
		it.Selected = nil
	case "pick":
		if req.CandidateIndex < 0 || req.CandidateIndex >= len(it.Candidates) {
			return nil, fmt.Errorf("candidate_index %d out of range [0,%d)", req.CandidateIndex, len(it.Candidates))
		}
		chosen := it.Candidates[req.CandidateIndex]
		it.Selected = &chosen
		it.Status = "matched"
		it.Confidence = 1.0
	default:
		return nil, fmt.Errorf("unknown action %q", req.Action)
	}
	if err := s.SaveImportItemResult(ctx, jobID, it); err != nil {
		return nil, err
	}
	return &it, nil
}
