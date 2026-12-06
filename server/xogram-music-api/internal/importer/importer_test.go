package importer

import (
	"context"
	"encoding/binary"
	"testing"
	"time"
	"unicode/utf16"

	"xogram-music-api/internal/model"
	"xogram-music-api/internal/providers"
	"xogram-music-api/internal/store"
)

func encodeUTF16(s string, order binary.ByteOrder) []byte {
	u := utf16.Encode([]rune(s))
	out := make([]byte, 2+len(u)*2)
	if order == binary.LittleEndian {
		out[0], out[1] = 0xFF, 0xFE
	} else {
		out[0], out[1] = 0xFE, 0xFF
	}
	for i, v := range u {
		order.PutUint16(out[2+i*2:], v)
	}
	return out
}

func TestParsersFormatsAndUTF16BOM(t *testing.T) {
	// 1. M3U8
	m3u := "#EXTM3U\n#EXTINF:205,Ёлка - Прованс\n/music/provans.mp3\n#EXTINF:187,Linkin Park - Numb\n/music/numb.mp3\n"
	items, err := ParseImportFile("mix.m3u8", []byte(m3u))
	if err != nil || len(items) != 2 || items[0].Artist != "Ёлка" || items[0].DurationMs != 205000 {
		t.Fatalf("m3u8 parse failed: err=%v items=%#v", err, items)
	}

	// 2. PLS
	pls := "[playlist]\nFile1=/a.mp3\nTitle1=Daft Punk - Get Lucky\nLength1=248\nNumberOfEntries=1\n"
	items, err = ParseImportFile("radio.pls", []byte(pls))
	if err != nil || len(items) != 1 || items[0].Artist != "Daft Punk" || items[0].Title != "Get Lucky" || items[0].DurationMs != 248000 {
		t.Fatalf("pls parse failed: err=%v items=%#v", err, items)
	}

	// 3. JSON
	js := `{"tracks":[{"artist":"Kordhell","title":"Murder In My Mind","duration_ms":145000,"isrc":"GBKPL2200001"}]}`
	items, err = ParseImportFile("export.json", []byte(js))
	if err != nil || len(items) != 1 || items[0].ISRC != "GBKPL2200001" {
		t.Fatalf("json parse failed: err=%v items=%#v", err, items)
	}

	// 4. TXT with UTF-16LE BOM
	txt := "Кино — Группа крови\nThe Weeknd - Blinding Lights\n"
	items, err = ParseImportFile("list.txt", encodeUTF16(txt, binary.LittleEndian))
	if err != nil || len(items) != 2 || items[0].Artist != "Кино" || items[0].Title != "Группа крови" {
		t.Fatalf("utf16le txt parse failed: err=%v items=%#v", err, items)
	}

	// 5. TXT with UTF-16BE BOM
	items, err = ParseImportFile("list.txt", encodeUTF16(txt, binary.BigEndian))
	if err != nil || len(items) != 2 || items[1].Artist != "The Weeknd" {
		t.Fatalf("utf16be txt parse failed: err=%v items=%#v", err, items)
	}
}

type mockSearchProv struct{}

func (m mockSearchProv) Name() string { return "deezer" }
func (m mockSearchProv) Search(ctx context.Context, query, kind string, limit int) (model.ProviderSearchGroup, error) {
	return model.ProviderSearchGroup{
		Provider: "deezer",
		Status:   "ok",
		Tracks: []model.CanonicalTrack{
			{
				Ref:        model.TrackRef{Provider: "deezer", ExternalID: "100"},
				Title:      "Numb",
				Artists:    []string{"Linkin Park"},
				DurationMs: 187000,
			},
			{
				Ref:        model.TrackRef{Provider: "deezer", ExternalID: "101"},
				Title:      "Numb (Live)",
				Artists:    []string{"Linkin Park"},
				DurationMs: 192000,
			},
		},
	}, nil
}

func TestImportJobResumeAndPatch(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	// Seed a paused/interrupted job directly in SQLite as if process restarted mid-flight
	job := model.ImportJob{
		ID:         "job-resume-1",
		Name:       "Resume Test",
		SourceType: "items",
		Status:     "running",
		CreatedAt:  time.Now().Unix(),
		UpdatedAt:  time.Now().Unix(),
	}
	raw := []model.ImportRawItem{
		{Artist: "Linkin Park", Title: "Numb", DurationMs: 187000},
	}
	if err := st.CreateImportJob(context.Background(), job, raw); err != nil {
		t.Fatal(err)
	}

	orch := &providers.Orchestrator{
		Store:     st,
		Providers: []providers.SearchProvider{mockSearchProv{}},
	}
	eng := NewEngine(st, orch)
	eng.ResumePendingJobs(context.Background())

	// Wait until job finishes into review
	deadline := time.Now().Add(3 * time.Second)
	var got *model.ImportJob
	for time.Now().Before(deadline) {
		got, err = st.GetImportJob(context.Background(), "job-resume-1", 0, 10)
		if err == nil && got.Status == "review" {
			break
		}
		time.Sleep(25 * time.Millisecond)
	}
	if got == nil || got.Status != "review" || got.Progress.Matched != 1 || len(got.Items) != 1 || len(got.Items[0].Candidates) < 2 {
		t.Fatalf("resumed job failed: %#v", got)
	}

	// Patch item: pick candidate index 1, then skip
	patched, err := st.PatchImportItem(context.Background(), "job-resume-1", 0, model.PatchImportItemRequest{
		Action:         "pick",
		CandidateIndex: 1,
	})
	if err != nil || patched.Selected == nil || patched.Selected.Ref.ExternalID != "101" {
		t.Fatalf("patch pick failed: err=%v patched=%#v", err, patched)
	}
	patched, err = st.PatchImportItem(context.Background(), "job-resume-1", 0, model.PatchImportItemRequest{Action: "skip"})
	if err != nil || patched.Status != "skipped" {
		t.Fatalf("patch skip failed: err=%v patched=%#v", err, patched)
	}
}
