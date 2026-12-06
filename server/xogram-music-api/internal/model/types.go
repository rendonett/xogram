package model

type TrackRef struct {
	Provider   string `json:"provider"`
	ExternalID string `json:"external_id"`
}

type CanonicalTrack struct {
	Ref           TrackRef   `json:"ref"`
	Sources       []TrackRef `json:"sources,omitempty"`
	Title         string     `json:"title"`
	Artists       []string   `json:"artists"`
	Album         string     `json:"album,omitempty"`
	DurationMs    int        `json:"duration_ms"`
	ISRC          string     `json:"isrc,omitempty"`
	CoverURL      string     `json:"cover_url,omitempty"`
	PreviewURL    string     `json:"preview_url,omitempty"` // Explicit preview only; never auto-played as full track.
	Explicit      bool       `json:"explicit,omitempty"`
	Score         float64    `json:"score,omitempty"`
	LyricsSnippet string     `json:"lyrics_snippet,omitempty"`
}

type CanonicalArtist struct {
	Ref      TrackRef `json:"ref"`
	Name     string   `json:"name"`
	CoverURL string   `json:"cover_url,omitempty"`
	Fans     int      `json:"fans,omitempty"`
	Albums   int      `json:"albums,omitempty"`
}

type CanonicalAlbum struct {
	Ref        TrackRef `json:"ref"`
	Title      string   `json:"title"`
	Artist     string   `json:"artist"`
	CoverURL   string   `json:"cover_url,omitempty"`
	TrackCount int      `json:"track_count,omitempty"`
	Year       int      `json:"year,omitempty"`
}

type CanonicalPlaylist struct {
	Ref        TrackRef `json:"ref"`
	Title      string   `json:"title"`
	Creator    string   `json:"creator,omitempty"`
	CoverURL   string   `json:"cover_url,omitempty"`
	TrackCount int      `json:"track_count,omitempty"`
	PublicURL  string   `json:"public_url,omitempty"`
}

type ProviderSearchGroup struct {
	Provider   string              `json:"provider"`
	Status     string              `json:"status"` // ok | timeout | failed | unsupported
	Tracks     []CanonicalTrack    `json:"tracks,omitempty"`
	Artists    []CanonicalArtist   `json:"artists,omitempty"`
	Albums     []CanonicalAlbum    `json:"albums,omitempty"`
	Playlists  []CanonicalPlaylist `json:"playlists,omitempty"`
	NextCursor string              `json:"next_cursor,omitempty"`
	Error      string              `json:"error,omitempty"`
}

type TopResult struct {
	Kind   string           `json:"kind"` // artist | track
	Artist *CanonicalArtist `json:"artist,omitempty"`
	Track  *CanonicalTrack  `json:"track,omitempty"`
}

type SearchResponse struct {
	Query     string                `json:"query"`
	Type      string                `json:"type"`
	TopResult *TopResult            `json:"top_result,omitempty"`
	Merged    []CanonicalTrack      `json:"merged"`
	Artists   []CanonicalArtist     `json:"artists,omitempty"`
	Albums    []CanonicalAlbum      `json:"albums,omitempty"`
	Playlists []CanonicalPlaylist   `json:"playlists,omitempty"`
	Groups    []ProviderSearchGroup `json:"groups"`
}

type SuggestResponse struct {
	Query       string   `json:"query"`
	Suggestions []string `json:"suggestions"`
}

type LyricsResponse struct {
	Found        bool   `json:"found"`
	TrackName    string `json:"track_name,omitempty"`
	ArtistName   string `json:"artist_name,omitempty"`
	AlbumName    string `json:"album_name,omitempty"`
	DurationMs   int    `json:"duration_ms,omitempty"`
	Instrumental bool   `json:"instrumental,omitempty"`
	PlainLyrics  string `json:"plain_lyrics,omitempty"`
	SyncedLyrics string `json:"synced_lyrics,omitempty"`
	Source       string `json:"source,omitempty"`
}

// Import types
type ImportRawItem struct {
	Artist     string `json:"artist,omitempty"`
	Title      string `json:"title,omitempty"`
	Album      string `json:"album,omitempty"`
	DurationMs int    `json:"duration_ms,omitempty"`
	ISRC       string `json:"isrc,omitempty"`
	RawLine    string `json:"raw_line,omitempty"`
}

type CreateImportRequest struct {
	Name        string          `json:"name,omitempty"`
	FileName    string          `json:"file_name,omitempty"`
	FileContent string          `json:"file_content,omitempty"` // raw text or base64 (if FileBase64=true)
	FileBase64  bool            `json:"file_base64,omitempty"`
	URL         string          `json:"url,omitempty"`
	Refs        []string        `json:"refs,omitempty"` // provider:id
	Items       []ImportRawItem `json:"items,omitempty"`
}

type ImportItem struct {
	Index      int              `json:"index"`
	Raw        ImportRawItem    `json:"raw"`
	Status     string           `json:"status"` // pending | matched | low_confidence | unmatched | skipped
	Confidence float64          `json:"confidence"`
	Selected   *CanonicalTrack  `json:"selected,omitempty"`
	Candidates []CanonicalTrack `json:"candidates,omitempty"`
}

type ImportProgress struct {
	Done          int `json:"done"`
	Total         int `json:"total"`
	Matched       int `json:"matched"`
	LowConfidence int `json:"low_confidence"`
	Unmatched     int `json:"unmatched"`
}

type ImportJob struct {
	ID         string         `json:"id"`
	Name       string         `json:"name"`
	SourceType string         `json:"source_type"`
	Status     string         `json:"status"` // pending | running | review | saved | canceled | error
	Error      string         `json:"error,omitempty"`
	Progress   ImportProgress `json:"progress"`
	Items      []ImportItem   `json:"items,omitempty"`
	CreatedAt  int64          `json:"created_at"`
	UpdatedAt  int64          `json:"updated_at"`
}

type PatchImportItemRequest struct {
	Action         string `json:"action"`                    // pick | skip
	CandidateIndex int    `json:"candidate_index,omitempty"` // index into Candidates
}

// Wave types
type WaveSeed struct {
	Ref        TrackRef `json:"ref,omitempty"`
	Title      string   `json:"title"`
	Artist     string   `json:"artist"`
	DurationMs int      `json:"duration_ms,omitempty"`
	ISRC       string   `json:"isrc,omitempty"`
}

type WaveRequest struct {
	Mode          string             `json:"mode"` // seeds | now | queue
	Seeds         []WaveSeed         `json:"seeds,omitempty"`
	ArtistWeights map[string]float64 `json:"artist_weights,omitempty"`
	GenreWeights  map[string]float64 `json:"genre_weights,omitempty"`
	Mood          string             `json:"mood,omitempty"`     // any | chill | energetic | focus | phonk | sad
	Language      string             `json:"language,omitempty"` // any | ru | foreign
	Excludes      []string           `json:"excludes,omitempty"` // normalized "artist|title" or "provider:id" (up to 100)
	Limit         int                `json:"limit,omitempty"`
}

type WaveResponse struct {
	Mode    string           `json:"mode"`
	Tracks  []CanonicalTrack `json:"tracks"`
	Sources []string         `json:"sources"`
}
