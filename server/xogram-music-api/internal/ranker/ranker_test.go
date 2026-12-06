package ranker

import (
	"testing"

	"xogram-music-api/internal/model"
)

func mkTrack(provider, id, artist, title string, durMs int, isrc string) model.CanonicalTrack {
	return model.CanonicalTrack{
		Ref:        model.TrackRef{Provider: provider, ExternalID: id},
		Title:      title,
		Artists:    []string{artist},
		DurationMs: durMs,
		ISRC:       isrc,
	}
}

func TestSearchRankerCases(t *testing.T) {
	// 1. Normalization: NFKC + lowercase + ё->е
	if got := NormalizeText("Ёлка — Прованс!!!"); got != "елка прованс" {
		t.Fatalf("case 1: got %q", got)
	}
	// 2. CleanTitle strips (Official Video), [HD], (Remastered 2020)
	if got := CleanTitle("Numb (Official Video) [HD]"); got != "numb" {
		t.Fatalf("case 2: got %q", got)
	}
	// 3. CleanTitle strips (Audio), (Lyrics), (Remastered 2011)
	if got := CleanTitle("Smells Like Teen Spirit (Remastered 2011) (Official Audio)"); got != "smells like teen spirit" {
		t.Fatalf("case 3: got %q", got)
	}
	// 4. SplitArtists handles feat., ft., &, +, w/, with, x
	arts := SplitArtists([]string{"Daft Punk feat. Pharrell Williams & Nile Rodgers"})
	if len(arts) != 3 || arts[0] != "daft punk" || arts[1] != "pharrell williams" || arts[2] != "nile rodgers" {
		t.Fatalf("case 4: got %#v", arts)
	}
	// 5. SplitArtists handles comma + x + w/
	arts2 := SplitArtists([]string{"Miyagi, Эндшпиль x Andy Panda w/ TumaniYO"})
	if len(arts2) != 4 {
		t.Fatalf("case 5: expected 4 artists, got %#v", arts2)
	}
	// 6. Artist - Title exact match beats partial match
	q6 := ParseQuery("Linkin Park - Numb")
	sExact := ScoreTrack(mkTrack("deezer", "1", "Linkin Park", "Numb", 187000, ""), q6)
	sOther := ScoreTrack(mkTrack("deezer", "2", "Linkin Park", "In The End", 216000, ""), q6)
	if sExact < 95 || sExact <= sOther {
		t.Fatalf("case 6: exact=%v other=%v", sExact, sOther)
	}
	// 7. Title - Artist reversed order also gets exact +50/+30/+20
	q7 := ParseQuery("Numb — Linkin Park")
	sRev := ScoreTrack(mkTrack("deezer", "1", "Linkin Park", "Numb", 187000, ""), q7)
	if sRev < 95 {
		t.Fatalf("case 7: reversed score too low: %v", sRev)
	}
	// 8. ё/е equivalence in scoring
	q8 := ParseQuery("Елка - Прованс")
	sYo := ScoreTrack(mkTrack("deezer", "1", "Ёлка", "Прованс", 205000, ""), q8)
	if sYo < 95 {
		t.Fatalf("case 8: yo/e match failed: %v", sYo)
	}
	// 9. (Official Video) suffix does not hurt exact match
	q9 := ParseQuery("The Weeknd - Blinding Lights")
	sOff := ScoreTrack(mkTrack("itunes", "1", "The Weeknd", "Blinding Lights (Official Video)", 200000, ""), q9)
	if sOff < 95 {
		t.Fatalf("case 9: official video clean match failed: %v", sOff)
	}
	// 10. Karaoke penalty (-40) when not requested
	sKaraoke := ScoreTrack(mkTrack("deezer", "2", "The Weeknd", "Blinding Lights (Karaoke)", 200000, ""), q9)
	if sOff-sKaraoke < 35 {
		t.Fatalf("case 10: karaoke not penalized enough: orig=%v karaoke=%v", sOff, sKaraoke)
	}
	// 11. Karaoke penalty DISABLED when user asks for karaoke
	q11 := ParseQuery("The Weeknd Blinding Lights karaoke")
	sKaraokeReq := ScoreTrack(mkTrack("deezer", "2", "The Weeknd", "Blinding Lights Karaoke", 200000, ""), q11)
	if sKaraokeReq < 60 {
		t.Fatalf("case 11: requested karaoke was penalized: %v", sKaraokeReq)
	}
	// 12. Cover penalty (-40) when not requested
	sCover := ScoreTrack(mkTrack("deezer", "3", "Piano Guys", "Blinding Lights (Cover)", 200000, ""), q9)
	if sCover >= 0 {
		t.Fatalf("case 12: cover should be negative or heavily penalized, got %v", sCover)
	}
	// 13. Slowed + Reverb penalty (-40) when not requested
	sSlowed := ScoreTrack(mkTrack("deezer", "4", "The Weeknd", "Blinding Lights (Slowed + Reverb)", 240000, ""), q9)
	if sOff-sSlowed < 35 {
		t.Fatalf("case 13: slowed not penalized: orig=%v slowed=%v", sOff, sSlowed)
	}
	// 14. Slowed penalty DISABLED when user searches "slowed"
	q14 := ParseQuery("Blinding Lights slowed")
	sSlowedReq := ScoreTrack(mkTrack("deezer", "4", "The Weeknd", "Blinding Lights (Slowed)", 240000, ""), q14)
	if sSlowedReq < 50 {
		t.Fatalf("case 14: requested slowed penalized: %v", sSlowedReq)
	}
	// 15. Live penalty (-40) when not requested, disabled when requested
	sLive := ScoreTrack(mkTrack("deezer", "5", "Linkin Park", "Numb (Live)", 190000, ""), q6)
	if sExact-sLive < 35 {
		t.Fatalf("case 15a: live not penalized: orig=%v live=%v", sExact, sLive)
	}
	q15b := ParseQuery("Linkin Park Numb live")
	sLiveReq := ScoreTrack(mkTrack("deezer", "5", "Linkin Park", "Numb (Live)", 190000, ""), q15b)
	if sLiveReq < 60 {
		t.Fatalf("case 15b: requested live penalized: %v", sLiveReq)
	}
	// 16. Russian "минус" penalty
	q16 := ParseQuery("Кино - Группа крови")
	sOrigRu := ScoreTrack(mkTrack("deezer", "1", "Кино", "Группа крови", 280000, ""), q16)
	sMinusRu := ScoreTrack(mkTrack("deezer", "2", "Кино", "Группа крови (минус)", 280000, ""), q16)
	if sOrigRu-sMinusRu < 35 {
		t.Fatalf("case 16: russian minus not penalized: orig=%v minus=%v", sOrigRu, sMinusRu)
	}
	// 17. Short duration (< 35s) penalty (-25)
	sShort := ScoreTrack(mkTrack("deezer", "6", "Linkin Park", "Numb", 29000, ""), q6)
	if sExact-sShort < 24 {
		t.Fatalf("case 17: short track not penalized: orig=%v short=%v", sExact, sShort)
	}
	// 18. Long duration (> 15 min) penalty (-25)
	sLong := ScoreTrack(mkTrack("deezer", "7", "Linkin Park", "Numb", 950000, ""), q6)
	if sExact-sLong < 24 {
		t.Fatalf("case 18: long track not penalized: orig=%v long=%v", sExact, sLong)
	}
	// 19. All tokens in arbitrary order (+20)
	q19 := ParseQuery("Park Numb Linkin")
	sUnordered := ScoreTrack(mkTrack("deezer", "1", "Linkin Park", "Numb", 187000, ""), q19)
	if sUnordered < 20 {
		t.Fatalf("case 19: unordered all-tokens failed: %v", sUnordered)
	}
	// 20. Deduplication by ISRC merges sources and metadata
	d20 := DeduplicateAndRank("Linkin Park - Numb", []model.CanonicalTrack{
		{Ref: model.TrackRef{Provider: "deezer", ExternalID: "10"}, Title: "Numb", Artists: []string{"Linkin Park"}, DurationMs: 187000, ISRC: "USWB10300474", CoverURL: "https://img/1.jpg"},
		{Ref: model.TrackRef{Provider: "itunes", ExternalID: "20"}, Title: "Numb (Remastered 2023)", Artists: []string{"Linkin Park"}, DurationMs: 193000, ISRC: "uswb10300474", Album: "Meteora"},
	})
	if len(d20) != 1 || len(d20[0].Sources) != 2 || d20[0].Album != "Meteora" || d20[0].CoverURL != "https://img/1.jpg" {
		t.Fatalf("case 20: ISRC dedup failed: %#v", d20)
	}
	// 21. Deduplication by normalized (artist, clean_title) within ±3000ms
	d21 := DeduplicateAndRank("Kordhell - Murder In My Mind", []model.CanonicalTrack{
		mkTrack("deezer", "1", "Kordhell", "Murder In My Mind", 145000, ""),
		mkTrack("itunes", "2", "Kordhell", "Murder In My Mind (Official Audio)", 147500, ""),
	})
	if len(d21) != 1 || len(d21[0].Sources) != 2 {
		t.Fatalf("case 21: ±3s dedup failed: %#v", d21)
	}
	// 22. Same artist+title but duration diff > 3000ms stays separate (e.g. radio vs extended)
	d22 := DeduplicateAndRank("Daft Punk - Around The World", []model.CanonicalTrack{
		mkTrack("deezer", "1", "Daft Punk", "Around The World", 240000, ""),
		mkTrack("itunes", "2", "Daft Punk", "Around The World", 429000, ""),
	})
	if len(d22) != 2 {
		t.Fatalf("case 22: >3s diff should NOT merge, got %d", len(d22))
	}
	// 23. TopResult selects exact artist over tracks
	topA := SelectTopResult("Daft Punk", []model.CanonicalArtist{
		{Ref: model.TrackRef{Provider: "deezer", ExternalID: "27"}, Name: "Daft Punk", Fans: 4000000},
	}, d22)
	if topA == nil || topA.Kind != "artist" || topA.Artist.Name != "Daft Punk" {
		t.Fatalf("case 23: expected artist TopResult, got %#v", topA)
	}
	// 24. TopResult selects best track for "Artist - Title" query
	topT := SelectTopResult("Linkin Park - Numb", []model.CanonicalArtist{
		{Ref: model.TrackRef{Provider: "deezer", ExternalID: "92"}, Name: "Linkin Park", Fans: 5000000},
	}, d20)
	if topT == nil || topT.Kind != "track" || topT.Track.Title != "Numb" {
		t.Fatalf("case 24: expected track TopResult, got %#v", topT)
	}
	// 25. Remix/Nightcore/8D/Ringtone penalties
	for _, bad := range []string{"Remix", "Nightcore", "8D", "Ringtone", "Acoustic", "Mashup"} {
		sBad := ScoreTrack(mkTrack("deezer", "99", "Linkin Park", "Numb ("+bad+")", 187000, ""), q6)
		if sExact-sBad < 35 {
			t.Fatalf("case 25 (%s): not penalized: orig=%v bad=%v", bad, sExact, sBad)
		}
	}
}
